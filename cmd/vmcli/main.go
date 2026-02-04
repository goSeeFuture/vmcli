package main

import (
	"fmt"
	"log"
	"os"
	"os/exec"
	"strings"

	"github.com/spf13/cobra"
	"github.com/user/vmcli/internal/logger"
	"github.com/user/vmcli/pkg/vm"
)

var rootCmd = &cobra.Command{
	Use:   "vmcli",
	Short: "vmcli - multipass-style VM management for virt-manager",
}

// Dependencies to check
type Dependency struct {
	Name        string
	Required    bool
	Description string
}

var dependencies = []Dependency{
	{"virsh", true, "VM lifecycle management"},
	{"qemu-img", true, "Disk image operations"},
	{"ssh", false, "SSH connections to VMs"},
	{"cloud-localds", false, "Cloud-init ISO creation"},
}

// checkDependency checks if a command exists in PATH
func checkDependency(name string) bool {
	_, err := exec.LookPath(name)
	return err == nil
}

// getDependencyStatus returns formatted status string for all dependencies
func getDependencyStatus() string {
	var status strings.Builder
	status.WriteString("\n\nDependencies:\n")

	for _, dep := range dependencies {
		installed := checkDependency(dep.Name)
		statusMark := "✓"
		if !installed {
			statusMark = "✗"
		}

		reqMark := ""
		if dep.Required {
			reqMark = " [required]"
		}

		status.WriteString(fmt.Sprintf("  %s %s%s - %s\n", statusMark, dep.Name, reqMark, dep.Description))
	}

	return status.String()
}

func main() {
	if err := logger.InitLogger(); err != nil {
		log.Fatal("Failed to initialize logger:", err)
	}

	// Set custom help function with dependency status
	setCustomHelpFunc()

	if !isCompletionMode() {
		checkInterruptedOperations()
	}

	if err := rootCmd.Execute(); err != nil {
		log.Fatal(err)
	}
}

func setCustomHelpFunc() {
	// Save original help function
	originalHelpFunc := rootCmd.HelpFunc()

	// Set custom help function that adds dependency status
	rootCmd.SetHelpFunc(func(cmd *cobra.Command, args []string) {
		// Call original help to print standard help
		originalHelpFunc(cmd, args)

		// Print dependency status
		fmt.Print(getDependencyStatus())
	})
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
