// cmd/vmcli/stop.go
package main

import (
	"fmt"
	"log"
	"os"

	"github.com/spf13/cobra"
	"github.com/user/vmcli/pkg/vm"
)

var stopAll bool

var stopCmd = &cobra.Command{
	Use:   "stop [<name>...]",
	Short: "Stop a VM instance",
	Long: `Stop one or more running VM instances.

Examples:
  vmcli stop my-vm                    # Stop a single instance
  vmcli stop vm1 vm2 vm3              # Stop multiple instances
  vmcli stop --all                    # Stop all running instances

If no instance name is specified and --all is not used, this command
shows the help message.`,
	Args:              cobra.ArbitraryArgs,
	ValidArgsFunction: completeInstanceNames,
	Run: func(cmd *cobra.Command, args []string) {
		if stopAll {
			stopAllInstances()
			return
		}

		if len(args) == 0 {
			fmt.Println("Error: missing instance name")
			fmt.Println("Usage: vmcli stop [<name>...]")
			fmt.Println("\nUse 'vmcli stop --all' to stop all running instances")
			fmt.Println("Use 'vmcli list' to see available instances")
			return
		}

		successCount := 0
		failCount := 0

		for _, name := range args {
			if err := vm.StopInstance(name); err != nil {
				fmt.Fprintf(os.Stderr, "Error stopping %s: %v\n", name, err)
				failCount++
			} else {
				fmt.Printf("Stopped: %s\n", name)
				successCount++
			}
		}

		if successCount > 0 && failCount > 0 {
			fmt.Printf("\nStopped %d instance(s), %d failed\n", successCount, failCount)
		} else if successCount > 1 {
			fmt.Printf("\nStopped %d instances\n", successCount)
		}
	},
}

func stopAllInstances() {
	instances, err := vm.ListInstances()
	if err != nil {
		log.Fatal(err)
	}

	var toStop []string
	for _, inst := range instances {
		if inst.State == vm.StateRunning {
			toStop = append(toStop, inst.Name)
		}
	}

	if len(toStop) == 0 {
		fmt.Println("No instances to stop (no running instances)")
		return
	}

	fmt.Printf("Stopping %d instance(s)...\n", len(toStop))

	successCount := 0
	failCount := 0

	for _, name := range toStop {
		if err := vm.StopInstance(name); err != nil {
			fmt.Fprintf(os.Stderr, "Error stopping %s: %v\n", name, err)
			failCount++
		} else {
			fmt.Printf("Stopped: %s\n", name)
			successCount++
		}
	}

	if failCount > 0 {
		fmt.Printf("\nStopped %d instance(s), %d failed\n", successCount, failCount)
	} else {
		fmt.Printf("\nAll %d instances stopped successfully\n", successCount)
	}
}

func init() {
	stopCmd.Flags().BoolVarP(&stopAll, "all", "a", false, "Stop all instances")
	rootCmd.AddCommand(stopCmd)
}
