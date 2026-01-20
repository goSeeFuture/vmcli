// pkg/vm/disk.go
package vm

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"time"

	"github.com/user/vmcli/internal/config"
)

// DiskInfo contains information about a VM's disk
type DiskInfo struct {
	CurrentSize string `json:"current_size"`
	Path        string `json:"path"`
	Format      string `json:"format"`
}

// ResizeDiskOptions contains options for disk resize operations
type ResizeDiskOptions struct {
	InstanceName string
	NewSize      string
	Force        bool // Skip safety checks
}

// ResizeDisk resizes a VM's disk with safety mechanisms
func ResizeDisk(opts ResizeDiskOptions) error {
	// Load instance
	inst, err := loadInstance(opts.InstanceName)
	if err != nil {
		return fmt.Errorf("failed to load instance: %w", err)
	}

	// Validate instance state
	if inst.State != StateStopped {
		return fmt.Errorf("instance must be stopped for disk resize, current state: %s", inst.State)
	}

	// Check if another resize is in progress
	if inst.ResizeState == ResizeStateInProgress {
		return fmt.Errorf("resize operation already in progress")
	}

	// Validate new size (basic validation)
	if opts.NewSize == "" {
		return fmt.Errorf("new disk size cannot be empty")
	}

	// Store original size and start resize operation
	inst.OriginalDiskSize = inst.Disk
	inst.TargetDiskSize = opts.NewSize
	inst.ResizeState = ResizeStateInProgress
	inst.ResizeStarted = time.Now()
	inst.ResizeError = ""

	// Create backup before resize
	diskPath, err := getDiskPath(inst)
	if err != nil {
		inst.ResizeState = ResizeStateFailed
		inst.ResizeError = fmt.Sprintf("failed to get disk path: %v", err)
		saveInstance(inst)
		return fmt.Errorf("failed to get disk path: %w", err)
	}

	backupPath, err := CreateBackup(inst.Name, diskPath)
	if err != nil {
		inst.ResizeState = ResizeStateFailed
		inst.ResizeError = fmt.Sprintf("failed to create backup: %v", err)
		saveInstance(inst)
		return fmt.Errorf("failed to create backup: %w", err)
	}
	inst.BackupPath = backupPath

	// Save instance with backup info
	if err := saveInstance(inst); err != nil {
		return fmt.Errorf("failed to save instance after backup: %w", err)
	}

	// Perform the actual resize (placeholder - would call virsh/qemu-img)
	err = performDiskResize(inst, diskPath, opts.NewSize)
	if err != nil {
		// Resize failed, attempt recovery
		inst.ResizeState = ResizeStateFailed
		inst.ResizeError = fmt.Sprintf("resize failed: %v", err)
		saveInstance(inst)

		// Try to restore from backup
		if restoreErr := RestoreBackup(inst.Name, backupPath, diskPath); restoreErr != nil {
			return fmt.Errorf("resize failed and backup restore also failed: resize error: %v, restore error: %v", err, restoreErr)
		}

		return fmt.Errorf("resize failed, instance restored from backup: %w", err)
	}

	// Resize successful
	inst.Disk = opts.NewSize
	inst.ResizeState = ResizeStateCompleted
	inst.ResizeCompleted = time.Now()
	inst.ResizeError = ""

	// Cleanup backup after successful resize
	if !opts.Force { // Keep backup if force flag is used
		CleanupBackup(backupPath)
		inst.BackupPath = ""
	}

	return saveInstance(inst)
}

// getDiskPath returns the path to the VM's disk file
func getDiskPath(inst *Instance) (string, error) {
	instancesDir, err := config.GetInstancesDir()
	if err != nil {
		return "", err
	}

	// For now, assume qcow2 format. In real implementation, this would parse VM XML
	return fmt.Sprintf("%s/%s.qcow2", instancesDir, inst.Name), nil
}

// performDiskResize performs the actual disk resize operation
func performDiskResize(inst *Instance, diskPath, newSize string) error {
	// Placeholder implementation - in real code this would:
	// 1. Validate disk format and current size
	// 2. Use qemu-img resize or virsh commands
	// 3. Handle different disk formats (qcow2, raw, etc.)
	// 4. Validate resize operation succeeded

	// For now, just simulate success/failure based on input
	if newSize == "invalid" {
		return fmt.Errorf("invalid disk size format")
	}

	// Simulate resize operation
	return nil
}

