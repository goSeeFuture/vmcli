// cmd/vmcli/sync.go
package main

import (
	"fmt"
	"log"
	"os"

	"github.com/spf13/cobra"
	"github.com/user/vmcli/pkg/libvirt"
	"github.com/user/vmcli/pkg/vm"
)

var syncCmd = &cobra.Command{
	Use:   "sync [instance]",
	Short: "Sync VM instances with libvirt",
	Long: `Sync VM instances with libvirt for virt-manager visibility.

This command registers vmcli-managed instances with libvirt,
making them visible in virt-manager.

Examples:
  vmcli sync                 # Sync all instances
  vmcli sync test-vm         # Sync specific instance`,
	Args:              cobra.RangeArgs(0, 1),
	ValidArgsFunction: completeInstanceNames,
	Run:               syncRun,
}

var syncDryRun bool
var syncForce bool

func syncRun(cmd *cobra.Command, args []string) {
	if len(args) == 0 {
		if err := syncAllInstances(); err != nil {
			log.Fatal(err)
		}
	} else {
		if err := syncInstance(args[0]); err != nil {
			log.Fatal(err)
		}
	}
}

func syncAllInstances() error {
	instances, err := vm.ListInstances()
	if err != nil {
		return fmt.Errorf("failed to list instances: %w", err)
	}

	fmt.Printf("Syncing %d instances with libvirt...\n", len(instances))

	success := 0
	failed := 0

	for _, inst := range instances {
		if err := syncInstanceInternal(inst.Name, syncDryRun, syncForce); err != nil {
			fmt.Printf("✗ Failed to sync %s: %v\n", inst.Name, err)
			failed++
		} else {
			if !syncDryRun {
				fmt.Printf("✓ Synced %s\n", inst.Name)
			} else {
				fmt.Printf("Would sync %s\n", inst.Name)
			}
			success++
		}
	}

	if syncDryRun {
		fmt.Printf("\nDry run: %d would be synced, %d skipped\n", success, failed)
	} else {
		fmt.Printf("\nSynced: %d, failed: %d\n", success, failed)
	}

	return nil
}

func syncInstance(name string) error {
	return syncInstanceInternal(name, syncDryRun, syncForce)
}

func syncInstanceInternal(name string, dryRun, force bool) error {
	inst, err := vm.LoadInstance(name)
	if err != nil {
		return fmt.Errorf("instance not found: %w", err)
	}

	diskPath := getDiskPath(inst)
	if _, err := os.Stat(diskPath); os.IsNotExist(err) {
		return fmt.Errorf("disk not found: %s", diskPath)
	}

	if dryRun {
		return nil
	}

	if libvirt.IsRegistered(name) && !force {
		return fmt.Errorf("already registered (use --force to re-register)")
	}

	if force {
		libvirt.UnregisterDomain(name)
	}

	memoryMB, _ := libvirt.ParseMemory(inst.Memory)
	if memoryMB <= 0 {
		memoryMB = 1024
	}

	if err := libvirt.RegisterDomain(name, diskPath, inst.CPUs, memoryMB, inst.NetworkType); err != nil {
		return fmt.Errorf("failed to register: %w", err)
	}

	return nil
}

func getDiskPath(inst *vm.Instance) string {
	home, _ := os.UserHomeDir()
	return fmt.Sprintf("%s/.local/share/vmcli/instances/%s.qcow2", home, inst.Name)
}

func init() {
	syncCmd.Flags().BoolVar(&syncDryRun, "dry-run", false, "Show what would be done")
	syncCmd.Flags().BoolVar(&syncForce, "force", false, "Force re-register existing instances")
	syncCmd.RegisterFlagCompletionFunc("dry-run", completeBoolean)
	syncCmd.RegisterFlagCompletionFunc("force", completeBoolean)

	rootCmd.AddCommand(syncCmd)
}
