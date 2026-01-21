package main

import (
	"fmt"
	"log"

	"github.com/spf13/cobra"
	"github.com/user/vmcli/pkg/vm"
)

var unimportCmd = &cobra.Command{
	Use:   "unimport <name>",
	Short: "Remove a VM from vmcli management",
	Long: `Remove a VM from vmcli management without deleting the actual VM.

This command only removes vmcli's metadata for the VM. The VM remains
in libvirt and can be re-imported later.

Examples:
  vmcli unimport master       # Unimport a specific VM
  vmcli unimport --all        # Unimport all VMs
  vmcli unimport worker1 -f   # Skip confirmation`,
	Args:              cobra.RangeArgs(0, 1),
	ValidArgsFunction: completeVMNames,
	Run:               unimportRun,
}

var unimportAll bool
var unimportForce bool

func unimportRun(cmd *cobra.Command, args []string) {
	if unimportAll {
		results, err := vm.UnimportAllVMs(unimportForce)
		if err != nil {
			log.Fatal(err)
		}

		success := 0
		skipped := 0
		for _, r := range results {
			if r.Success {
				success++
			} else {
				skipped++
			}
		}

		fmt.Printf("\nUnimport complete: %d unimported, %d skipped\n", success, skipped)
	} else if len(args) == 1 {
		result, err := vm.UnimportVM(args[0], unimportForce)
		if err != nil {
			log.Fatal(err)
		}
		if result != nil && !result.Success {
			log.Fatalf("Unimport failed: %s", result.Message)
		}
	} else {
		cmd.Help()
	}
}

func completeVMNames(cmd *cobra.Command, args []string, toComplete string) ([]string, cobra.ShellCompDirective) {
	if len(args) == 0 {
		instances, _ := vm.ListInstances()
		var result []string
		for _, inst := range instances {
			if inst.Imported && (len(toComplete) == 0 || hasPrefix(inst.Name, toComplete)) {
				result = append(result, inst.Name)
			}
		}
		return result, cobra.ShellCompDirectiveNoFileComp
	}
	return nil, cobra.ShellCompDirectiveNoFileComp
}

func hasPrefix(s, prefix string) bool {
	if len(prefix) > len(s) {
		return false
	}
	return s[:len(prefix)] == prefix
}

func init() {
	unimportCmd.Flags().BoolVar(&unimportAll, "all", false, "Unimport all VMs")
	unimportCmd.Flags().BoolVarP(&unimportForce, "force", "f", false, "Skip confirmation")
	unimportCmd.RegisterFlagCompletionFunc("force", completeBoolean)

	rootCmd.AddCommand(unimportCmd)
}
