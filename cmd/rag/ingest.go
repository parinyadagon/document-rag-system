package main

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"strings"
	"time"

	config "github.com/parinyadagon/document-rag-system/internal/config"
	"github.com/parinyadagon/document-rag-system/internal/rag"
	"github.com/spf13/cobra"
)

func newIngestCommand(cfg *config.Config) *cobra.Command {
	var inspect bool
	cmd := &cobra.Command{
		Use:   "ingest <path>",
		Short: "input file or sync main folder",
		Args: func(cmd *cobra.Command, args []string) error {
			if err := cobra.ExactArgs(1)(cmd, args); err != nil {
				return err
			}

			if strings.TrimSpace(args[0]) == "" {
				return errors.New("path must not be empty")
			}

			return nil
		},
		RunE: func(cmd *cobra.Command, args []string) error {
			if inspect {
				return inspectFile(cmd, args[0])
			}

			if strings.TrimSpace(cfg.DocsRoot) == "" {
				return errors.New("RAG_DOCS_ROOT is required")
			}

			client, err := rag.NewQdrantClient(cfg)
			if err != nil {
				return err
			}

			defer func() {
				if err := client.Close(); err != nil {
					fmt.Fprintf(
						cmd.ErrOrStderr(),
						"close Qdrant client: %v\n",
						err,
					)
				}
			}()

			qdrantCtx, cancelQdrant := context.WithTimeout(
				cmd.Context(),
				5*time.Second,
			)
			defer cancelQdrant()

			if _, err := client.HealthCheck(qdrantCtx); err != nil {
				return fmt.Errorf("Qdrant health check failed: %w", err)
			}

			fmt.Fprintln(
				cmd.OutOrStdout(),
				"Qdrant connection successful",
			)

			embeddingCtx, cancelEmbedding := context.WithTimeout(
				cmd.Context(),
				30*time.Second,
			)
			defer cancelEmbedding()

			geminiClient, err := rag.NewGeminiClient(embeddingCtx, cfg)
			if err != nil {
				return err
			}

			text := "ค่า timeout เริ่มต้นของระบบคือ 30 วินาที"

			vector, err := rag.EmbedDocument(
				embeddingCtx,
				geminiClient,
				cfg,
				text,
			)
			if err != nil {
				return err
			}

			fmt.Fprintf(
				cmd.OutOrStdout(),
				"Embedding created successfully: dimensions=%d\n",
				len(vector),
			)

			saveCtx, cancelSave := context.WithTimeout(
				cmd.Context(),
				10*time.Second,
			)
			defer cancelSave()

			if err := rag.SeedDemoPoint(saveCtx, client, text, vector); err != nil {
				return err
			}

			fmt.Fprintf(cmd.OutOrStdout(), "Save demo point 1 to %s\n", rag.DemoCollection)
			return nil
		},
	}
	cmd.Flags().BoolVar(&inspect, "inspect", false, "Show extracted PDF pages")
	return cmd
}

func inspectFile(cmd *cobra.Command, path string) error {
	if strings.EqualFold(filepath.Ext(path), ".pdf") {
		return inspectPDF(cmd, path)
	}

	block, err := rag.ReadTextFile(path)
	if err != nil {
		return err
	}

	_, err = fmt.Fprintf(cmd.OutOrStdout(), "%s\nLines %d-%d\n\n%s\n",
		block.SourcePath, block.LineStart, block.LineEnd,
		strings.TrimSuffix(block.Text, "\n"))
	return err
}

func inspectPDF(cmd *cobra.Command, path string) error {
	if !strings.EqualFold(filepath.Ext(path), ".pdf") {
		return fmt.Errorf("inspect requires a PDF file, got %q", path)
	}

	blocks, err := rag.ReadPDF(cmd.Context(), path)
	if err != nil {
		return err
	}

	out := cmd.OutOrStdout()
	fmt.Fprintf(out, "PDF %s (%d pages)\n", path, len(blocks))
	for _, block := range blocks {
		if block.Text == "" {
			fmt.Fprintf(out, "\nPage %d (no extractable text)\n", block.Page)
			continue
		}
		fmt.Fprintf(out, "\nPage %d\n%s\n", block.Page, block.Text)
	}
	return nil
}
