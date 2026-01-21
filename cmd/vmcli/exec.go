package main

import (
	"fmt"
	"os"
	"os/exec"
	"strings"

	"github.com/spf13/cobra"
	"github.com/user/vmcli/pkg/vm"
)

var execCmd = &cobra.Command{
	Use:   "exec <name> <command> [args...]",
	Short: "Execute a command in a VM instance",
	Long: `Execute a command in a running VM instance via SSH.

This command runs the specified command inside the VM and returns its output.

Prerequisites:
1. VM must be running and have an IP address
2. SSH must be accessible (port 22 open)
3. Either:
   - SSH public key in VM's authorized_keys (recommended), OR
   - Password-based SSH access with -p flag

For VMs created by vmcli: SSH keys are set up automatically by cloud-init.
For imported VMs: You need to set up SSH access first (see examples).

Usage:
  vmcli exec <name> <command> [args...]

Examples:
  # Using SSH key (recommended - no password needed)
  vmcli exec my-vm hostname
  vmcli exec my-vm ls -la /var/log

  # Using password authentication (requires sshpass)
  vmcli exec my-vm -u root -p 123123 whoami

  # Set up SSH key for imported VM (first time setup)
  cat ~/.ssh/id_ed25519.pub | vmcli exec master -u root -p 123123 'mkdir -p ~/.ssh && cat >> ~/.ssh/authorized_keys'

  # After SSH key is set up, use without password
  vmcli exec master uname -a`,
	Args:              cobra.MinimumNArgs(2),
	ValidArgsFunction: completeVMNames,
	Run:               execRun,
}

var execUser string
var execPassword string

func execRun(cmd *cobra.Command, args []string) {
	name := args[0]

	// The command to execute is everything after the VM name
	remoteCmd := strings.Join(args[1:], " ")

	fmt.Printf("Executing in %s...\n", name)

	output, err := executeInVM(name, remoteCmd, execUser, execPassword)
	if err != nil {
		fmt.Fprintf(os.Stderr, "\nError executing command in '%s':\n%v\n", name, err)
		fmt.Fprintf(os.Stderr, "SSH output: %s\n", output)

		// Provide helpful troubleshooting hints
		if strings.Contains(err.Error(), "not running") {
			fmt.Fprintf(os.Stderr, "\nHint: Start the VM first:\n  vmcli start %s\n", name)
		} else if strings.Contains(err.Error(), "no IP address") {
			fmt.Fprintf(os.Stderr, "\nHint: No IP address. Check if VM is getting an IP from DHCP.\n")
		} else if strings.Contains(err.Error(), "Permission denied") || strings.Contains(err.Error(), "connection refused") || strings.Contains(output, "Permission denied") {
			fmt.Fprintf(os.Stderr, "\nTroubleshooting steps:\n")
			fmt.Fprintf(os.Stderr, "1. For VMs created by vmcli: SSH keys are set up automatically\n")
			fmt.Fprintf(os.Stderr, "2. For imported VMs (like master):\n")
			fmt.Fprintf(os.Stderr, "   a) Install sshpass: sudo apt install sshpass\n")
			fmt.Fprintf(os.Stderr, "   b) Add your SSH key:\n")
			fmt.Fprintf(os.Stderr, "      cat ~/.ssh/id_ed25519.pub | vmcli exec %s -u root -p 123123 -- 'mkdir -p ~/.ssh && cat >> ~/.ssh/authorized_keys'\n", name)
			fmt.Fprintf(os.Stderr, "   c) Or use password each time:\n")
			fmt.Fprintf(os.Stderr, "      vmcli exec %s -u root -p 123123 -- <command>\n", name)
		}

		os.Exit(1)
	}

	fmt.Print(output)
}

func executeInVM(name, command, user, password string) (string, error) {
	if user == "" {
		user = "ubuntu"
	}

	instances, err := vm.ListInstances()
	if err != nil {
		return "", fmt.Errorf("failed to list instances: %w", err)
	}

	var ipAddress string
	var instState string
	for _, inst := range instances {
		if inst.Name == name {
			instState = inst.State
			if inst.State != "running" {
				return "", fmt.Errorf("VM '%s' is not running (state: %s)", name, inst.State)
			}
			ipAddress = inst.IPAddress
			break
		}
	}

	if ipAddress == "" {
		return "", fmt.Errorf("VM '%s' not found or has no IP address (state: %s)", name, instState)
	}

	return sshExecute(ipAddress, user, password, command)
}

func sshExecute(ip, user, password, command string) (string, error) {
	// If password provided, check if sshpass is available first
	if password != "" {
		sshpassPath, err := exec.LookPath("sshpass")
		if err != nil {
			return "", fmt.Errorf("sshpass is not installed. Please install it first:\n  sudo apt install sshpass\n\nThen try again with: vmcli exec %s -u %s -p <password> %s", ip, user, command)
		}
		if output, err := sshpassExecute(sshpassPath, ip, user, password, command); err == nil {
			return output, nil
		}
		// sshpass failed, continue to try public key
	}

	// Try public key authentication
	return sshPubkeyExecute(ip, user, command)
}

func sshPubkeyExecute(ip, user, command string) (string, error) {
	sshArgs := []string{
		"-o", "StrictHostKeyChecking=no",
		"-o", "UserKnownHostsFile=/dev/null",
		"-o", "LogLevel=ERROR",
		"-o", "ConnectTimeout=3",
		"-o", "BatchMode=yes",
		"-o", "PreferredAuthentications=publickey",
		fmt.Sprintf("%s@%s", user, ip),
		command,
	}

	cmd := exec.Command("ssh", sshArgs...)
	output, err := cmd.CombinedOutput()
	return string(output), err
}

func sshpassExecute(sshpassPath, ip, user, password, command string) (string, error) {
	args := []string{
		"-p", password,
		"ssh",
		"-o", "StrictHostKeyChecking=no",
		"-o", "UserKnownHostsFile=/dev/null",
		"-o", "LogLevel=ERROR",
		"-o", "ConnectTimeout=3",
		fmt.Sprintf("%s@%s", user, ip),
		command,
	}

	cmd := exec.Command(sshpassPath, args...)
	output, err := cmd.CombinedOutput()
	return string(output), err
}

func init() {
	execCmd.Flags().StringVarP(&execUser, "user", "u", "", "SSH user (default: ubuntu)")
	execCmd.Flags().StringVarP(&execPassword, "password", "p", "", "SSH password (requires sshpass)")
	execCmd.RegisterFlagCompletionFunc("user", completeBoolean)
	execCmd.RegisterFlagCompletionFunc("password", completeBoolean)

	rootCmd.AddCommand(execCmd)
}
