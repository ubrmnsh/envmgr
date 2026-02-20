package cmd

import (
	"os"

	"github.com/spf13/cobra"
)

var envDir string

var rootCmd = &cobra.Command{
	Use:   "envmgr",
	Short: "Manage environment files and run commands with them",
}

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		os.Exit(1)
	}
}

func init() {
	rootCmd.PersistentFlags().StringVarP(&envDir, "dir", "d", ".envs", "directory to store env files")
}
