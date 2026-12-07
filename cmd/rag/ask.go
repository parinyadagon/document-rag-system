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

			qdrantCtx, cancelQdrant := context.WithTimeout(
				context.Background(),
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
				context.Background(),
				30*time.Second,
			)
			defer cancelEmbedding()

			geminiClient, err := rag.NewGeminiClient(embeddingCtx, cfg)
			if err != nil {
				return err
			}

			question := args[0]

			vector, err := rag.EmbedQuery(
				embeddingCtx,
				geminiClient,
				cfg,
				question,
			)
			if err != nil {
				return err
			}

			fmt.Fprintf(
				cmd.OutOrStdout(),
				"Query embedding created successfully: dimensions=%d\n",
				len(vector),
			)

			searchCtx, cancelSearch := context.WithTimeout(
				cmd.Context(),
				5*time.Second,
			)
			defer cancelSearch()

			results, err := rag.SearchChunks(
				searchCtx,
				client,
				rag.DemoCollection,
				rag.DemoRevision,
				vector,
			)
			if err != nil {
				return err
			}

			answerCtx, cancelAnswer := context.WithTimeout(
				cmd.Context(),
				30*time.Second,
			)
			defer cancelAnswer()

			answer, err := rag.GenerateAnswer(
				answerCtx,
				cfg,
				question,
				results,
			)
			if err != nil {
				return err
			}

			out := cmd.OutOrStdout()
			fmt.Fprintln(out, answer.Text)
			for _, source := range answer.Sources {
				fmt.Fprintf(out, "- %s page %d\n", source.SourcePath, source.Page)
			}

			return nil
		},
	}
}
