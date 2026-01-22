// cmd/vmcli/resume.go
package main

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
	"github.com/user/vmcli/pkg/vm"
)

var resumeAll bool

var resumeCmd = &cobra.Command{
	Use:   "resume [<name>...]",
	Short: "Resume a suspended VM instance",
	Long: `Resume one or more suspended VM instances.

Resuming starts a previously suspended VM, restoring it to the state
it was in when suspended.

Examples:
  vmcli resume my-vm               # Resume a single instance
  vmcli resume vm1 vm2 vm3         # Resume multiple instances
  vmcli resume --all               # Resume all suspended instances`,
	Args:              cobra.ArbitraryArgs,
	ValidArgsFunction: completeInstanceNames,
	Run: func(cmd *cobra.Command, args []string) {
		if resumeAll {
			resumeAllInstances()
			return
		}

		if len(args) == 0 {
			fmt.Println("Error: missing instance name")
			fmt.Println("Usage: vmcli resume [<name>...]")
			fmt.Println("\nUse 'vmcli resume --all' to resume all suspended instances")
			return
		}

		successCount := 0
		failCount := 0

		for _, name := range args {
			if err := vm.ResumeInstance(name); err != nil {
				fmt.Fprintf(os.Stderr, "Error resuming %s: %v\n", name, err)
				failCount++
			} else {
				fmt.Printf("Resumed: %s\n", name)
				successCount++
			}
		}

		if successCount > 0 && failCount > 0 {
			fmt.Printf("\nResumed %d instance(s), %d failed\n", successCount, failCount)
		} else if successCount > 1 {
			fmt.Printf("\nResumed %d instances\n", successCount)
		}
	},
}

func resumeAllInstances() {
	instances, err := vm.ListInstances()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}

	var toResume []string
	for _, inst := range instances {
		if inst.State == vm.StateStopped {
			toResume = append(toResume, inst.Name)
		}
	}

	if len(toResume) == 0 {
		fmt.Println("No instances to resume (no stopped instances)")
		return
	}

	fmt.Printf("Resuming %d instance(s)...\n", len(toResume))

	successCount := 0
	failCount := 0

	for _, name := range toResume {
		if err := vm.ResumeInstance(name); err != nil {
			fmt.Fprintf(os.Stderr, "Error resuming %s: %v\n", name, err)
			failCount++
		} else {
			fmt.Printf("Resumed: %s\n", name)
			successCount++
		}
	}

	if failCount > 0 {
		fmt.Printf("\nResumed %d instance(s), %d failed\n", successCount, failCount)
	} else {
		fmt.Printf("\nAll %d instances resumed successfully\n", successCount)
	}
}

func init() {
	resumeCmd.Flags().BoolVarP(&resumeAll, "all", "a", false, "Resume all instances")
	rootCmd.AddCommand(resumeCmd)
}
