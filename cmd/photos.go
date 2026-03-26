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
	Use:   "scan [directory]",
	Short: "Scan the specified directory",
	Args:  cobra.MaximumNArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		targetDir := "./"
		if len(args) > 0 {
			targetDir = args[0]
		}
		photos.Scan(photos.ScanConfig{InputDir: targetDir})
		return nil
	},
}

var metadataCmd = &cobra.Command{
	Use:   "metadata [file]",
	Short: "Get metadata for a media file",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		photos.GetMetadata([]string{"--input", args[0]})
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
	Use:   "dedupe [directory]",
	Short: "Find and link duplicate files",
	Args:  cobra.MaximumNArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		targetDir := "."
		if len(args) > 0 {
			targetDir = args[0]
		}
		simulate, _ := cmd.Flags().GetBool("simulate")
		deleteMode, _ := cmd.Flags().GetBool("delete")
		workers, _ := cmd.Flags().GetInt("workers")

		photos.Dedupe(photos.DedupeConfig{
			TargetDir:  targetDir,
			Simulate:   simulate,
			DeleteMode: deleteMode,
			Workers:    workers,
		})
		return nil
	},
}

var fixTimesCmd = &cobra.Command{
	Use:   "fix-times [directory/file]",
	Short: "Sync file modification time with metadata",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		photos.FixFileTimeStamps([]string{"--input", args[0]})
		return nil
	},
}

var verifyCmd = &cobra.Command{
	Use:   "verify",
	Short: "Verify that reconciled media files match their JSON metadata",
	Long: `Verify that media files have had metadata correctly applied.

Provide the original Google Takeout directory (which contains the
supplemental-metadata.json files) and the reconciled output directory
(produced by the reconcile command). The command reads each JSON file
from the original directory and checks that the corresponding file in
the reconciled directory has the expected EXIF tags.

If --reconciled is omitted the command falls back to verifying the
original directory in-place (legacy behaviour).`,
	RunE: func(cmd *cobra.Command, args []string) error {
		original, _ := cmd.Flags().GetString("original")
		reconciled, _ := cmd.Flags().GetString("reconciled")
		workers, _ := cmd.Flags().GetInt("workers")

		photos.Verify(photos.VerifyConfig{
			OriginalDir:   original,
			ReconciledDir: reconciled,
			Workers:       workers,
		})
		return nil
	},
}

func init() {
	reconcileCmd.Flags().String("input", "./", "Path to the input directory")
	reconcileCmd.Flags().String("output", "", "Path to the output directory (required)")
	reconcileCmd.Flags().Bool("simulate", false, "Simulate the reconciliation")
	reconcileCmd.Flags().Bool("force", false, "Force reconciliation despite mismatches")
	reconcileCmd.Flags().Int("workers", runtime.NumCPU(), "Number of concurrent workers")
	reconcileCmd.MarkFlagRequired("output")

	dedupeCmd.Flags().Bool("simulate", false, "Simulate deduplication")
	dedupeCmd.Flags().Bool("delete", false, "Delete duplicate files")
	dedupeCmd.Flags().Int("workers", runtime.NumCPU(), "Number of concurrent workers")

	verifyCmd.Flags().String("original", "./", "Path to the original Google Takeout directory (contains supplemental-metadata.json files)")
	verifyCmd.Flags().String("reconciled", "", "Path to the reconciled output directory (produced by the reconcile command)")
	verifyCmd.Flags().Int("workers", runtime.NumCPU(), "Number of concurrent workers")

	photosCmd.AddCommand(scanCmd, metadataCmd, reconcileCmd, dedupeCmd, fixTimesCmd, verifyCmd)
	rootCmd.AddCommand(photosCmd)
}
