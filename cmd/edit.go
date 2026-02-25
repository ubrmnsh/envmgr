package cmd

import (
	"fmt"
	"os"
	"strings"

	"github.com/AlecAivazis/survey/v2"
	"github.com/AlecAivazis/survey/v2/terminal"
	"github.com/spf13/cobra"
)

var editCmd = &cobra.Command{
	Use:   "edit",
	Short: "Interactively edit an environment file",
	Args:  cobra.NoArgs,
	Run: func(cmd *cobra.Command, args []string) {
		envs := listEnvs()
		if len(envs) == 0 {
			fmt.Println("No environments found. Create one with 'envmgr create' or add a .env file")
			os.Exit(1)
		}

		var selectedEnv string
		if err := survey.AskOne(&survey.Select{
			Message: "Select environment to edit:",
			Options: envs,
		}, &selectedEnv, survey.WithValidator(survey.Required)); err != nil {
			if isInterrupt(err) {
				fmt.Println("\nExited")
				os.Exit(0)
			}
			os.Exit(1)
		}

		editEnvFile(selectedEnv)
	},
}

func listEnvs() []string {
	var envs []string

	if _, err := os.Stat(".env"); err == nil {
		envs = append(envs, ".env (current)")
	}

	entries, err := os.ReadDir(envDir)
	if err == nil {
		for _, entry := range entries {
			if !entry.IsDir() && strings.HasSuffix(entry.Name(), ".env") {
				envs = append(envs, strings.TrimSuffix(entry.Name(), ".env"))
			}
		}
	}
	return envs
}

func parseEnvContent(content string) []envEntry {
	lines := strings.Split(content, "\n")
	var entries []envEntry
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		parts := strings.SplitN(line, "=", 2)
		if len(parts) == 2 {
			entries = append(entries, envEntry{key: parts[0], value: parts[1]})
		}
	}
	return entries
}

type envEntry struct {
	key   string
	value string
}

func isInterrupt(err error) bool {
	return err == terminal.InterruptErr
}

func editEnvFile(name string) {
	var filePath string
	if name == ".env (current)" {
		filePath = ".env"
		name = ".env"
	} else {
		filePath = fmt.Sprintf("%s/%s.env", envDir, name)
	}

	content, err := os.ReadFile(filePath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error reading environment: %v\n", err)
		os.Exit(1)
	}

	entries := parseEnvContent(string(content))
	if len(entries) == 0 {
		fmt.Println("No variables in this environment")
		return
	}

	for {
		var options []string
		for _, e := range entries {
			options = append(options, fmt.Sprintf("  %s = %s", e.key, e.value))
		}
		options = append(options, "───────────────", "+ Add new variable", "Save and exit", "Cancel")

		var selected string
		if err := survey.AskOne(&survey.Select{
			Message: fmt.Sprintf("Editing '%s' - select a variable:", name),
			Options: options,
		}, &selected); err != nil {
			if isInterrupt(err) {
				fmt.Println("\nExited")
				os.Exit(0)
			}
			os.Exit(1)
		}

		switch selected {
		case "+ Add new variable":
			var newKey, newValue string
			if err := survey.AskOne(&survey.Input{Message: "Key:"}, &newKey, survey.WithValidator(survey.Required)); err != nil {
				if isInterrupt(err) {
					fmt.Println("\nExited")
					os.Exit(0)
				}
				continue
			}
			if err := survey.AskOne(&survey.Input{Message: "Value:"}, &newValue); err != nil {
				if isInterrupt(err) {
					fmt.Println("\nExited")
					os.Exit(0)
				}
				continue
			}
			entries = append(entries, envEntry{key: newKey, value: newValue})
			fmt.Printf("Added %s\n", newKey)

		case "Save and exit":
			saveEnvFile(filePath, entries)
			fmt.Printf("Saved environment '%s'\n", name)
			return

		case "Cancel":
			fmt.Println("Cancelled")
			return

		case "───────────────":
			continue

		default:
			idx := findEntryIndex(entries, selected)
			if idx == -1 {
				continue
			}
			editVariable(&entries[idx])
		}
	}
}

func findEntryIndex(entries []envEntry, selected string) int {
	for i, e := range entries {
		if fmt.Sprintf("  %s = %s", e.key, e.value) == selected {
			return i
		}
	}
	return -1
}

func editVariable(entry *envEntry) {
	for {
		var action string
		if err := survey.AskOne(&survey.Select{
			Message: fmt.Sprintf("Editing: %s = %s", entry.key, entry.value),
			Options: []string{"Edit key", "Edit value", "Delete variable", "Back"},
		}, &action); err != nil {
			if isInterrupt(err) {
				fmt.Println("\nExited")
				os.Exit(0)
			}
			return
		}

		switch action {
		case "Edit key":
			var newKey string
			if err := survey.AskOne(&survey.Input{
				Message: "New key:",
				Default: entry.key,
			}, &newKey, survey.WithValidator(survey.Required)); err != nil {
				if isInterrupt(err) {
					fmt.Println("\nExited")
					os.Exit(0)
				}
				continue
			}
			entry.key = newKey

		case "Edit value":
			var newValue string
			if err := survey.AskOne(&survey.Input{
				Message: "New value:",
				Default: entry.value,
			}, &newValue); err != nil {
				if isInterrupt(err) {
					fmt.Println("\nExited")
					os.Exit(0)
				}
				continue
			}
			entry.value = newValue

		case "Delete variable":
			var confirm bool
			if err := survey.AskOne(&survey.Confirm{
				Message: fmt.Sprintf("Delete %s?", entry.key),
				Default: false,
			}, &confirm); err != nil {
				if isInterrupt(err) {
					fmt.Println("\nExited")
					os.Exit(0)
				}
				continue
			}
			if confirm {
				entry.key = ""
				return
			}

		case "Back":
			return
		}
	}
}

func saveEnvFile(path string, entries []envEntry) {
	var lines []string
	for _, e := range entries {
		if e.key != "" {
			lines = append(lines, fmt.Sprintf("%s=%s", e.key, e.value))
		}
	}
	content := strings.Join(lines, "\n")
	if len(lines) > 0 {
		content += "\n"
	}
	os.WriteFile(path, []byte(content), 0600)
}

func init() {
	rootCmd.AddCommand(editCmd)
}
