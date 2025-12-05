package cmd

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"

	"dirpipe/internal/fs"
	"dirpipe/internal/structures"

	"github.com/spf13/cobra"
)

var shotNamePattern = regexp.MustCompile(`^sh\d{3}$`)

var shotCmd = &cobra.Command{
	Use:   "shot",
	Short: "Manage shot directories",
	Long:  `Commands for creating and managing shot directory structures.`,
}

var shotCreateCmd = &cobra.Command{
	Use:   "create <name>",
	Short: "Create a new shot directory structure",
	Long: `Create a new shot directory structure with the standard pipeline folders.

The shot name must follow the format: sh### (e.g., sh001, sh042, sh999)

This creates the following structure:
  shots/<name>/
    /plates/
        /source/        ← original plates
        /working/       ← retimed, resized, proxies
        /matchmove/
    /ref/               ← director references, boards
    /work/
        /matchmove/
        /layout/
        /anim/
        /fx/
        /cloth/
        /crowd/
        /lighting/
        /comp/
    /publish/
        /camera/v001/
        /anim/v001/
        /fx/v001/
        /lighting/v001/
        /comp/v001/
    /renders/
        /anim/
        /fx/
        /lighting/
        /comp/
    /notes/`,
	Args: cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		shotName := args[0]

		// Validate shot name format
		if !shotNamePattern.MatchString(shotName) {
			fmt.Fprintf(os.Stderr, "Error: Shot name must follow format 'sh###' (e.g., sh001, sh042)\n")
			fmt.Fprintf(os.Stderr, "Got: %s\n", shotName)
			os.Exit(1)
		}

		basePath := filepath.Join(GetRootPath(), "shots", shotName)

		if !IsQuiet() {
			fmt.Printf("Creating shot structure: %s\n", basePath)
		}

		err := fs.CreateDirectories(basePath, structures.ShotStructure, IsQuiet())
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error creating directories: %v\n", err)
			os.Exit(1)
		}

		fmt.Printf("✓ Shot '%s' created successfully\n", shotName)
	},
}

func init() {
	rootCmd.AddCommand(shotCmd)
	shotCmd.AddCommand(shotCreateCmd)
}
