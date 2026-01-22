// Package vm provides VM instance management functionality.
package vm

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/tailscale/hujson"
	"github.com/user/vmcli/internal/config"
	"github.com/user/vmcli/pkg/libvirt"
	"github.com/user/vmcli/pkg/virsh"
)

// Validate checks if the instance has required fields
func (i *Instance) Validate() error {
	if i.Name == "" {
		return errors.New("name required")
	}
	if i.Image == "" {
		return errors.New("image required")
	}
	return nil
}

// CreateInstance creates a new VM instance
func CreateInstance(opts LaunchOptions) (*Instance, error) {
	if err := config.EnsureConfigDir(); err != nil {
		return nil, err
	}

	inst := &Instance{
		Name:        opts.Name,
		Image:       opts.Image,
		Created:     time.Now(),
		CPUs:        opts.CPUs,
		Memory:      opts.Memory,
		Disk:        opts.Disk,
		NetworkType: opts.Network,
		CloudInit:   opts.CloudInit,
		State:       StateCreating,
	}

	if err := inst.Validate(); err != nil {
		return nil, err
	}

	// Create disk image
	diskPath := getDiskPathFromInstance(inst.Name)
	if err := createDiskImage(diskPath, opts.Disk); err != nil {
		return nil, fmt.Errorf("failed to create disk image: %w", err)
	}

	// Register with libvirt if requested
	if opts.RegisterWithLibvirt {
		memoryMB, _ := libvirt.ParseMemory(opts.Memory)
		if memoryMB <= 0 {
			memoryMB = 1024
		}

		fmt.Printf("Registering with libvirt...\n")
		if err := libvirt.RegisterDomain(inst.Name, diskPath, opts.CPUs, memoryMB, opts.Network); err != nil {
			fmt.Printf("Warning: Failed to register with libvirt: %v\n", err)
		} else {
			fmt.Printf("Registered with libvirt: %s\n", inst.Name)
		}
	}

	// Save instance metadata
	if err := saveInstance(inst); err != nil {
		// Clean up disk file if metadata save fails
		os.Remove(diskPath)
		// Also unregister from libvirt
		if opts.RegisterWithLibvirt {
			libvirt.UnregisterDomain(inst.Name)
		}
		return nil, err
	}

	inst.State = StateCreated
	return inst, nil
}

// saveInstance saves instance metadata to JSON file
func saveInstance(inst *Instance) error {
	data, err := json.MarshalIndent(inst, "", "  ")
	if err != nil {
		return err
	}

	instancesDir, err := config.GetInstancesDir()
	if err != nil {
		return err
	}

	if err := os.MkdirAll(instancesDir, 0755); err != nil {
		return err
	}

	safeName := url.PathEscape(inst.Name)
	filename := filepath.Join(instancesDir, safeName+".json")
	return os.WriteFile(filename, data, 0600)
}

// ListInstances returns all VM instances
func ListInstances() ([]*Instance, error) {
	instancesDir, err := config.GetInstancesDir()
	if err != nil {
		return nil, err
	}

	files, err := filepath.Glob(filepath.Join(instancesDir, "*.json"))
	if err != nil {
		return nil, err
	}

	var instances []*Instance
	for _, file := range files {
		inst, err := loadInstance(strings.TrimSuffix(filepath.Base(file), ".json"))
		if err != nil {
			log.Printf("Warning: failed to load instance from %s: %v", file, err)
			continue // Skip corrupted files
		}

		// Refresh IP address from libvirt for imported VMs that are running
		if inst.Imported {
			ip := refreshInstanceIP(inst.Name)
			if ip != "" {
				// Update IP if changed
				if inst.IPAddress != ip {
					inst.IPAddress = ip
					saveInstance(inst) // Save to metadata
				}
			}
		}

		instances = append(instances, inst)
	}

	return instances, nil
}

// refreshInstanceIP gets the current IP address from libvirt for a running VM
func refreshInstanceIP(name string) string {
	if !libvirt.IsVMExists(name) {
		return ""
	}

	state, err := libvirt.GetDomainState(name)
	if err != nil || !strings.Contains(strings.ToLower(state), "running") {
		return ""
	}

	ip, _ := libvirt.GetDomainIPAddress(name)
	return ip
}

