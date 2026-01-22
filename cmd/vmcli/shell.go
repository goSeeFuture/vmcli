package main

import (
	"fmt"
	"os"
	"os/exec"
	"strings"
	"time"

	"github.com/spf13/cobra"
	"github.com/user/vmcli/pkg/vm"
)

var shellUser string
var shellTimeout int

var shellCmd = &cobra.Command{
	Use:   "shell <name>",
	Short: "Open a shell in a VM instance",
	Long: `Open an interactive shell session in a VM instance via SSH.

This command connects to the VM via SSH. The VM must have an IP address
assigned and SSH access configured.

Examples:
  vmcli shell my-vm            # Connect to VM via SSH
  vmcli shell my-vm -u root    # Connect as root user
  vmcli shell my-vm -t 30      # 30 second timeout for startup`,
	Args:              cobra.ExactArgs(1),
	ValidArgsFunction: completeVMNames,
	Run:               shellRun,
}

func init() {
	shellCmd.Flags().StringVarP(&shellUser, "user", "u", "", "SSH user (default: ubuntu)")
	shellCmd.Flags().IntVarP(&shellTimeout, "timeout", "t", 30, "Timeout in seconds for connection attempts")
	shellCmd.RegisterFlagCompletionFunc("user", completeBoolean)
	rootCmd.AddCommand(shellCmd)
}

func shellRun(cmd *cobra.Command, args []string) {
	name := args[0]

	instances, err := vm.ListInstances()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}

	var inst *vm.Instance
	for i := range instances {
		if instances[i].Name == name {
			inst = instances[i]
			break
		}
	}

	if inst == nil {
		fmt.Fprintf(os.Stderr, "Error: VM '%s' not found\n", name)
		os.Exit(1)
	}

	if inst.IPAddress == "" {
		if err := startAndWaitForIP(name, inst, shellTimeout); err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			os.Exit(1)
		}
	}

	runSSHShell(name, shellUser, inst.IPAddress)
}

func startAndWaitForIP(name string, inst *vm.Instance, timeoutSeconds int) error {
	state, err := getVMState(name)
	if err != nil {
		return fmt.Errorf("failed to check VM state: %w", err)
	}

	if !strings.Contains(strings.ToLower(state), "running") {
		fmt.Printf("VM '%s' is stopped. Starting...\n", name)
		if err := startVM(name); err != nil {
			return fmt.Errorf("failed to start VM: %w", err)
		}
	}

	fmt.Println("Waiting for VM to obtain IP address...")
	maxWait := timeoutSeconds
	for i := 0; i < maxWait; i++ {
		time.Sleep(1 * time.Second)

		instances, _ := vm.ListInstances()
		for _, instance := range instances {
			if instance.Name == name && instance.IPAddress != "" {
				inst.IPAddress = instance.IPAddress
				return nil
			}
		}

		if i > 0 && i%10 == 0 && i < maxWait-1 {
			fmt.Printf("Still waiting... (%d/%d seconds)\n", i, maxWait)
		}
	}

	return fmt.Errorf("VM started but no IP address assigned after %d seconds", maxWait)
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

func startVM(name string) error {
	cmd := exec.Command("virsh", "start", name)
	output, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("virsh start failed: %w, output: %s", err, string(output))
	}
	return nil
}

func runSSHShell(name, user, ipAddress string) {
	if user == "" {
		user = "ubuntu"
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

	sshCmd := exec.Command("ssh", sshArgs...)
	sshCmd.Stdin = os.Stdin
	sshCmd.Stdout = os.Stdout
	sshCmd.Stderr = os.Stderr

	if err := sshCmd.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "SSH connection failed: %v\n", err)
		os.Exit(1)
	}
}
