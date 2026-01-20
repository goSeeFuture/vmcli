package main

import (
	"fmt"
	"os"
	"text/tabwriter"

	"github.com/spf13/cobra"
	"github.com/user/vmcli/pkg/vm"
)

var listCmd = &cobra.Command{
	Use:   "list",
	Short: "List all VM instances",
	Run: func(cmd *cobra.Command, args []string) {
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
		fmt.Fprintln(w, "NAME\tSTATE\tIMAGE\tIP ADDRESS")

		for _, inst := range instances {
			fmt.Fprintf(w, "%s\t%s\t%s\t%s\n",
				inst.Name, inst.State, inst.Image, inst.IPAddress)
		}

		w.Flush()
	},
}

func init() {
	rootCmd.AddCommand(listCmd)
}