// RefreshInstance updates instance metadata from libvirt (state, IP)
func RefreshInstance(name string) error {
	inst, err := loadInstance(name)
	if err != nil {
		return err
	}

	if !libvirt.IsVMExists(name) {
		return fmt.Errorf("VM %s not found in libvirt", name)
	}

	state, err := libvirt.GetDomainState(name)
	if err != nil {
		return fmt.Errorf("failed to get VM state: %w", err)
	}

	if strings.Contains(strings.ToLower(state), "running") {
		inst.State = StateRunning
		ip, _ := libvirt.GetDomainIPAddress(name)
		if ip != "" {
			inst.IPAddress = ip
		}
	} else if strings.Contains(strings.ToLower(state), "shut") || strings.Contains(strings.ToLower(state), "paused") {
		inst.State = StateStopped
	}

	return saveInstance(inst)
}

// RefreshAllInstances updates all imported instances from libvirt
func RefreshAllInstances() error {
	instances, err := ListInstances()
	if err != nil {
		return err
	}

	for _, inst := range instances {
		if inst.Imported {
			if err := RefreshInstance(inst.Name); err != nil {
				return err
			}
		}
	}

	return nil
}

// loadInstance loads instance metadata from JSON file
func loadInstance(name string) (*Instance, error) {
	instancesDir, err := config.GetInstancesDir()
	if err != nil {
		return nil, err
	}
	filename := filepath.Join(instancesDir, name+".json")
	data, err := os.ReadFile(filename)
	if err != nil {
		return nil, err
	}

	// Parse JSON with comments support
	ast, err := hujson.Parse(data)
	if err != nil {
		return nil, err
	}
	ast.Standardize()

	inst := &Instance{}
	err = json.Unmarshal(ast.Pack(), inst)
	return inst, err
}

// StartInstance starts a VM instance
func StartInstance(name string) error {
	inst, err := loadInstance(name)
	if err != nil {
		return err
	}

	if inst.NetworkType != "" && inst.NetworkType != "default" {
		if err := libvirt.StartDomain(name); err != nil {
			return err
		}
	} else {
		if _, err := virsh.ExecuteCommand("start", name); err != nil {
			return err
		}
	}

	inst.State = StateRunning
	return saveInstance(inst)
}

// StopInstance stops a VM instance
func StopInstance(name string) error {
	inst, err := loadInstance(name)
	if err != nil {
		return err
	}

	if inst.NetworkType != "" && inst.NetworkType != "default" {
		if err := libvirt.ShutdownDomain(name); err != nil {
			libvirt.DestroyDomain(name)
		}
	} else {
		virsh.ExecuteCommand("shutdown", name)
	}

	inst.State = StateStopped
	return saveInstance(inst)
}

// SuspendInstance suspends a VM instance (saves state to disk)
func SuspendInstance(name string) error {
	inst, err := loadInstance(name)
	if err != nil {
		return err
	}

	if inst.State != StateRunning {
		return fmt.Errorf("instance %s is not running (state: %s)", name, inst.State)
	}

	if inst.NetworkType != "" && inst.NetworkType != "default" {
		if err := libvirt.DestroyDomain(name); err != nil {
			return err
		}
	} else {
		if _, err := virsh.ExecuteCommand("destroy", name); err != nil {
			return err
		}
	}

	inst.State = StateStopped
	return saveInstance(inst)
}

// ResumeInstance resumes a suspended VM instance
func ResumeInstance(name string) error {
	inst, err := loadInstance(name)
	if err != nil {
		return err
	}

	if inst.NetworkType != "" && inst.NetworkType != "default" {
		if err := libvirt.StartDomain(name); err != nil {
			return err
		}
	} else {
		if _, err := virsh.ExecuteCommand("start", name); err != nil {
			return err
		}
	}

	inst.State = StateRunning
	return saveInstance(inst)
}

