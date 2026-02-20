package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

var listCmd = &cobra.Command{
	Use:     "list",
	Aliases: []string{"ls"},
	Short:   "List all saved environments",
	Run: func(cmd *cobra.Command, args []string) {
		entries, err := os.ReadDir(envDir)
		if err != nil {
			if os.IsNotExist(err) {
				fmt.Println("No environments found")
				return
			}
			fmt.Fprintf(os.Stderr, "Error reading env directory: %v\n", err)
			os.Exit(1)
		}

		fmt.Println("Saved environments:")
		for _, entry := range entries {
			if !entry.IsDir() {
				name := entry.Name()
				if len(name) > 4 && name[len(name)-4:] == ".env" {
					fmt.Printf("  - %s\n", name[:len(name)-4])
				}
			}
		}
	},
}

func init() {
	rootCmd.AddCommand(listCmd)
}
