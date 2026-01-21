// cmd/vmcli/start.go
package main

import (
	"fmt"
	"log"

	"github.com/spf13/cobra"
	"github.com/user/vmcli/pkg/vm"
)

var startCmd = &cobra.Command{
	Use:               "start <name>",
	Short:             "Start a VM instance",
	Args:              cobra.ExactArgs(1),
	ValidArgsFunction: completeInstanceNames,
	Run: func(cmd *cobra.Command, args []string) {
		name := args[0]
		if err := vm.StartInstance(name); err != nil {
			log.Fatal(err)
		}
		fmt.Printf("Started: %s\n", name)
	},
}

func init() {
	rootCmd.AddCommand(startCmd)
}