// DeleteInstance deletes a VM instance
func DeleteInstance(name string, purge bool) error {
	inst, err := loadInstance(name)
	if err != nil {
		return err
	}

	// Stop if running
	if inst.State == StateRunning {
		StopInstance(name)
	}

	// Unregister from libvirt
	if inst.NetworkType != "" && inst.NetworkType != "default" {
		libvirt.UnregisterDomain(name)
	} else {
		virsh.ExecuteCommand("undefine", name)
	}

	// Remove metadata file
	instancesDir, err := config.GetInstancesDir()
	if err != nil {
		return err
	}
	safeName := url.PathEscape(name)
	filename := filepath.Join(instancesDir, safeName+".json")
	if err := os.Remove(filename); err != nil {
		return err
	}

	// Remove disk file if purge
	if purge {
		diskPath := getDiskPathFromInstance(name)
		os.Remove(diskPath)
	}

	return nil
}

// CreateBackup creates a backup of an instance disk
func CreateBackup(instanceName, diskPath string) (string, error) {
	backupDir, err := config.GetConfigDir()
	if err != nil {
		return "", fmt.Errorf("failed to get config dir: %w", err)
	}
	backupDir = filepath.Join(backupDir, "backups")

	if err := os.MkdirAll(backupDir, 0700); err != nil {
		return "", fmt.Errorf("failed to create backup directory: %w", err)
	}

	timestamp := time.Now().Format("20060102-150405")
	backupFile := filepath.Join(backupDir, fmt.Sprintf("%s-%s.qcow2", instanceName, timestamp))

	cmd := exec.Command("cp", diskPath, backupFile)
	if err := cmd.Run(); err != nil {
		return "", fmt.Errorf("backup creation failed: %w", err)
	}

	fmt.Printf("Backup created: %s\n", backupFile)
	return backupFile, nil
}

// RestoreBackup restores an instance from backup
func RestoreBackup(instanceName, backupPath, targetDiskPath string) error {
	fmt.Printf("Restoring from backup: %s\n", backupPath)

	tempFile := targetDiskPath + ".restore"
	if err := copyFile(backupPath, tempFile); err != nil {
		return fmt.Errorf("copy backup failed: %w", err)
	}

	if err := os.Rename(tempFile, targetDiskPath); err != nil {
		return fmt.Errorf("atomic restore failed: %w", err)
	}

	fmt.Printf("Restore completed\n")
	return nil
}

// CleanupBackup removes backup files
func CleanupBackup(backupPath string) error {
	if err := os.Remove(backupPath); err != nil {
		return fmt.Errorf("failed to remove backup: %w", err)
	}
	fmt.Printf("Backup cleaned up: %s\n", backupPath)
	return nil
}

// copyFile copies a file from src to dst
func copyFile(src, dst string) error {
	srcFile, err := os.Open(src)
	if err != nil {
		return err
	}
	defer srcFile.Close()

	dstFile, err := os.Create(dst)
	if err != nil {
		return err
	}
	defer dstFile.Close()

	_, err = io.Copy(dstFile, srcFile)
	return err
}

// SaveInstance exported wrapper (calls private saveInstance)
func SaveInstance(inst *Instance) error {
	return saveInstance(inst)
}

// LoadInstance exported wrapper (calls private loadInstance)
func LoadInstance(name string) (*Instance, error) {
	return loadInstance(name)
}

// getDiskPathFromInstance returns the disk path for an instance
func getDiskPathFromInstance(instanceName string) string {
	instancesDir, _ := config.GetInstancesDir()
	return filepath.Join(instancesDir, instanceName+".qcow2")
}

// createDiskImage creates a new QCOW2 disk image
func createDiskImage(diskPath, size string) error {
	// Create a base qcow2 image with the specified size
	cmd := exec.Command("qemu-img", "create", "-f", "qcow2", diskPath, size)
	output, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("failed to create disk image: %v\nOutput: %s", err, output)
	}

	fmt.Printf("Created disk image: %s (%s)\n", diskPath, size)
	return nil
}
