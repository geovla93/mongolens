package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
)

var analyzeCmd = &cobra.Command{
	Use:   "analyze <source>",
	Short: "Show the shape of a collection",
	Long:  `Analyze a MongoDB collection and display its shape, including field types, indexes, and other relevant information.`,
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		fmt.Printf("Args received: %v\n", args)
		return nil
	},
}

func init() {
	rootCmd.AddCommand(analyzeCmd)
}
