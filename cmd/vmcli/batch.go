// cmd/vmcli/batch.go
package main

import (
	"encoding/json"
	"fmt"
	"log"
	"os"
	"path/filepath"

	"github.com/spf13/cobra"
	"github.com/user/vmcli/pkg/vm"
)

var batchCmd = &cobra.Command{
	Use:   "batch-resize <instances-file>",
	Short: "Perform batch disk resize operations",
	Long: `Perform disk resize operations on multiple instances from a JSON file.

The instances file should contain:
{
  "instances": {
    "instance1": "20G",
    "instance2": "30G"
  },
  "options": {
    "continue_on_error": true,
    "max_concurrency": 3,
    "dry_run": false
  }
}

Examples:
  vmcli batch-resize resize.json          # Execute batch resize
  vmcli batch-resize resize.json --dry-run  # Preview changes`,
	Args:              cobra.ExactArgs(1),
	ValidArgsFunction: completeJSONFiles,
	Run:               batchRun,
}

func completeJSONFiles(cmd *cobra.Command, args []string, toComplete string) ([]string, cobra.ShellCompDirective) {
	files, _ := filepath.Glob(toComplete + "*.json")
	if len(files) == 0 {
		files, _ = filepath.Glob("*.json")
	}
	return files, cobra.ShellCompDirectiveNoFileComp
}

func batchRun(cmd *cobra.Command, args []string) {
	filePath := args[0]

	dryRun, _ := cmd.Flags().GetBool("dry-run")

	data, err := os.ReadFile(filePath)
	if err != nil {
		log.Fatal(err)
	}

	var request vm.BatchResizeRequest
	if err := json.Unmarshal(data, &request); err != nil {
		log.Fatal(err)
	}

	if dryRun {
		fmt.Println("Dry run - the following operations would be performed:")
		for instance, size := range request.Instances {
			fmt.Printf("  %s -> %s\n", instance, size)
		}
		return
	}

	request.Options.DryRun = false

	result, err := vm.BatchResize(&request)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf("\nBatch resize completed:\n")
	fmt.Printf("  Total: %d\n", result.TotalInstances)
	fmt.Printf("  Successful: %d\n", result.Successful)
	fmt.Printf("  Failed: %d\n", result.Failed)
	fmt.Printf("  Skipped: %d\n", result.Skipped)
	fmt.Printf("  Duration: %v\n", result.Duration)

	if len(result.InstanceResults) > 0 {
		fmt.Println("\nDetailed results:")
		for name, res := range result.InstanceResults {
			status := "✓"
			if res.Error != "" {
				status = "✗"
			}
			fmt.Printf("  %s %s: %s\n", status, name, res.Instance)
			if res.Error != "" {
				fmt.Printf("    Error: %s\n", res.Error)
			}
		}
	}
}

var batchDryRun bool

func init() {
	batchCmd.Flags().BoolVar(&batchDryRun, "dry-run", false, "Show what would be done without making changes")
	batchCmd.RegisterFlagCompletionFunc("dry-run", completeBoolean)

	rootCmd.AddCommand(batchCmd)
}
