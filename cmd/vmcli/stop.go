// cmd/vmcli/stop.go
package main

import (
	"fmt"
	"log"

	"github.com/spf13/cobra"
	"github.com/user/vmcli/pkg/vm"
)

var stopCmd = &cobra.Command{
	Use:               "stop <name>",
	Short:             "Stop a VM instance",
	Args:              cobra.ExactArgs(1),
	ValidArgsFunction: completeInstanceNames,
	Run: func(cmd *cobra.Command, args []string) {
		name := args[0]
		if err := vm.StopInstance(name); err != nil {
			log.Fatal(err)
		}
		fmt.Printf("Stopped: %s\n", name)
	},
}

func init() {
	rootCmd.AddCommand(stopCmd)
}
