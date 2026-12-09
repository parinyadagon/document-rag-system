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
			question := args[0]
			searchCtx, cancelSearch := context.WithTimeout(cmd.Context(), 30*time.Second)
			defer cancelSearch()

			results, err := rag.SearchDocumentEvidence(searchCtx, cfg, indexManifestPath(), question)
			if err != nil {
				return err
			}

			answerCtx, cancelAnswer := context.WithTimeout(cmd.Context(), 30*time.Second)
			defer cancelAnswer()

			answer, err := rag.GenerateAnswer(answerCtx, cfg, question, results)
			if err != nil {
				return err
			}

			out := cmd.OutOrStdout()
			fmt.Fprintln(out, answer.Text)
			for _, source := range answer.Sources {
				fmt.Fprintf(out, "- %s\n", source.Citation())
			}
			return nil
		},
	}
}
