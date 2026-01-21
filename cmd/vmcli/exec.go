package main

import (
	"fmt"
	"os"
	"os/exec"
	"strings"

	"github.com/spf13/cobra"
	"github.com/user/vmcli/pkg/libvirt"
	"github.com/user/vmcli/pkg/vm"
)

var execCmd = &cobra.Command{
	Use:   "exec <name> <command> [args...]",
	Short: "Execute a command in a VM instance",
	Long: `Execute a command in a running VM instance via QEMU Guest Agent or SSH.

This command runs the specified command inside the VM and returns its output.
It first tries to use QEMU Guest Agent (faster, no SSH setup needed).
If guest agent is not available, it falls back to SSH.

Prerequisites:
1. VM must be running
2. For QEMU Guest Agent: qemu-guest-agent must be installed and running in VM
3. For SSH fallback: VM must have an IP address and SSH accessible

For VMs created by vmcli: QEMU Guest Agent is set up automatically by cloud-init.
For imported VMs: Install qemu-guest-agent in the VM for best experience.

Usage:
  vmcli exec <name> <command> [args...]

Examples:
  # Simple command execution
  vmcli exec my-vm hostname
  vmcli exec my-vm ls -la /var/log

  # Commands with arguments
  vmcli exec my-vm cat /etc/os-release

  # Using SSH key (when guest agent is not available)
  vmcli exec my-vm -u root whoami

  # Using password with SSH (requires sshpass)
  vmcli exec my-vm -u root -p 123123 whoami

  # Install QEMU Guest Agent in imported VM (run inside VM):
  # sudo apt install qemu-guest-agent
  # sudo systemctl start qemu-guest-agent`,
	Args:              cobra.MinimumNArgs(2),
	ValidArgsFunction: completeVMNames,
	Run:               execRun,
}

var execUser string
var execPassword string
var execForceSSH bool

func execRun(cmd *cobra.Command, args []string) {
	name := args[0]

	remoteCmd := strings.Join(args[1:], " ")

	fmt.Printf("Executing in %s...\n", name)

	var output string
	var err error

	if !execForceSSH {
		output, err = executeWithGuestAgent(name, remoteCmd, 60)
		if err != nil {
			fmt.Printf("Guest agent not available: %v\n", err)
			fmt.Println("Falling back to SSH...")
		}
	}

	if err != nil || execForceSSH {
		output, err = executeInVM(name, remoteCmd, execUser, execPassword)
		if err != nil {
			fmt.Fprintf(os.Stderr, "\nError executing command in '%s':\n%v\n", name, err)
			fmt.Fprintf(os.Stderr, "Output: %s\n", output)

			if strings.Contains(err.Error(), "not running") {
				fmt.Fprintf(os.Stderr, "\nHint: Start the VM first:\n  vmcli start %s\n", name)
			} else if strings.Contains(err.Error(), "no IP address") {
				fmt.Fprintf(os.Stderr, "\nHint: No IP address. Check if VM is getting an IP from DHCP.\n")
			} else if strings.Contains(err.Error(), "Permission denied") || strings.Contains(err.Error(), "connection refused") {
				fmt.Fprintf(os.Stderr, "\nTroubleshooting steps:\n")
				fmt.Fprintf(os.Stderr, "1. For VMs created by vmcli: SSH keys are set up automatically\n")
				fmt.Fprintf(os.Stderr, "2. For imported VMs (like master):\n")
				fmt.Fprintf(os.Stderr, "   a) Install sshpass: sudo apt install sshpass\n")
				fmt.Fprintf(os.Stderr, "   b) Add your SSH key:\n")
				fmt.Fprintf(os.Stderr, "      cat ~/.ssh/id_ed25519.pub | vmcli exec %s -u root -p 123123 -- 'mkdir -p ~/.ssh && cat >> ~/.ssh/authorized_keys'\n", name)
				fmt.Fprintf(os.Stderr, "   c) Or use password each time:\n")
				fmt.Fprintf(os.Stderr, "      vmcli exec %s -u root -p 123123 -- <command>\n", name)
			} else if strings.Contains(err.Error(), "qemu-guest-agent") {
				fmt.Fprintf(os.Stderr, "\nHint: QEMU Guest Agent is not available in this VM.\n")
				fmt.Fprintf(os.Stderr, "To enable it, install qemu-guest-agent in the VM:\n")
				fmt.Fprintf(os.Stderr, "  sudo apt install qemu-guest-agent\n")
				fmt.Fprintf(os.Stderr, "  sudo systemctl start qemu-guest-agent\n")
			}

			os.Exit(1)
		}
	}

	fmt.Print(output)
}

func executeWithGuestAgent(name, command string, timeoutSeconds int) (string, error) {
	available, err := libvirt.IsGuestAgentAvailable(name)
	if err != nil {
		return "", fmt.Errorf("failed to check guest agent: %w", err)
	}

	if !available {
		return "", fmt.Errorf("QEMU Guest Agent is not available or not responding")
	}

	result, err := libvirt.ExecuteGuestCommand(name, command, timeoutSeconds)
	if err != nil {
		return "", err
	}

	if result.ExitCode != 0 {
		return result.Stdout + result.Stderr, fmt.Errorf("command exited with code %d", result.ExitCode)
	}

	return result.Stdout, nil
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
	if password != "" {
		sshpassPath, err := exec.LookPath("sshpass")
		if err != nil {
			return "", fmt.Errorf("sshpass is not installed. Please install it first:\n  sudo apt install sshpass\n\nThen try again with: vmcli exec <vm> -u %s -p <password> <command>", user)
		}
		if output, err := sshpassExecute(sshpassPath, ip, user, password, command); err == nil {
			return output, nil
		}
	}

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
	execCmd.Flags().BoolVarP(&execForceSSH, "ssh", "s", false, "Force SSH, skip guest agent")
	execCmd.RegisterFlagCompletionFunc("user", completeBoolean)
	execCmd.RegisterFlagCompletionFunc("password", completeBoolean)
	execCmd.RegisterFlagCompletionFunc("ssh", completeBoolean)

	rootCmd.AddCommand(execCmd)
}
