package main

import (
	"context"
	"errors"
	"fmt"
	"os"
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
		Short: "Index one PDF or Markdown file",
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

			ctx, cancel := context.WithTimeout(cmd.Context(), 2*time.Minute)
			defer cancel()

			stateDir := strings.TrimSpace(os.Getenv("RAG_STATE_DIR"))
			if stateDir == "" {
				stateDir = ".rag"
			}
			manifestPath := filepath.Join(stateDir, "manifest.json")
			count, err := rag.IngestDocumentFile(ctx, cfg, args[0], manifestPath)
			if err != nil {
				return err
			}
			if count == 0 {
				fmt.Fprintf(cmd.OutOrStdout(), "Skipped unchanged file %s\n", args[0])
				return nil
			}
			fmt.Fprintf(cmd.OutOrStdout(), "Indexed %d chunks in %s\n", count, cfg.QdrantCollection)
			return nil
		},
	}
	cmd.Flags().BoolVar(&inspect, "inspect", false, "Show extracted PDF or Markdown text")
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
