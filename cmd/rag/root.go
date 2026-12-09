package main

import (
	"os"
	"path/filepath"
	"strings"

	config "github.com/parinyadagon/document-rag-system/internal/config"
	"github.com/spf13/cobra"
)

func indexManifestPath() string {
	dir := strings.TrimSpace(os.Getenv("RAG_STATE_DIR"))
	if dir == "" {
		dir = ".rag"
	}
	return filepath.Join(dir, "manifest.json")
}

func newRootCommand() *cobra.Command {
	var cfg config.Config

	cmd := &cobra.Command{
		Use:           "rag",
		Short:         "Document RAG System for searching and answering questions about documents",
		SilenceErrors: true,
		SilenceUsage:  true,
	}

	cmd.PersistentFlags().String(
		"env-file",
		".env",
		"Path to the environment file",
	)

	cmd.PersistentPreRunE = func(cmd *cobra.Command, args []string) error {
		if inspect, _ := cmd.Flags().GetBool("inspect"); inspect {
			return nil
		}

		envFile, err := cmd.Flags().GetString("env-file")
		if err != nil {
			return err
		}

		loaded, err := config.Load(envFile)
		if err != nil {
			return err
		}

		cfg = loaded
		return nil
	}

	cmd.AddCommand(
		newIngestCommand(&cfg),
		newAskCommand(&cfg),
	)

	return cmd
}
