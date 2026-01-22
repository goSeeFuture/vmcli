// cmd/vmcli/start.go
package main

import (
	"fmt"
	"log"
	"os"
	"time"

	"github.com/spf13/cobra"
	"github.com/user/vmcli/pkg/vm"
)

var startAll bool
var startWait bool
var startTimeout int

var startCmd = &cobra.Command{
	Use:   "start [<name>...]",
	Short: "Start a VM instance",
	Long: `Start one or more VM instances.

Examples:
  vmcli start my-vm                    # Start a single instance
  vmcli start my-vm --wait             # Start and wait for IP
  vmcli start vm1 vm2 vm3              # Start multiple instances
  vmcli start --all                    # Start all instances
  vmcli start --all --wait             # Start all and wait for IPs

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
			if err := startInstance(name, startWait); err != nil {
				fmt.Fprintf(os.Stderr, "Error starting %s: %v\n", name, err)
				failCount++
			} else {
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

func startInstance(name string, waitForIP bool) error {
	_, err := vm.LoadInstance(name)
	if err != nil {
		return fmt.Errorf("instance not found: %w", err)
	}

	if err := vm.StartInstance(name); err != nil {
		return err
	}

	fmt.Printf("Started: %s\n", name)

	if waitForIP {
		return waitForInstanceIP(name, startTimeout)
	}

	return nil
}

func waitForInstanceIP(name string, timeoutSeconds int) error {
	fmt.Printf("Waiting for %s to obtain IP address...\n", name)

	maxWait := timeoutSeconds
	if maxWait <= 0 {
		maxWait = 60
	}

	for i := 0; i < maxWait; i++ {
		time.Sleep(1 * time.Second)

		inst, err := vm.LoadInstance(name)
		if err != nil {
			continue
		}

		if inst.IPAddress != "" {
			fmt.Printf("%s has IP address: %s\n", name, inst.IPAddress)
			return nil
		}

		if i > 0 && i%10 == 0 && i < maxWait-1 {
			fmt.Printf("Still waiting... (%d/%d seconds)\n", i, maxWait)
		}
	}

	return fmt.Errorf("timeout waiting for IP address after %d seconds", maxWait)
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
		if err := startInstance(name, startWait); err != nil {
			fmt.Fprintf(os.Stderr, "Error starting %s: %v\n", name, err)
			failCount++
		} else {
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
	startCmd.Flags().BoolVarP(&startWait, "wait", "w", false, "Wait for the instance to obtain an IP address")
	startCmd.Flags().IntVarP(&startTimeout, "timeout", "t", 60, "Timeout in seconds for --wait")
	rootCmd.AddCommand(startCmd)
}
