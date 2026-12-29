package cmd

import (
	"os"

	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "mongolens",
	Short: "A CLI tool for inspecting MongoDB database schemas",
	Long:  `mongolens is a command-line interface (CLI) tool that allows users to inspect and analyze MongoDB database schemas. It provides various commands and options to interact with MongoDB databases, retrieve schema information, and perform analysis on the data structure.`,
}

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		os.Exit(1)
	}
}
