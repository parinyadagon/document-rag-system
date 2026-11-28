package main

import "github.com/spf13/cobra"

func newRootCommand() *cobra.Command {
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
	cmd.AddCommand(newIngestCommand())
	cmd.AddCommand(newAskCommand())

	return cmd
}
