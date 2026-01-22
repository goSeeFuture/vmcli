package main

import (
	"fmt"
	"os"
	"strings"
	"text/tabwriter"
	"time"

	"github.com/spf13/cobra"
	"github.com/user/vmcli/pkg/vm"
)

var listAll bool
var listRefresh bool

func formatState(state string) string {
	state = strings.ToLower(state)
	switch state {
	case "running":
		return "running"
	case "shut off", "shutdown", "shutoff":
		return "shutdown"
	case "paused":
		return "paused"
	case "suspended":
		return "suspended"
	case "crashed":
		return "crashed"
	case "pmsuspended":
		return "pmsuspended"
	default:
		return state
	}
}

func formatSource(inst *vm.Instance) string {
	if inst.Imported {
		return "libvirt"
	}
	return "self"
}

func formatCreated(created time.Time) string {
	if created.IsZero() {
		return "-"
	}
	return created.Format("2006-01-02")
}

var listCmd = &cobra.Command{
	Use:   "list",
	Short: "List all VM instances",
	Long: `List all VM instances managed by vmcli.

Use -a flag to show additional details including creation date, source (libvirt/multipass),
CPU, memory, disk size, and original UUID for imported VMs.

Examples:
  vmcli list
  vmcli list -a
  vmcli list --format=json`,
	Run: func(cmd *cobra.Command, args []string) {
		if listRefresh {
			fmt.Println("Refreshing instance states from libvirt...")
			if err := vm.RefreshAllInstances(); err != nil {
				fmt.Fprintf(os.Stderr, "Error refreshing instances: %v\n", err)
				os.Exit(1)
			}
			fmt.Println("Done.")
		}

		instances, err := vm.ListInstances()
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			os.Exit(1)
		}

		if len(instances) == 0 {
			fmt.Println("No instances found.")
			return
		}

		w := tabwriter.NewWriter(os.Stdout, 0, 0, 3, ' ', 0)

		if listAll {
			fmt.Fprintln(w, "NAME\tSTATE\tSOURCE\tCREATED\tCPU\tMEMORY\tDISK\tIP ADDRESS")
			for _, inst := range instances {
				fmt.Fprintf(w, "%s\t%s\t%s\t%s\t%d\t%s\t%s\t%s\n",
					inst.Name,
					formatState(inst.State),
					formatSource(inst),
					formatCreated(inst.Created),
					inst.CPUs,
					inst.Memory,
					inst.Disk,
					inst.IPAddress)
			}
		} else {
			fmt.Fprintln(w, "NAME\tSTATE\tIMAGE\tIP ADDRESS")
			for _, inst := range instances {
				fmt.Fprintf(w, "%s\t%s\t%s\t%s\n",
					inst.Name, formatState(inst.State), inst.Image, inst.IPAddress)
			}
		}

		w.Flush()

		if listAll {
			fmt.Fprintf(os.Stderr, "\nTotal: %d instances (%d from libvirt, %d by self)\n",
				len(instances), countImported(instances), len(instances)-countImported(instances))
		}
	},
}

func init() {
	listCmd.Flags().BoolVarP(&listAll, "all", "a", false, "Show all details including CPU, memory, disk, creation date, and source")
	listCmd.Flags().BoolVarP(&listRefresh, "refresh", "r", false, "Refresh instance states from libvirt")
	rootCmd.AddCommand(listCmd)
}

func countImported(instances []*vm.Instance) int {
	count := 0
	for _, inst := range instances {
		if inst.Imported {
			count++
		}
	}
	return count
}
