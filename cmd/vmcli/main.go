package main

import (
	"fmt"
	"log"
	"os"
	"strings"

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

	if !isCompletionMode() {
		checkInterruptedOperations()
	}

	if err := rootCmd.Execute(); err != nil {
		log.Fatal(err)
	}
}

func isCompletionMode() bool {
	args := os.Args
	for _, arg := range args {
		if arg == "completion" ||
			arg == "__complete" ||
			arg == "__completeNoDesc" ||
			strings.HasPrefix(arg, "--generate-completion") ||
			strings.HasPrefix(arg, "completion=") {
			return true
		}
	}
	return false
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
