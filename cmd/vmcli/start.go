// cmd/vmcli/start.go
package main

import (
	"fmt"
	"log"
	"os"

	"github.com/spf13/cobra"
	"github.com/user/vmcli/pkg/vm"
)

var startAll bool

var startCmd = &cobra.Command{
	Use:   "start [<name>...]",
	Short: "Start a VM instance",
	Long: `Start one or more VM instances.

Examples:
  vmcli start my-vm                    # Start a single instance
  vmcli start vm1 vm2 vm3              # Start multiple instances
  vmcli start --all                    # Start all instances

If no instance name is specified and --all is not used, this command
shows the help message.`,
	Args:              cobra.ArbitraryArgs,
	ValidArgsFunction: completeInstanceNames,
	Run: func(cmd *cobra.Command, args []string) {
		if startAll {
			startAllInstances()
			return
		}

		if len(args) == 0 {
			fmt.Println("Error: missing instance name")
			fmt.Println("Usage: vmcli start [<name>...]")
			fmt.Println("\nUse 'vmcli start --all' to start all instances")
			fmt.Println("Use 'vmcli list' to see available instances")
			return
		}

		successCount := 0
		failCount := 0

		for _, name := range args {
			if err := vm.StartInstance(name); err != nil {
				fmt.Fprintf(os.Stderr, "Error starting %s: %v\n", name, err)
				failCount++
			} else {
				fmt.Printf("Started: %s\n", name)
				successCount++
			}
		}

		if successCount > 0 && failCount > 0 {
			fmt.Printf("\nStarted %d instance(s), %d failed\n", successCount, failCount)
		} else if successCount > 1 {
			fmt.Printf("\nStarted %d instances\n", successCount)
		}
	},
}

func startAllInstances() {
	instances, err := vm.ListInstances()
	if err != nil {
		log.Fatal(err)
	}

	var toStart []string
	for _, inst := range instances {
		if inst.State != vm.StateRunning {
			toStart = append(toStart, inst.Name)
		}
	}

	if len(toStart) == 0 {
		fmt.Println("No instances to start (all instances are already running)")
		return
	}

	fmt.Printf("Starting %d instance(s)...\n", len(toStart))

	successCount := 0
	failCount := 0

	for _, name := range toStart {
		if err := vm.StartInstance(name); err != nil {
			fmt.Fprintf(os.Stderr, "Error starting %s: %v\n", name, err)
			failCount++
		} else {
			fmt.Printf("Started: %s\n", name)
			successCount++
		}
	}

	if failCount > 0 {
		fmt.Printf("\nStarted %d instance(s), %d failed\n", successCount, failCount)
	} else {
		fmt.Printf("\nAll %d instances started successfully\n", successCount)
	}
}

func init() {
	startCmd.Flags().BoolVarP(&startAll, "all", "a", false, "Start all instances")
	rootCmd.AddCommand(startCmd)
}
