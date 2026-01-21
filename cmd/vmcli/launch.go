// Package main provides the vmcli command line tool.
package main

import (
	"fmt"
	"log"
	"strings"
	"time"

	"github.com/spf13/cobra"
	"github.com/user/vmcli/pkg/vm"
)

var launchCmd = &cobra.Command{
	Use:   "launch [image] [name]",
	Short: "Launch a new VM instance",
	Long: `Launch a new VM instance with specified image and optional name.

If no name is provided, a unique name will be generated based on the image and timestamp.

Examples:
  vmcli launch ubuntu:20.04 my-vm --cpus 2 --memory 4G
  vmcli launch ubuntu:22.04 test-vm --disk 20G --libvirt`,
	Args:              cobra.RangeArgs(1, 2),
	ValidArgsFunction: completeLaunchArgs,
	Run:               launchRun,
}

func launchRun(cmd *cobra.Command, args []string) {
	opts, err := buildLaunchOptions(cmd, args)
	if err != nil {
		log.Fatal(err)
	}

	inst, err := vm.CreateInstance(*opts)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf("Launched: %s\n", inst.Name)
}

func completeLaunchArgs(cmd *cobra.Command, args []string, toComplete string) ([]string, cobra.ShellCompDirective) {
	if len(args) == 0 {
		return completeImages(cmd, args, toComplete)
	}
	if len(args) == 1 {
		return nil, cobra.ShellCompDirectiveNoFileComp
	}
	return nil, cobra.ShellCompDirectiveNoFileComp
}

func buildLaunchOptions(cmd *cobra.Command, args []string) (*vm.LaunchOptions, error) {
	image := args[0]
	name := ""
	if len(args) > 1 {
		name = args[1]
	} else {
		name = generateUniqueName(image)
	}

	cpus, _ := cmd.Flags().GetInt("cpus")
	memory, _ := cmd.Flags().GetString("memory")
	disk, _ := cmd.Flags().GetString("disk")
	network, _ := cmd.Flags().GetString("network")
	cloudInit, _ := cmd.Flags().GetString("cloud-init")
	registerLibvirt, _ := cmd.Flags().GetBool("libvirt")

	return &vm.LaunchOptions{
		Name:                name,
		Image:               image,
		CPUs:                cpus,
		Memory:              memory,
		Disk:                disk,
		Network:             network,
		CloudInit:           cloudInit,
		RegisterWithLibvirt: registerLibvirt,
	}, nil
}

func generateUniqueName(image string) string {
	imgName := strings.ReplaceAll(image, ":", "-")
	return fmt.Sprintf("%s-%d", imgName, time.Now().Unix())
}

func init() {
	launchCmd.Flags().Int("cpus", 1, "Number of CPUs")
	launchCmd.Flags().String("memory", "1G", "Memory size")
	launchCmd.Flags().String("disk", "10G", "Disk size")
	launchCmd.Flags().String("network", "default", "Network type (default, bridge, isolated)")
	launchCmd.Flags().String("cloud-init", "", "Cloud-init config file")
	launchCmd.Flags().Bool("libvirt", false, "Register with libvirt for virt-manager visibility")

	launchCmd.RegisterFlagCompletionFunc("disk", completeDiskSizes)
	launchCmd.RegisterFlagCompletionFunc("memory", completeDiskSizes)
	launchCmd.RegisterFlagCompletionFunc("network", completeNetworkTypes)

	rootCmd.AddCommand(launchCmd)
}

func completeNetworkTypes(cmd *cobra.Command, args []string, toComplete string) ([]string, cobra.ShellCompDirective) {
	networks := []string{"default", "bridge", "isolated", "macvtap"}
	var result []string
	for _, n := range networks {
		if strings.HasPrefix(n, toComplete) {
			result = append(result, n)
		}
	}
	return result, cobra.ShellCompDirectiveNoFileComp
}
