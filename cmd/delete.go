package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

var deleteCmd = &cobra.Command{
	Use:     "delete <name>",
	Aliases: []string{"rm", "remove"},
	Short:   "Delete an environment file",
	Args:    cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		name := args[0]
		filePath := fmt.Sprintf("%s/%s.env", envDir, name)

		if _, err := os.Stat(filePath); os.IsNotExist(err) {
			fmt.Fprintf(os.Stderr, "Environment '%s' not found\n", name)
			os.Exit(1)
		}

		if err := os.Remove(filePath); err != nil {
			fmt.Fprintf(os.Stderr, "Error deleting file: %v\n", err)
			os.Exit(1)
		}

		fmt.Printf("Deleted environment '%s'\n", name)
	},
}

func init() {
	rootCmd.AddCommand(deleteCmd)
}
