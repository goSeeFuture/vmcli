package main

import (
	"fmt"
	"log"

	"github.com/spf13/cobra"
	"github.com/user/vmcli/internal/logger"
	"github.com/user/vmcli/pkg/vm"
)

var rootCmd = &cobra.Command{
	Use:   "vmcli",
	Short: "vmcli - multipass-style VM management for virt-manager",
}

func main() {
	if err := logger.InitLogger(); err != nil {
		log.Fatal("Failed to initialize logger:", err)
	}

	checkInterruptedOperations()

	if err := rootCmd.Execute(); err != nil {
		log.Fatal(err)
	}
}

func checkInterruptedOperations() {
	interrupted, err := vm.DetectInterruptedOperations()
	if err != nil {
		return
	}

	if len(interrupted) > 0 {
		fmt.Printf("\n⚠️  WARNING: Found %d interrupted disk resize operation(s)\n", len(interrupted))
		fmt.Println("   Run 'vmcli recover' to check and recover operations.")
		fmt.Println()
	}
}
