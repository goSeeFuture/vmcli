// cmd/vmcli/import.go
package main

import (
	"fmt"
	"log"

	"github.com/spf13/cobra"
	"github.com/user/vmcli/pkg/vm"
)

var importCmd = &cobra.Command{
	Use:   "import [name]",
	Short: "Import an existing libvirt VM into vmcli",
	Long: `Import an existing libvirt VM into vmcli management.

This command creates vmcli metadata for VMs that exist in libvirt
but are not yet managed by vmcli. The actual disk files are not copied,
only referenced.

Examples:
  vmcli import master               # Import a specific VM
  vmcli import --all                # Import all VMs from libvirt
  vmcli import --all --dry-run      # Preview import without executing
  vmcli import worker1 --force      # Re-import an already imported VM`,
	Args:              cobra.RangeArgs(0, 1),
	ValidArgsFunction: completeLibvirtVMs,
	Run:               importRun,
}

var importAll bool
var importForce bool
var importDryRun bool

func importRun(cmd *cobra.Command, args []string) {
	if importAll {
		results, err := vm.ImportAllVMs(importForce, importDryRun)
		if err != nil {
			log.Fatal(err)
		}

		success := 0
		failed := 0
		for _, r := range results {
			if r.Success {
				success++
			} else {
				failed++
			}
		}

		if importDryRun {
			fmt.Printf("\nDry run complete: %d would be imported, %d skipped\n", success, failed)
		} else {
			fmt.Printf("\nImport complete: %d imported, %d failed\n", success, failed)
		}
	} else if len(args) == 1 {
		result, err := vm.ImportVM(vm.ImportOptions{
			Name:   args[0],
			Force:  importForce,
			DryRun: importDryRun,
		})
		if err != nil {
			log.Fatal(err)
		}
		if result != nil && !result.Success {
			log.Fatalf("Import failed: %s", result.Error)
		}
	} else {
		cmd.Help()
	}
}

func completeLibvirtVMs(cmd *cobra.Command, args []string, toComplete string) ([]string, cobra.ShellCompDirective) {
	if len(args) == 0 {
		domains, _ := listLibvirtDomainNames()
		var result []string
		for _, d := range domains {
			if len(toComplete) == 0 || containsPrefix(d, toComplete) {
				result = append(result, d)
			}
		}
		return result, cobra.ShellCompDirectiveNoFileComp
	}
	return nil, cobra.ShellCompDirectiveNoFileComp
}

func listLibvirtDomainNames() ([]string, error) {
	instances, err := vm.ListLibvirtVMs()
	if err != nil {
		return nil, err
	}
	var names []string
	for _, inst := range instances {
		names = append(names, inst.Name)
	}
	return names, nil
}

func containsPrefix(s, prefix string) bool {
	if len(prefix) > len(s) {
		return false
	}
	return s[:len(prefix)] == prefix
}

func init() {
	importCmd.Flags().BoolVar(&importAll, "all", false, "Import all VMs from libvirt")
	importCmd.Flags().BoolVar(&importForce, "force", false, "Re-import already imported VMs")
	importCmd.Flags().BoolVar(&importDryRun, "dry-run", false, "Preview import without executing")
	importCmd.RegisterFlagCompletionFunc("force", completeBoolean)
	importCmd.RegisterFlagCompletionFunc("dry-run", completeBoolean)

	rootCmd.AddCommand(importCmd)
}
