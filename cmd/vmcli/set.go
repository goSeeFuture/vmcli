// cmd/vmcli/set.go
package main

import (
	"fmt"
	"log"

	"github.com/spf13/cobra"
	"github.com/user/vmcli/pkg/vm"
)

var setCmd = &cobra.Command{
	Use:   "set <key>=<value>",
	Short: "Set instance property",
	Long: `Set instance property.

Currently supports:
  - disk: Resize the disk (requires stopped VM)
    Example: vmcli set my-vm.disk=20G`,
	Args:              cobra.ExactArgs(1),
	ValidArgsFunction: completeSetArgs,
	Run:               setRun,
}

func completeSetArgs(cmd *cobra.Command, args []string, toComplete string) ([]string, cobra.ShellCompDirective) {
	if len(args) == 0 {
		var completions []string
		instances, _ := vm.ListInstances()
		for _, inst := range instances {
			completions = append(completions, inst.Name+".disk=")
		}
		return completions, cobra.ShellCompDirectiveNoFileComp
	}
	return nil, cobra.ShellCompDirectiveNoFileComp
}

func setRun(cmd *cobra.Command, args []string) {
	arg := args[0]

	if !containsEquals(arg) {
		log.Fatal("format: key=value")
	}

	key, value := splitOnce(arg, "=")

	if !endsWithDotProperty(key) {
		log.Fatalf("Invalid property format. Use: <instance>.<property>=<value>")
	}

	instanceName := stripSuffix(key, ".disk")

	switch {
	case endsWith(key, ".disk"):
		runSetDisk(instanceName, value, cmd)
	default:
		log.Fatalf("Unknown property: %s", key)
	}
}

func containsEquals(s string) bool {
	for i := 0; i < len(s); i++ {
		if s[i] == '=' {
			return true
		}
	}
	return false
}

func endsWith(s, suffix string) bool {
	return len(s) >= len(suffix) && s[len(s)-len(suffix):] == suffix
}

func endsWithDotProperty(s string) bool {
	return endsWith(s, ".disk")
}

func stripSuffix(s, suffix string) string {
	if endsWith(s, suffix) {
		return s[:len(s)-len(suffix)]
	}
	return s
}

var setProgress bool

func runSetDisk(instanceName, newSize string, cmd *cobra.Command) {
	fmt.Printf("Resizing disk for %s to %s\n", instanceName, newSize)

	showProgress, _ := cmd.Flags().GetBool("progress")
	if err := vm.ResizeDiskWithProgress(instanceName, newSize, showProgress); err != nil {
		log.Fatalf("Failed to resize disk: %v", err)
	}

	fmt.Printf("Resize completed successfully\n")
}

func init() {
	setCmd.Flags().BoolVar(&setProgress, "progress", true, "Show progress bar during resize")
	setCmd.RegisterFlagCompletionFunc("progress", completeBoolean)

	rootCmd.AddCommand(setCmd)
}

func completeBoolean(cmd *cobra.Command, args []string, toComplete string) ([]string, cobra.ShellCompDirective) {
	return []string{"true", "false"}, cobra.ShellCompDirectiveNoFileComp
}
