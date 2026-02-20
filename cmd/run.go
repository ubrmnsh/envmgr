package cmd

import (
	"bufio"
	"fmt"
	"os"
	"os/exec"
	"strings"

	"github.com/spf13/cobra"
)

var runCmd = &cobra.Command{
	Use:   "run <env-name> -- <command> [args...]",
	Short: "Run a command with the specified environment loaded",
	Long: `Run a command with the specified environment loaded.
If the env is not found in the env directory, falls back to .env in the current directory.
Use "." as the env name to explicitly use .env from the current directory.`,
	Args: cobra.MinimumNArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		name := args[0]

		sepIdx := cmd.ArgsLenAtDash()
		if sepIdx == -1 {
			fmt.Fprintf(os.Stderr, "Usage: envmgr run <env-name> -- <command> [args...]\n")
			os.Exit(1)
		}

		commandArgs := args[sepIdx:]
		if len(commandArgs) == 0 {
			fmt.Fprintf(os.Stderr, "No command specified\n")
			os.Exit(1)
		}

		filePath := findEnvFile(name)
		envVars, err := parseEnvFile(filePath)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error loading environment: %v\n", err)
			os.Exit(1)
		}

		execCmd := exec.Command(commandArgs[0], commandArgs[1:]...)
		execCmd.Stdin = os.Stdin
		execCmd.Stdout = os.Stdout
		execCmd.Stderr = os.Stderr
		execCmd.Env = append(os.Environ(), envVars...)

		if err := execCmd.Run(); err != nil {
			if exitErr, ok := err.(*exec.ExitError); ok {
				os.Exit(exitErr.ExitCode())
			}
			fmt.Fprintf(os.Stderr, "Error running command: %v\n", err)
			os.Exit(1)
		}
	},
}

func findEnvFile(name string) string {
	if name == "." {
		return ".env"
	}

	envPath := fmt.Sprintf("%s/%s.env", envDir, name)
	if _, err := os.Stat(envPath); err == nil {
		return envPath
	}

	if _, err := os.Stat(".env"); err == nil {
		return ".env"
	}

	return envPath
}

func parseEnvFile(path string) ([]string, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	var vars []string
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		vars = append(vars, line)
	}

	return vars, scanner.Err()
}

func init() {
	rootCmd.AddCommand(runCmd)
}
