package cmd

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"github.com/spf13/cobra"
)

var createCmd = &cobra.Command{
	Use:   "create <name>",
	Short: "Create a new environment file",
	Args:  cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		name := args[0]
		filePath := fmt.Sprintf("%s/%s.env", envDir, name)

		if _, err := os.Stat(filePath); err == nil {
			fmt.Fprintf(os.Stderr, "Environment '%s' already exists\n", name)
			os.Exit(1)
		}

		if err := os.MkdirAll(envDir, 0755); err != nil {
			fmt.Fprintf(os.Stderr, "Error creating directory: %v\n", err)
			os.Exit(1)
		}

		fmt.Printf("Enter environment variables (KEY=value), empty line to finish:\n")
		var lines []string
		scanner := bufio.NewScanner(os.Stdin)
		for {
			fmt.Print("> ")
			if !scanner.Scan() {
				break
			}
			line := scanner.Text()
			if line == "" {
				break
			}
			if !strings.Contains(line, "=") {
				fmt.Println("Invalid format, use KEY=value")
				continue
			}
			lines = append(lines, line)
		}

		content := strings.Join(lines, "\n")
		if len(lines) > 0 {
			content += "\n"
		}

		if err := os.WriteFile(filePath, []byte(content), 0600); err != nil {
			fmt.Fprintf(os.Stderr, "Error writing file: %v\n", err)
			os.Exit(1)
		}

		fmt.Printf("Created environment '%s'\n", name)
	},
}

func init() {
	rootCmd.AddCommand(createCmd)
}
