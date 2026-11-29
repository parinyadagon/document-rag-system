package main

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	config "github.com/parinyadagon/document-rag-system/internal/config"
	"github.com/parinyadagon/document-rag-system/internal/rag"
	"github.com/spf13/cobra"
)

func newAskCommand(cfg *config.Config) *cobra.Command {
	return &cobra.Command{
		Use:   "ask <question>",
		Short: "ถามคำถามจากคลังเอกสารพร้อมแหล่งอ้างอิง",
		Args: func(cmd *cobra.Command, args []string) error {
			if err := cobra.ExactArgs(1)(cmd, args); err != nil {
				return err
			}

			if strings.TrimSpace(args[0]) == "" {
				return errors.New("question must not be empty")
			}

			return nil
		},
		RunE: func(cmd *cobra.Command, args []string) error {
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

			ctx, cancel := context.WithTimeout(
				context.Background(),
				5*time.Second,
			)
			defer cancel()

			if _, err := client.HealthCheck(ctx); err != nil {
				return fmt.Errorf("Qdrant health check failed: %w", err)
			}

			fmt.Fprintf(
				cmd.OutOrStdout(),
				"Qdrant connection successful",
			)

			return errors.New("ask is not implemented yet")
		},
	}
}
