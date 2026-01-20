// Package main provides the vmcli command line tool.
package main

import (
	"fmt"
	"log"
	"time"

	"github.com/spf13/cobra"
	"github.com/user/vmcli/pkg/vm"
)

// launchCmd launches a new VM instance.
var launchCmd = &cobra.Command{
	Use:   "launch [image] [name]",
	Short: "Launch a new VM instance",
	Long: `Launch a new VM instance with specified image and optional name.

If no name is provided, a unique name will be generated based on the image and timestamp.

Example:
  vmcli launch ubuntu:20.04 my-vm --cpus 2 --memory 4G`,
	Args: cobra.RangeArgs(1, 2),
	Run: func(cmd *cobra.Command, args []string) {
		opts, err := buildLaunchOptions(cmd, args)
		if err != nil {
			log.Fatal(err)
		}

		inst, err := vm.CreateInstance(*opts)
		if err != nil {
			log.Fatal(err)
		}

		fmt.Printf("Launched: %s\n", inst.Name)
	},
}

// buildLaunchOptions parses command flags and arguments to build LaunchOptions.
func buildLaunchOptions(cmd *cobra.Command, args []string) (*vm.LaunchOptions, error) {
	image := args[0]
	name := ""
	if len(args) > 1 {
		name = args[1]
	} else {
		name = generateUniqueName(image)
	}

	cpus, err := cmd.Flags().GetInt("cpus")
	if err != nil {
		return nil, err
	}
	memory, err := cmd.Flags().GetString("memory")
	if err != nil {
		return nil, err
	}
	disk, err := cmd.Flags().GetString("disk")
	if err != nil {
		return nil, err
	}
	network, err := cmd.Flags().GetString("network")
	if err != nil {
		return nil, err
	}
	cloudInit, err := cmd.Flags().GetString("cloud-init")
	if err != nil {
		return nil, err
	}

	return &vm.LaunchOptions{
		Name:      name,
		Image:     image,
		CPUs:      cpus,
		Memory:    memory,
		Disk:      disk,
		Network:   network,
		CloudInit: cloudInit,
	}, nil
}

// generateUniqueName generates a unique VM name based on the image.
func generateUniqueName(image string) string {
	return fmt.Sprintf("%s-%d", image, time.Now().Unix())
}

func init() {
	launchCmd.Flags().Int("cpus", 1, "Number of CPUs")
	launchCmd.Flags().String("memory", "1G", "Memory size")
	launchCmd.Flags().String("disk", "10G", "Disk size")
	launchCmd.Flags().String("network", "nat", "Network type")
	launchCmd.Flags().String("cloud-init", "", "Cloud-init config file")
	rootCmd.AddCommand(launchCmd)
}
