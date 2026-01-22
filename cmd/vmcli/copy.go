package main

import (
	"fmt"
	"os"
	"os/exec"
	"strings"

	"github.com/spf13/cobra"
	"github.com/user/vmcli/pkg/vm"
)

var copyCmd = &cobra.Command{
	Use:   "cp <src> <dst>",
	Short: "Copy files between host and VM",
	Long: `Copy files between the host machine and a VM instance.

This command uses SCP to copy files. The VM must be running and have SSH
access configured with your public key.

Examples:
  # Copy file from host to VM
  vmcli cp ./file.txt my-vm:/home/ubuntu/
  
  # Copy file from VM to host
  vmcli cp my-vm:/home/ubuntu/file.txt ./
  
  # Copy directory recursively
  vmcli cp ./dir my-vm:/home/ubuntu/

Note: Use colon (:) to separate VM name from path.`,
	Args:              cobra.ExactArgs(2),
	ValidArgsFunction: completeVMNames,
	Run:               copyRun,
}

var copyUser string

func init() {
	copyCmd.Flags().StringVarP(&copyUser, "user", "u", "", "VM user (default: ubuntu)")
	rootCmd.AddCommand(copyCmd)
}

func copyRun(cmd *cobra.Command, args []string) {
	src := args[0]
	dst := args[1]

	srcVM, srcPath := parseVMPath(src)
	dstVM, dstPath := parseVMPath(dst)

	if srcVM != "" && dstVM != "" {
		fmt.Fprintf(os.Stderr, "Error: Cannot copy directly between two VMs\n")
		os.Exit(1)
	}

	if srcVM != "" {
		if err := copyFromVM(srcVM, srcPath, dstPath, copyUser); err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			os.Exit(1)
		}
	} else if dstVM != "" {
		if err := copyToVM(src, dstVM, dstPath, copyUser); err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			os.Exit(1)
		}
	} else {
		fmt.Fprintf(os.Stderr, "Error: At least one path must be a VM path (use format: vm-name:/path)\n")
		os.Exit(1)
	}
}

func parseVMPath(path string) (vmName, filePath string) {
	if strings.Contains(path, ":") {
		parts := strings.SplitN(path, ":", 2)
		return parts[0], parts[1]
	}
	return "", path
}

func copyToVM(localPath, vmName, remotePath, user string) error {
	if user == "" {
		user = "ubuntu"
	}

	inst, err := findInstance(vmName)
	if err != nil {
		return err
	}

	if inst.IPAddress == "" {
		return fmt.Errorf("VM '%s' has no IP address", vmName)
	}

	target := fmt.Sprintf("%s@%s:%s", user, inst.IPAddress, remotePath)

	scpArgs := []string{
		"-o", "StrictHostKeyChecking=no",
		"-o", "UserKnownHostsFile=/dev/null",
		"-o", "LogLevel=ERROR",
		"-r",
		localPath,
		target,
	}

	fmt.Printf("Copying '%s' to '%s'...\n", localPath, target)

	cmd := exec.Command("scp", scpArgs...)
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	return cmd.Run()
}

func copyFromVM(vmName, remotePath, localPath, user string) error {
	if user == "" {
		user = "ubuntu"
	}

	inst, err := findInstance(vmName)
	if err != nil {
		return err
	}

	if inst.IPAddress == "" {
		return fmt.Errorf("VM '%s' has no IP address", vmName)
	}

	source := fmt.Sprintf("%s@%s:%s", user, inst.IPAddress, remotePath)

	scpArgs := []string{
		"-o", "StrictHostKeyChecking=no",
		"-o", "UserKnownHostsFile=/dev/null",
		"-o", "LogLevel=ERROR",
		"-r",
		source,
		localPath,
	}

	fmt.Printf("Copying '%s' to '%s'...\n", source, localPath)

	cmd := exec.Command("scp", scpArgs...)
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	return cmd.Run()
}

func findInstance(name string) (*vm.Instance, error) {
	instances, err := vm.ListInstances()
	if err != nil {
		return nil, err
	}

	for _, inst := range instances {
		if inst.Name == name {
			return inst, nil
		}
	}

	return nil, fmt.Errorf("VM '%s' not found", name)
}
