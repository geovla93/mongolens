package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
)

var inspectCmd = &cobra.Command{
	Use:   "inspect <source>",
	Short: "Inspect a MongoDB database shape",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		fmt.Printf("Args received: %v\n", args)
		return nil
	},
}

func init() {
	rootCmd.AddCommand(inspectCmd)
}
