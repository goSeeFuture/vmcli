// cmd/vmcli/launch.go
package main

import (
	"fmt"
	"log"

	"github.com/spf13/cobra"
	"github.com/user/vmcli/pkg/vm"
)

var launchCmd = &cobra.Command{
	Use:   "launch [image] [name]",
	Short: "Launch a new VM instance",
	Long: `Launch a new VM instance with specified image and optional name.
	
Example:
  vmcli launch ubuntu:20.04 my-vm --cpus 2 --memory 4G`,
	Args: cobra.RangeArgs(1, 2),
	Run: func(cmd *cobra.Command, args []string) {
		image := args[0]
		name := image
		if len(args) > 1 {
			name = args[1]
		}

		cpus, _ := cmd.Flags().GetInt("cpus")
		memory, _ := cmd.Flags().GetString("memory")
		disk, _ := cmd.Flags().GetString("disk")
		network, _ := cmd.Flags().GetString("network")
		cloudInit, _ := cmd.Flags().GetString("cloud-init")

		opts := vm.LaunchOptions{
			Name:      name,
			Image:     image,
			CPUs:      cpus,
			Memory:    memory,
			Disk:      disk,
			Network:   network,
			CloudInit: cloudInit,
		}

		inst, err := vm.CreateInstance(opts)
		if err != nil {
			log.Fatal(err)
		}

		fmt.Printf("Launched: %s\n", inst.Name)
	},
}

func init() {
	launchCmd.Flags().Int("cpus", 1, "Number of CPUs")
	launchCmd.Flags().String("memory", "1G", "Memory size")
	launchCmd.Flags().String("disk", "10G", "Disk size")
	launchCmd.Flags().String("network", "nat", "Network type")
	launchCmd.Flags().String("cloud-init", "", "Cloud-init config file")
	rootCmd.AddCommand(launchCmd)
}
