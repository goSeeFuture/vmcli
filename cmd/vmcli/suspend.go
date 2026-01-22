// cmd/vmcli/suspend.go
package main

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
	"github.com/user/vmcli/pkg/vm"
)

var suspendAll bool

var suspendCmd = &cobra.Command{
	Use:   "suspend [<name>...]",
	Short: "Suspend a VM instance",
	Long: `Suspend (pause and save to disk) one or more VM instances.

Suspending a VM saves its state to disk and stops it, allowing faster resume
than starting from scratch.

Examples:
  vmcli suspend my-vm              # Suspend a single instance
  vmcli suspend vm1 vm2 vm3        # Suspend multiple instances
  vmcli suspend --all              # Suspend all running instances`,
	Args:              cobra.ArbitraryArgs,
	ValidArgsFunction: completeInstanceNames,
	Run: func(cmd *cobra.Command, args []string) {
		if suspendAll {
			suspendAllInstances()
			return
		}

		if len(args) == 0 {
			fmt.Println("Error: missing instance name")
			fmt.Println("Usage: vmcli suspend [<name>...]")
			fmt.Println("\nUse 'vmcli suspend --all' to suspend all running instances")
			return
		}

		successCount := 0
		failCount := 0

		for _, name := range args {
			if err := vm.SuspendInstance(name); err != nil {
				fmt.Fprintf(os.Stderr, "Error suspending %s: %v\n", name, err)
				failCount++
			} else {
				fmt.Printf("Suspended: %s\n", name)
				successCount++
			}
		}

		if successCount > 0 && failCount > 0 {
			fmt.Printf("\nSuspended %d instance(s), %d failed\n", successCount, failCount)
		} else if successCount > 1 {
			fmt.Printf("\nSuspended %d instances\n", successCount)
		}
	},
}

func suspendAllInstances() {
	instances, err := vm.ListInstances()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}

	var toSuspend []string
	for _, inst := range instances {
		if inst.State == vm.StateRunning {
			toSuspend = append(toSuspend, inst.Name)
		}
	}

	if len(toSuspend) == 0 {
		fmt.Println("No instances to suspend (no running instances)")
		return
	}

	fmt.Printf("Suspending %d instance(s)...\n", len(toSuspend))

	successCount := 0
	failCount := 0

	for _, name := range toSuspend {
		if err := vm.SuspendInstance(name); err != nil {
			fmt.Fprintf(os.Stderr, "Error suspending %s: %v\n", name, err)
			failCount++
		} else {
			fmt.Printf("Suspended: %s\n", name)
			successCount++
		}
	}

	if failCount > 0 {
		fmt.Printf("\nSuspended %d instance(s), %d failed\n", successCount, failCount)
	} else {
		fmt.Printf("\nAll %d instances suspended successfully\n", successCount)
	}
}

func init() {
	suspendCmd.Flags().BoolVarP(&suspendAll, "all", "a", false, "Suspend all instances")
	rootCmd.AddCommand(suspendCmd)
}
