package cmd

import (
	"runtime"

	"github.com/Shresht7/go-takeout/photos"
	"github.com/spf13/cobra"
)

var photosCmd = &cobra.Command{
	Use:   "photos",
	Short: "Process Google Takeout Photos data",
}

var scanCmd = &cobra.Command{
	Use:   "scan",
	Short: "Scan the specified directory",
	RunE: func(cmd *cobra.Command, args []string) error {
		input, _ := cmd.Flags().GetString("input")
		photos.Scan(photos.ScanConfig{InputDir: input})
		return nil
	},
}

var metadataCmd = &cobra.Command{
	Use:   "metadata",
	Short: "Get metadata for a media file",
	RunE: func(cmd *cobra.Command, args []string) error {
		input, _ := cmd.Flags().GetString("input")
		photos.GetMetadata([]string{"--input", input})
		return nil
	},
}

var reconcileCmd = &cobra.Command{
	Use:   "reconcile",
	Short: "Reconcile media files with their JSON metadata",
	RunE: func(cmd *cobra.Command, args []string) error {
		input, _ := cmd.Flags().GetString("input")
		output, _ := cmd.Flags().GetString("output")
		simulate, _ := cmd.Flags().GetBool("simulate")
		force, _ := cmd.Flags().GetBool("force")
		workers, _ := cmd.Flags().GetInt("workers")

		photos.Reconcile(photos.ReconcileConfig{
			InputDir:  input,
			OutputDir: output,
			Simulate:  simulate,
			Force:     force,
			Workers:   workers,
		})
		return nil
	},
}

var dedupeCmd = &cobra.Command{
	Use:   "dedupe",
	Short: "Find and link duplicate files",
	RunE: func(cmd *cobra.Command, args []string) error {
		input, _ := cmd.Flags().GetString("input")
		simulate, _ := cmd.Flags().GetBool("simulate")
		deleteMode, _ := cmd.Flags().GetBool("delete")
		workers, _ := cmd.Flags().GetInt("workers")

		photos.Dedupe(photos.DedupeConfig{
			TargetDir:  input,
			Simulate:   simulate,
			DeleteMode: deleteMode,
			Workers:    workers,
		})
		return nil
	},
}

var fixTimesCmd = &cobra.Command{
	Use:   "fix-times",
	Short: "Sync file modification time with metadata",
	RunE: func(cmd *cobra.Command, args []string) error {
		input, _ := cmd.Flags().GetString("input")
		photos.FixFileTimeStamps([]string{"--input", input})
		return nil
	},
}

func init() {
	scanCmd.Flags().String("input", "./", "Path to the Google Takeout Photos directory")

	metadataCmd.Flags().String("input", "", "Path to the media file or album directory")
	metadataCmd.MarkFlagRequired("input")

	reconcileCmd.Flags().String("input", "./", "Path to the input directory")
	reconcileCmd.Flags().String("output", "", "Path to the output directory (required)")
	reconcileCmd.Flags().Bool("simulate", false, "Simulate the reconciliation")
	reconcileCmd.Flags().Bool("force", false, "Force reconciliation despite mismatches")
	reconcileCmd.Flags().Int("workers", runtime.NumCPU(), "Number of concurrent workers")
	reconcileCmd.MarkFlagRequired("output")

	dedupeCmd.Flags().String("input", ".", "Path to the directory to dedupe")
	dedupeCmd.Flags().Bool("simulate", false, "Simulate deduplication")
	dedupeCmd.Flags().Bool("delete", false, "Delete duplicate files")
	dedupeCmd.Flags().Int("workers", runtime.NumCPU(), "Number of concurrent workers")

	fixTimesCmd.Flags().String("input", "", "Path to the media file or directory")
	fixTimesCmd.MarkFlagRequired("input")

	photosCmd.AddCommand(scanCmd, metadataCmd, reconcileCmd, dedupeCmd, fixTimesCmd)
	rootCmd.AddCommand(photosCmd)
}
