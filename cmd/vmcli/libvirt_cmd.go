package main

import (
	"fmt"
	"os"
	"os/exec"
	"text/tabwriter"

	"github.com/spf13/cobra"
	"github.com/user/vmcli/pkg/vm"
)

var libvirtCmd = &cobra.Command{
	Use:   "libvirt",
	Short: "Manage libvirt integration",
	Long:  `Commands for managing libvirt integration and viewing libvirt VMs.`,
}

var libvirtListCmd = &cobra.Command{
	Use:   "list",
	Short: "List all libvirt VMs with import status",
	Long: `List all VMs registered in libvirt with their current state and import status.

This shows VMs that exist in libvirt but may not be managed by vmcli yet.

Examples:
  vmcli libvirt list
  vmcli libvirt list --format=json`,
	Run: func(cmd *cobra.Command, args []string) {
		instances, err := vm.ListLibvirtVMs()
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			os.Exit(1)
		}

		if len(instances) == 0 {
			fmt.Println("No VMs found in libvirt.")
			return
		}

		w := tabwriter.NewWriter(os.Stdout, 0, 0, 3, ' ', 0)
		fmt.Fprintln(w, "NAME\tSTATE\tIP ADDRESS\tIMPORTED\tNETWORK")

		for _, inst := range instances {
			imported := "No"
			if inst.Imported {
				imported = "Yes"
			}
			ip := inst.IPAddress
			if ip == "" {
				ip = "-"
			}
			network := inst.NetworkType
			if network == "" {
				network = "-"
			}
			fmt.Fprintf(w, "%s\t%s\t%s\t%s\t%s\n",
				inst.Name, inst.State, ip, imported, network)
		}

		w.Flush()

		// Count imported
		importedCount := 0
		for _, inst := range instances {
			if inst.Imported {
				importedCount++
			}
		}
		fmt.Fprintf(os.Stderr, "\nTotal: %d VMs (%d imported, %d not managed by vmcli)\n",
			len(instances), importedCount, len(instances)-importedCount)
	},
}

var libvirtNetworkCmd = &cobra.Command{
	Use:   "networks",
	Short: "List libvirt networks",
	Long: `List all virtual networks configured in libvirt.

Examples:
  vmcli libvirt networks`,
	Run: func(cmd *cobra.Command, args []string) {
		output, err := exec.Command("virsh", "net-list", "--all").Output()
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			os.Exit(1)
		}

		fmt.Print(string(output))

		// Show network details
		showNetworkDetails()
	},
}

func init() {
	rootCmd.AddCommand(libvirtCmd)
	libvirtCmd.AddCommand(libvirtListCmd)
	libvirtCmd.AddCommand(libvirtNetworkCmd)
}

func showNetworkDetails() {
	networks := []string{"default", "isolated"}
	fmt.Fprintln(os.Stderr, "\nNetwork Details:")

	for _, net := range networks {
		output, err := exec.Command("virsh", "net-info", net).Output()
		if err != nil {
			continue
		}

		fmt.Fprintf(os.Stderr, "\n%s:\n%s", net, string(output))
	}
}
