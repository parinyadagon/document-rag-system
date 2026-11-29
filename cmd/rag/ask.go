package main

import (
	"errors"
	"strings"

	config "github.com/parinyadagon/document-rag-system/internal/config"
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

			return errors.New("ask is not implemented yet")
		},
	}
}
