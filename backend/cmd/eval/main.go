package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"time"

	"github.com/joho/godotenv"
	"github.com/parinyadagon/document-rag-system/backend/internal/ai"
	"github.com/parinyadagon/document-rag-system/backend/internal/evaluation"
	"github.com/parinyadagon/document-rag-system/backend/internal/markdown"
	"github.com/parinyadagon/document-rag-system/backend/internal/qdrant"
	tclog "github.com/testcontainers/testcontainers-go/log"
)

func main() {
	dataset := flag.String("dataset", "eval/dataset.json", "question file with sibling documents/<knowledge_base>/ directories")
	out := flag.String("out", "eval/results.json", "JSON output file (replaced on each run)")
	check := flag.Bool("check", false, "validate questions and documents without Docker or Gemini")
	flag.Parse()
	if flag.NArg() != 0 {
		flag.Usage()
		os.Exit(2)
	}
	if err := run(*dataset, *out, *check); err != nil {
		fmt.Fprintln(os.Stderr, "eval:", err)
		os.Exit(1)
	}
}

func run(path, output string, checkOnly bool) error {
	data, err := evaluation.Load(path)
	if err != nil {
		return err
	}
	chunks := 0
	for _, doc := range data.Documents {
		chunks += len(doc.Chunks)
	}
	fmt.Printf("Dataset validated: %d questions, %d documents, %d chunks, top-k %d\n", len(data.Cases), len(data.Documents), chunks, qdrant.TopK)
	if checkOnly {
		return nil
	}
	if err := godotenv.Load(); err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	key, model := os.Getenv("GEMINI_API_KEY"), os.Getenv("GEMINI_MODEL")
	if strings.TrimSpace(key) == "" || strings.TrimSpace(model) == "" {
		return errors.New("set GEMINI_API_KEY and GEMINI_MODEL in backend/.env or the environment")
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	ctx, cancel := context.WithTimeout(ctx, 15*time.Minute)
	defer cancel()
	embed, err := ai.NewGeminiEmbedder(ctx, key)
	if err != nil {
		return err
	}
	answer, err := ai.NewADKAnswerer(ctx, key, model)
	if err != nil {
		return err
	}
	report := evaluation.Report{
		EmbeddingModel: ai.EmbeddingModel,
		AnswerModel:    model,
		TopK:           qdrant.TopK,
		ChunkRunes:     markdown.MaxChunkRunes,
	}
	tclog.SetDefault(tclog.NewNoopLogger())
	return runAndSave(path, output, &report, func() error {
		return evaluate(ctx, os.Stdout, data, &report, embed, answer)
	})
}

// Open the destination before spending API calls. Preserve the previous report if setup fails.
func runAndSave(dataset, output string, report *evaluation.Report, execute func() error) error {
	if !strings.EqualFold(filepath.Ext(output), ".json") {
		return errors.New("-out must name a JSON file")
	}
	input, err := os.Stat(dataset)
	if err != nil {
		return err
	}
	if dest, err := os.Stat(output); err == nil {
		if os.SameFile(input, dest) || !dest.Mode().IsRegular() {
			return errors.New("-out must be a regular file different from the dataset")
		}
	} else if !errors.Is(err, os.ErrNotExist) {
		return err
	}
	tmp, err := os.CreateTemp(filepath.Dir(output), ".eval-*.tmp")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	defer tmp.Close()
	runErr := execute()
	if len(report.Results) == 0 {
		return runErr
	}
	encoder := json.NewEncoder(tmp)
	encoder.SetIndent("", "  ")
	if err := encoder.Encode(report); err != nil {
		return errors.Join(runErr, err)
	}
	if err := tmp.Close(); err != nil {
		return errors.Join(runErr, err)
	}
	if err := os.Rename(tmp.Name(), output); err != nil {
		return errors.Join(runErr, err)
	}
	fmt.Printf("Requests completed: %d/%d, failed: %d. Report: %s\n", report.Completed, report.Total, report.Failed, output)
	return runErr
}
