package main

import (
	"errors"
	"strings"

	config "github.com/parinyadagon/document-rag-system/internal/config"
	"github.com/spf13/cobra"
)

func newIngestCommand(cfg *config.Config) *cobra.Command {
	return &cobra.Command{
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
			if strings.TrimSpace(cfg.DocsRoot) == "" {
				return errors.New("RAG_DOCS_ROOT is required")
			}

			return errors.New("ingest is not implemented yet")
		},
	}
}
