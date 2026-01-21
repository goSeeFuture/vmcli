// cmd/vmcli/delete.go
package main

import (
	"fmt"
	"log"

	"github.com/spf13/cobra"
	"github.com/user/vmcli/pkg/vm"
)

var deleteCmd = &cobra.Command{
	Use:               "delete <name>",
	Short:             "Delete a VM instance",
	Args:              cobra.ExactArgs(1),
	ValidArgsFunction: completeInstanceNames,
	Run: func(cmd *cobra.Command, args []string) {
		name := args[0]
		purge, _ := cmd.Flags().GetBool("purge")

		if err := vm.DeleteInstance(name, purge); err != nil {
			log.Fatal(err)
		}
		fmt.Printf("Deleted: %s\n", name)
	},
}

func init() {
	deleteCmd.Flags().Bool("purge", false, "Also remove instance disk")
	rootCmd.AddCommand(deleteCmd)
}
