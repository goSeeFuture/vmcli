// cmd/vmcli/get.go
package main

import (
	"fmt"
	"log"

	"github.com/spf13/cobra"
	"github.com/user/vmcli/pkg/vm"
)

var getCmd = &cobra.Command{
	Use:   "get <key>",
	Short: "Get instance property",
	Long: `Get instance property.

Examples:
  vmcli get <instance>.disk  # Get disk information
  vmcli get history          # Show resize operation history`,
	Args:              cobra.ExactArgs(1),
	ValidArgsFunction: completeGetArgs,
	Run:               getRun,
}

func completeGetArgs(cmd *cobra.Command, args []string, toComplete string) ([]string, cobra.ShellCompDirective) {
	if len(args) == 0 {
		var completions []string
		instances, _ := vm.ListInstances()
		for _, inst := range instances {
			completions = append(completions, inst.Name+".disk")
		}
		completions = append(completions, "history")
		return completions, cobra.ShellCompDirectiveNoFileComp
	}
	return nil, cobra.ShellCompDirectiveNoFileComp
}

func getRun(cmd *cobra.Command, args []string) {
	arg := args[0]

	if arg == "history" {
		runGetHistory(cmd, []string{})
		return
	}

	if !containsDot(arg) {
		log.Fatalf("Invalid format. Use: <instance>.<property>")
	}

	instanceName, property := splitOnce(arg, ".")

	switch property {
	case "disk":
		runGetDisk(instanceName)
	default:
		log.Fatalf("Unknown property: %s", property)
	}
}

func containsDot(s string) bool {
	for i := 0; i < len(s); i++ {
		if s[i] == '.' {
			return true
		}
	}
	return false
}

func splitOnce(s, sep string) (string, string) {
	for i := 0; i <= len(s)-len(sep); i++ {
		if s[i:i+len(sep)] == sep {
			return s[:i], s[i+len(sep):]
		}
	}
	return s, ""
}

func runGetDisk(instanceName string) {
	info, err := vm.GetDiskInfo(instanceName)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf("Disk information for %s:\n", instanceName)
	fmt.Printf("  Current size: %s\n", info.CurrentSize)
	fmt.Printf("  Path: %s\n", info.Path)
	fmt.Printf("  Format: %s\n", info.Format)
}

var getHistoryLimit int

func runGetHistory(cmd *cobra.Command, args []string) {
	var instanceName string
	if len(args) > 0 {
		instanceName = args[0]
	}

	limit, _ := cmd.Flags().GetInt("limit")

	entries, err := vm.GetAllHistory(limit)
	if err != nil {
		log.Fatal(err)
	}

	if instanceName != "" {
		filtered := []vm.ResizeHistoryEntry{}
		for _, e := range entries {
			if e.InstanceName == instanceName {
				filtered = append(filtered, e)
			}
		}
		entries = filtered
	}

	if limit > 0 && len(entries) > limit {
		entries = entries[:limit]
	}

	fmt.Println("Resize Operation History:")
	fmt.Println("==========================")

	count := 0
	for _, entry := range entries {
		fmt.Printf("\n%d. %s -> %s\n", count+1, entry.InstanceName, entry.NewSize)
		fmt.Printf("   Status: %s\n", entry.Status)
		fmt.Printf("   Time: %s\n", entry.StartTime.Format("2006-01-02 15:04:05"))
		fmt.Printf("   Duration: %v\n", entry.Duration)
		if entry.ErrorMessage != "" {
			fmt.Printf("   Error: %s\n", entry.ErrorMessage)
		}
		count++
		if limit > 0 && count >= limit {
			break
		}
	}

	fmt.Printf("\nTotal: %d operations\n", len(entries))
}

var getHistoryCmd = &cobra.Command{
	Use:   "history [instance]",
	Short: "Show disk resize operation history",
	Long: `Show disk resize operation history.

Examples:
  vmcli get history           # Show all history
  vmcli get history my-vm     # Show history for specific instance
  vmcli get history --limit 10`,
	Args:              cobra.RangeArgs(0, 1),
	ValidArgsFunction: completeInstanceNames,
	Run:               runGetHistory,
}

func init() {
	getCmd.AddCommand(getHistoryCmd)
	getHistoryCmd.Flags().IntVar(&getHistoryLimit, "limit", 0, "Limit number of entries")
	getHistoryCmd.RegisterFlagCompletionFunc("limit", completeNumbers)

	rootCmd.AddCommand(getCmd)
}

func completeNumbers(cmd *cobra.Command, args []string, toComplete string) ([]string, cobra.ShellCompDirective) {
	numbers := []string{"5", "10", "20", "50", "100"}
	var result []string
	for _, n := range numbers {
		if len(toComplete) == 0 || n == toComplete[:len(toComplete)] {
			result = append(result, n)
		}
	}
	return result, cobra.ShellCompDirectiveNoFileComp
}
