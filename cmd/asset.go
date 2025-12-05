package cmd

import (
	"fmt"
	"os"
	"path/filepath"

	"dirpipe/internal/fs"
	"dirpipe/internal/structures"

	"github.com/spf13/cobra"
)

var assetCmd = &cobra.Command{
	Use:   "asset",
	Short: "Manage asset directories",
	Long:  `Commands for creating and managing asset directory structures.`,
}

var assetCreateCmd = &cobra.Command{
	Use:   "create <name>",
	Short: "Create a new asset directory structure",
	Long: `Create a new asset directory structure with the standard pipeline folders.

This creates the following structure:
  assets/<name>/
    /work/          ← artist workfiles
        /model/
        /texture/
        /rig/
        /lookdev/
    /publish/       ← pipeline-readable versions
        /model/v001/
        /texture/v001/
        /rig/v001/
        /lookdev/v001/
    /ref/           ← reference material
    /notes/         ← notes, PDFs, spreadsheets`,
	Args: cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		assetName := args[0]
		basePath := filepath.Join(GetRootPath(), "assets", assetName)

		if !IsQuiet() {
			fmt.Printf("Creating asset structure: %s\n", basePath)
		}

		err := fs.CreateDirectories(basePath, structures.AssetStructure, IsQuiet())
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error creating directories: %v\n", err)
			os.Exit(1)
		}

		fmt.Printf("✓ Asset '%s' created successfully\n", assetName)
	},
}

func init() {
	rootCmd.AddCommand(assetCmd)
	assetCmd.AddCommand(assetCreateCmd)
}
