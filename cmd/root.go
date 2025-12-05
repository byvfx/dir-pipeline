package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

var (
	rootPath string
	quiet    bool
)

var rootCmd = &cobra.Command{
	Use:   "dirpipe",
	Short: "A CLI tool for creating pipeline directory structures",
	Long: `DirPipe is a CLI tool for creating standardized directory structures
for assets and shots in a VFX/animation pipeline.

Examples:
  dirpipe asset create hero_robot
  dirpipe shot create sh001
  dirpipe asset create my_prop --root /projects/myshow`,
}

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func init() {
	rootCmd.PersistentFlags().StringVarP(&rootPath, "root", "r", ".", "Base directory for creating structures")
	rootCmd.PersistentFlags().BoolVarP(&quiet, "quiet", "q", false, "Suppress directory creation output")
}

// GetRootPath returns the configured root path
func GetRootPath() string {
	return rootPath
}

// IsQuiet returns whether quiet mode is enabled
func IsQuiet() bool {
	return quiet
}
