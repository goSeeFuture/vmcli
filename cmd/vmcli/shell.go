package main

import (
	"fmt"
	"os"
	"os/exec"
	"strings"
	"syscall"

	"github.com/spf13/cobra"
	"github.com/user/vmcli/pkg/vm"
)

var shellForceSSH bool

var shellCmd = &cobra.Command{
	Use:   "shell <name>",
	Short: "Open a shell in a VM instance",
	Long: `Open an interactive shell session in a VM instance.

This command connects to the VM via:
1. virsh console (if available) - direct serial console access
2. SSH (fallback) - if console is not available

Press Ctrl+] to exit from console mode.
Use Ctrl+D or 'exit' to exit from SSH mode.

Examples:
  vmcli shell my-vm                    # Connect to VM
  vmcli shell my-vm --ssh              # Force SSH mode
  vmcli shell my-vm -u root            # Connect as root user`,
	Args:              cobra.ExactArgs(1),
	ValidArgsFunction: completeVMNames,
	Run:               shellRun,
}

var shellUser string

func init() {
	shellCmd.Flags().BoolVarP(&shellForceSSH, "ssh", "s", false, "Force SSH mode, skip console")
	shellCmd.Flags().StringVarP(&shellUser, "user", "u", "", "SSH user (default: ubuntu)")
	shellCmd.RegisterFlagCompletionFunc("user", completeBoolean)
	shellCmd.RegisterFlagCompletionFunc("ssh", completeBoolean)
	rootCmd.AddCommand(shellCmd)
}

func shellRun(cmd *cobra.Command, args []string) {
	name := args[0]

	if shellForceSSH {
		runSSHShell(name, shellUser)
		return
	}

	err := runConsoleShell(name)
	if err != nil {
		fmt.Printf("Console not available: %v\n", err)
		fmt.Println("Falling back to SSH...")
		runSSHShell(name, shellUser)
	}
}

func runConsoleShell(name string) error {
	vmState, err := getVMState(name)
	if err != nil {
		return fmt.Errorf("failed to get VM state: %w", err)
	}

	if vmState != "running" && vmState != "run" {
		return fmt.Errorf("VM is not running (state: %s)", vmState)
	}

	fmt.Printf("Connecting to %s via console...\n", name)
	fmt.Println("Press Ctrl+] to exit")
	fmt.Println()

	cmd := exec.Command("script", "-qc", fmt.Sprintf("virsh console %s --force", name), "/dev/null")
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	cmd.SysProcAttr = &syscall.SysProcAttr{
		Setsid: true,
	}

	return cmd.Run()
}

func runSSHShell(name, user string) {
	if user == "" {
		user = "ubuntu"
	}

	instances, err := vm.ListInstances()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}

	var ipAddress string
	for _, inst := range instances {
		if inst.Name == name {
			ipAddress = inst.IPAddress
			break
		}
	}

	if ipAddress == "" {
		fmt.Fprintf(os.Stderr, "Error: VM '%s' has no IP address\n", name)
		os.Exit(1)
	}

	fmt.Printf("Connecting to %s (%s@%s) via SSH...\n", name, user, ipAddress)
	fmt.Println("Type 'exit' to disconnect")

	sshArgs := []string{
		"-o", "StrictHostKeyChecking=no",
		"-o", "UserKnownHostsFile=/dev/null",
		"-o", "LogLevel=ERROR",
		"-o", "RequestTTY=force",
		fmt.Sprintf("%s@%s", user, ipAddress),
	}

	cmd := exec.Command("ssh", sshArgs...)
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	if err := cmd.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "SSH connection failed: %v\n", err)
		os.Exit(1)
	}
}

func getVMState(name string) (string, error) {
	cmd := exec.Command("virsh", "domstate", name)
	output, err := cmd.Output()
	if err != nil {
		return "", err
	}
	state := strings.TrimSpace(string(output))
	state = strings.ToLower(state)
	if strings.HasPrefix(state, "shut") {
		return "stopped", nil
	}
	if state == "running" || state == "run" {
		return "running", nil
	}
	return state, nil
}