// GetResizeStatus returns the current resize status for an instance
func GetResizeStatus(instanceName string) (*ResizeStatus, error) {
	inst, err := loadInstance(instanceName)
	if err != nil {
		return nil, fmt.Errorf("failed to load instance: %w", err)
	}

	return &ResizeStatus{
		State:           inst.ResizeState,
		Started:         inst.ResizeStarted,
		Completed:       inst.ResizeCompleted,
		OriginalSize:    inst.OriginalDiskSize,
		TargetSize:      inst.TargetDiskSize,
		BackupPath:      inst.BackupPath,
		Error:           inst.ResizeError,
		ProgressPercent: calculateProgress(inst),
	}, nil
}

// ResizeStatus represents the status of a resize operation
type ResizeStatus struct {
	State           string    `json:"state"`
	Started         time.Time `json:"started,omitempty"`
	Completed       time.Time `json:"completed,omitempty"`
	OriginalSize    string    `json:"original_size,omitempty"`
	TargetSize      string    `json:"target_size,omitempty"`
	BackupPath      string    `json:"backup_path,omitempty"`
	Error           string    `json:"error,omitempty"`
	ProgressPercent int       `json:"progress_percent"`
}

// calculateProgress calculates the progress percentage of a resize operation
func calculateProgress(inst *Instance) int {
	switch inst.ResizeState {
	case ResizeStateNone:
		return 0
	case ResizeStateInProgress:
		return 50 // Assume halfway through for simplicity
	case ResizeStateCompleted:
		return 100
	case ResizeStateFailed:
		return -1
	default:
		return 0
	}
}

// RecoverResize attempts to recover from a failed resize operation
func RecoverResize(instanceName string) error {
	inst, err := loadInstance(instanceName)
	if err != nil {
		return fmt.Errorf("failed to load instance: %w", err)
	}

	if inst.ResizeState != ResizeStateFailed {
		return fmt.Errorf("no failed resize operation to recover from")
	}

	if inst.BackupPath == "" {
		return fmt.Errorf("no backup available for recovery")
	}

	// Get disk path
	diskPath, err := getDiskPath(inst)
	if err != nil {
		return fmt.Errorf("failed to get disk path: %w", err)
	}

	// Restore from backup
	if err := RestoreBackup(inst.Name, inst.BackupPath, diskPath); err != nil {
		return fmt.Errorf("failed to restore from backup: %w", err)
	}

	// Reset resize state
	inst.ResizeState = ResizeStateNone
	inst.ResizeError = ""
	inst.BackupPath = ""
	inst.OriginalDiskSize = ""
	inst.TargetDiskSize = ""
	inst.ResizeStarted = time.Time{}
	inst.ResizeCompleted = time.Time{}

	return saveInstance(inst)
}

// GetDiskInfo returns current disk information for an instance
func GetDiskInfo(instanceName string) (*DiskInfo, error) {
	inst, err := loadInstance(instanceName)
	if err != nil {
		return nil, fmt.Errorf("instance %s not found: %w", instanceName, err)
	}

	diskPath, err := getDiskPath(inst)
	if err != nil {
		return nil, err
	}

	fileInfo, err := os.Stat(diskPath)
	if err != nil {
		return nil, err
	}

	diskFormat := "qcow2"
	sizeInBytes := fileInfo.Size()
	return &DiskInfo{
		CurrentSize: formatBytes(sizeInBytes),
		Path:        diskPath,
		Format:      diskFormat,
	}, nil
}

// formatBytes converts bytes to human-readable format
func formatBytes(bytes int64) string {
	units := []string{"B", "KB", "MB", "GB", "TB"}
	size := float64(bytes)

	for _, unit := range units {
		if size < 1024 {
			return fmt.Sprintf("%.1f%s", size, unit)
		}
		size /= 1024
	}

	return fmt.Sprintf("%.1fPB", size)
}

