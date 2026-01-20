package main

import (
	"log"

	"github.com/spf13/cobra"
	"github.com/user/vmcli/internal/logger"
)

var rootCmd = &cobra.Command{
	Use:   "vmcli",
	Short: "vmcli - multipass-style VM management for virt-manager",
}

func main() {
	if err := logger.InitLogger(); err != nil {
		log.Fatal("Failed to initialize logger:", err)
	}

	if err := rootCmd.Execute(); err != nil {
		log.Fatal(err)
	}
}
