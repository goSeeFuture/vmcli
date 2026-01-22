package main

import (
	"encoding/json"
	"fmt"
	"os"
	"text/tabwriter"

	"github.com/spf13/cobra"
	"github.com/user/vmcli/pkg/vm"
)

var infoCmd = &cobra.Command{
	Use:   "info <name>",
	Short: "Display detailed information about an instance",
	Long: `Display detailed information about a VM instance.

This command shows comprehensive details about a VM instance including:
- Basic info (name, state, IP)
- Resource usage (CPU, memory, disk)
- OS information (release, image hash)
- Load average (for running instances)

Examples:
  vmcli info my-vm
  vmcli info master
  vmcli info my-vm --json
  vmcli info --all`,
	Args:              cobra.RangeArgs(0, 1),
	ValidArgsFunction: completeVMNames,
	Run:               infoRun,
}

var infoJSON bool
var allInfo bool
var infoRefresh bool

func init() {
	infoCmd.Flags().BoolVarP(&infoJSON, "json", "j", false, "Output in JSON format")
	infoCmd.Flags().BoolVarP(&allInfo, "all", "a", false, "Show info for all instances")
	infoCmd.Flags().BoolVarP(&infoRefresh, "refresh", "r", false, "Refresh instance state from libvirt before displaying")
	rootCmd.AddCommand(infoCmd)
}

func infoRun(cmd *cobra.Command, args []string) {
	if allInfo || len(args) == 0 {
		if infoRefresh {
			fmt.Println("Refreshing instance states from libvirt...")
			if err := vm.RefreshAllInstances(); err != nil {
				fmt.Fprintf(os.Stderr, "Error refreshing instances: %v\n", err)
				os.Exit(1)
			}
			fmt.Println("Done.")
		}
		showAllInfo()
		return
	}

	name := args[0]

	if infoRefresh {
		fmt.Printf("Refreshing '%s' from libvirt...\n", name)
		if err := vm.RefreshInstance(name); err != nil {
			fmt.Fprintf(os.Stderr, "Error refreshing instance: %v\n", err)
			os.Exit(1)
		}
		fmt.Println("Done.")
	}

	showInstanceInfo(name)
}

func showAllInfo() {
	instances, err := vm.ListInstances()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error listing instances: %v\n", err)
		os.Exit(1)
	}

	if len(instances) == 0 {
		fmt.Println("No instances found.")
		return
	}

	if infoJSON {
		allInfo, err := vm.GetAllInstanceInfo()
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error getting instance info: %v\n", err)
			os.Exit(1)
		}
		data, _ := json.MarshalIndent(allInfo, "", "  ")
		fmt.Print(string(data))
		return
	}

	w := tabwriter.NewWriter(os.Stdout, 0, 4, 2, ' ', 0)
	fmt.Fprintln(w, "Name\tState\tIPv4\tImage\tCPUs\tMemory\tDisk")
	fmt.Fprintln(w, "----\t-----\t----\t-----\t----\t------\t----")

	for _, inst := range instances {
		fmt.Fprintf(w, "%s\t%s\t%s\t%s\t%d\t%s\t%s\n",
			inst.Name,
			formatState(inst.State),
			inst.IPAddress,
			inst.Image,
			inst.CPUs,
			inst.Memory,
			inst.Disk,
		)
	}
	w.Flush()
}

func showInstanceInfo(name string) {
	info, err := vm.GetInstanceInfo(name)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}

	if infoJSON {
		data, _ := info.ToJSON()
		fmt.Print(data)
		return
	}

	w := tabwriter.NewWriter(os.Stdout, 0, 4, 2, ' ', 0)
	fmt.Fprintf(w, "Name:\t%s\n", info.Name)
	fmt.Fprintf(w, "State:\t%s\n", formatState(info.State))
	if info.IPv4 != "" {
		fmt.Fprintf(w, "IPv4:\t%s\n", info.IPv4)
	}
	if info.Release != "" {
		fmt.Fprintf(w, "Release:\t%s\n", info.Release)
	}
	if info.ImageHash != "" {
		fmt.Fprintf(w, "Image hash:\t%s\n", info.ImageHash)
	}
	fmt.Fprintf(w, "CPU(s):\t%d\n", info.CPUs)
	if info.Load != "" {
		fmt.Fprintf(w, "Load:\t%s\n", info.Load)
	}
	if info.DiskUsage != "" {
		if info.DiskPct > 0 {
			fmt.Fprintf(w, "Disk usage:\t%s (%.1f%%)\n", info.DiskUsage, info.DiskPct)
		} else {
			fmt.Fprintf(w, "Disk usage:\t%s\n", info.DiskUsage)
		}
	} else if info.DiskTotal != "" {
		fmt.Fprintf(w, "Disk usage:\t-- out of %s\n", vm.FormatBytes(info.DiskTotal))
	}
	if info.MemoryUsage != "" {
		if info.MemoryPct > 0 {
			fmt.Fprintf(w, "Memory usage:\t%s (%.1f%%)\n", info.MemoryUsage, info.MemoryPct)
		} else {
			fmt.Fprintf(w, "Memory usage:\t%s\n", info.MemoryUsage)
		}
	}
	if info.Mounts != "" {
		fmt.Fprintf(w, "Mounts:\t%s\n", info.Mounts)
	}
	fmt.Fprintf(w, "Image:\t%s\n", info.Image)
	fmt.Fprintf(w, "Created:\t%s\n", info.Created.Format("2006-01-02 15:04:05"))
	if info.Imported {
		fmt.Fprintf(w, "Source:\tlibvirt\n")
	}
	w.Flush()
}