// parseSize converts size string (e.g., "10G", "512M", "10.0MB") to bytes
func parseSize(size string) (int64, error) {
	if size == "" {
		return 0, fmt.Errorf("size cannot be empty")
	}

	var num float64
	var unit string
	n, err := fmt.Sscanf(size, "%f%s", &num, &unit)
	if err != nil || n < 1 {
		return 0, fmt.Errorf("invalid size format: %s", size)
	}

	multiplier := float64(1)
	switch unit {
	case "", "B", "b":
		multiplier = 1
	case "K", "KB", "Kb", "kb":
		multiplier = 1024
	case "M", "MB", "Mb", "mb":
		multiplier = 1024 * 1024
	case "G", "GB", "Gb", "gb":
		multiplier = 1024 * 1024 * 1024
	case "T", "TB", "Tb", "tb":
		multiplier = 1024 * 1024 * 1024 * 1024
	default:
		return 0, fmt.Errorf("invalid unit in size: %s", size)
	}

	return int64(num * multiplier), nil
}

// validateResize ensures new size is valid
func validateResize(currentSize, newSize string) error {
	currentBytes, err := parseSize(currentSize)
	if err != nil {
		return err
	}

	newBytes, err := parseSize(newSize)
	if err != nil {
		return fmt.Errorf("invalid size format: %s", newSize)
	}

	if newBytes <= currentBytes {
		return fmt.Errorf("disk size cannot be reduced (current: %s, requested: %s)", currentSize, newSize)
	}

	return nil
}

// createBackup creates a backup before resize operation
func createBackup(instanceName string) (string, error) {
	backupDir, err := config.GetConfigDir()
	if err != nil {
		return "", err
	}

	backupsDir := filepath.Join(backupDir, "backups")
	if err := os.MkdirAll(backupsDir, 0700); err != nil {
		return "", err
	}

	diskPath, err := getDiskPathFromName(instanceName)
	if err != nil {
		return "", err
	}

	timestamp := time.Now().Format("20060102-150405")
	backupFile := filepath.Join(backupsDir, fmt.Sprintf("%s-%s.qcow2", instanceName, timestamp))

	cmd := exec.Command("qemu-img", "create", "-f", "qcow2", "-b", diskPath, backupFile)
	if err := cmd.Run(); err != nil {
		return "", fmt.Errorf("backup creation failed: %w", err)
	}

	return backupFile, nil
}

// validateResizedDisk checks disk integrity after resize
func validateResizedDisk(diskPath, expectedSize string) error {
	info, err := os.Stat(diskPath)
	if err != nil {
		return fmt.Errorf("cannot stat disk: %w", err)
	}

	expectedBytes, err := parseSize(expectedSize)
	if err != nil {
		return err
	}

	if info.Size() < expectedBytes {
		return fmt.Errorf("disk size smaller than expected (got %d, expected %d)", info.Size(), expectedBytes)
	}

	cmd := exec.Command("qemu-img", "check", diskPath)
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("qcow2 validation failed: %w", err)
	}

	return nil
}

// resizeDiskSimple performs disk resize with safety checks
func resizeDiskSimple(instanceName, newSize string) error {
	inst, err := loadInstance(instanceName)
	if err != nil {
		return err
	}

	if inst.State != StateStopped {
		return fmt.Errorf("instance %s must be stopped before resize (current state: %s)", instanceName, inst.State)
	}

	currentDisk, err := GetDiskInfo(instanceName)
	if err != nil {
		return err
	}

	if err := validateResize(currentDisk.CurrentSize, newSize); err != nil {
		return err
	}

	_, err = createBackup(instanceName)
	if err != nil {
		return fmt.Errorf("failed to create backup: %w", err)
	}

	diskPath, err := getDiskPathFromName(instanceName)
	if err != nil {
		return err
	}

	cmd := exec.Command("qemu-img", "resize", diskPath, newSize)
	output, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("qemu-img resize failed: %v\nOutput: %s", err, output)
	}

	if err := validateResizedDisk(diskPath, newSize); err != nil {
		return fmt.Errorf("disk validation failed: %w", err)
	}

	inst.Disk = newSize
	if err := saveInstance(inst); err != nil {
		return fmt.Errorf("failed to update metadata: %w", err)
	}

	return nil
}

// getDiskPathFromName returns the disk path for an instance name
func getDiskPathFromName(instanceName string) (string, error) {
	instancesDir, err := config.GetInstancesDir()
	if err != nil {
		return "", err
	}

	return filepath.Join(instancesDir, fmt.Sprintf("%s.qcow2", instanceName)), nil
}
