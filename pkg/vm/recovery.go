// pkg/vm/recovery.go
package vm

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/user/vmcli/internal/config"
)

// ResizeOperation tracks a disk resize operation with recovery info
type ResizeOperation struct {
	OperationID   string     `json:"operation_id"`
	InstanceName  string     `json:"instance_name"`
	Status        string     `json:"status"` // in-progress, completed, failed, interrupted
	Phase         string     `json:"phase"`  // backup, resize, validate, cleanup
	OldSize       string     `json:"old_size"`
	NewSize       string     `json:"new_size"`
	DiskPath      string     `json:"disk_path"`
	BackupPath    string     `json:"backup_path"`
	StartTime     time.Time  `json:"start_time"`
	EndTime       *time.Time `json:"end_time,omitempty"`
	LastPhaseTime time.Time  `json:"last_phase_time"`
	ErrorMessage  string     `json:"error_message,omitempty"`
	CanResume     bool       `json:"can_resume"`
}

// OperationState represents the assessment of an operation's current state
type OperationState int

const (
	StateUnknown OperationState = iota
	StateCanResume
	StateNeedsRollback
	StateCompleted
	StateFailed
)

// RecoveryAction represents possible recovery actions
type RecoveryAction int

const (
	ActionResume RecoveryAction = iota
	ActionRollback
	ActionInspect
	ActionCancel
)

// String returns string representation of RecoveryAction
func (a RecoveryAction) String() string {
	switch a {
	case ActionResume:
		return "resume"
	case ActionRollback:
		return "rollback"
	case ActionInspect:
		return "inspect"
	case ActionCancel:
		return "cancel"
	default:
		return "unknown"
	}
}

// RecoveryRecommendation provides recovery options for interrupted operations
type RecoveryRecommendation struct {
	Operation    *ResizeOperation
	Action       RecoveryAction
	Reason       string
	RiskLevel    string // "low", "medium", "high"
	Description  string
	Alternatives []RecoveryAction
}

// DetectInterruptedOperations scans for operations that may have been interrupted
func DetectInterruptedOperations() ([]*ResizeOperation, error) {
	operationsDir, err := getOperationsDir()
	if err != nil {
		return nil, fmt.Errorf("failed to get operations directory: %w", err)
	}

	// Create operations directory if it doesn't exist
	if err := os.MkdirAll(operationsDir, 0755); err != nil {
		return nil, fmt.Errorf("failed to create operations directory: %w", err)
	}

	files, err := filepath.Glob(filepath.Join(operationsDir, "*.json"))
	if err != nil {
		return nil, fmt.Errorf("failed to list operation files: %w", err)
	}

	var interrupted []*ResizeOperation
	for _, file := range files {
		op, err := loadOperationFromFile(file)
		if err != nil {
			continue // Skip corrupted files
		}

		if isOperationInterrupted(op) {
			interrupted = append(interrupted, op)
		}
	}

	// Also check instances for operations marked as in-progress
	instances, err := ListInstances()
	if err != nil {
		return nil, fmt.Errorf("failed to list instances: %w", err)
	}

	for _, inst := range instances {
		if inst.ResizeState == ResizeStateInProgress {
			// Create an operation record from instance metadata
			op := &ResizeOperation{
				OperationID:   fmt.Sprintf("instance-%s-%d", inst.Name, inst.ResizeStarted.Unix()),
				InstanceName:  inst.Name,
				Status:        "interrupted",
				Phase:         "unknown",
				OldSize:       inst.OriginalDiskSize,
				NewSize:       inst.TargetDiskSize,
				BackupPath:    inst.BackupPath,
				StartTime:     inst.ResizeStarted,
				LastPhaseTime: inst.ResizeStarted,
				ErrorMessage:  inst.ResizeError,
				CanResume:     true,
			}

			diskPath, _ := getDiskPath(inst)
			op.DiskPath = diskPath

			interrupted = append(interrupted, op)
		}
	}

	return interrupted, nil
}

// AssessOperationState analyzes the current state of an interrupted operation
func AssessOperationState(op *ResizeOperation) (OperationState, error) {
	// Check if backup exists
	if op.BackupPath != "" {
		if _, err := os.Stat(op.BackupPath); os.IsNotExist(err) {
			return StateNeedsRollback, fmt.Errorf("backup file missing")
		}
	}

	// Check current disk size vs expected
	diskInfo, err := os.Stat(op.DiskPath)
	if err != nil {
		return StateUnknown, fmt.Errorf("cannot stat disk: %w", err)
	}

	currentSize := diskInfo.Size()
	expectedSize, err := ParseSize(op.NewSize)
	if err != nil {
		return StateUnknown, fmt.Errorf("invalid target size: %w", err)
	}

	oldSize, err := ParseSize(op.OldSize)
	if err != nil {
		return StateUnknown, fmt.Errorf("invalid old size: %w", err)
	}

	// If disk size matches expected, operation likely completed
	if currentSize >= expectedSize {
		return StateCompleted, nil
	}

	// If disk size is back to old size and no backup exists, likely rolled back
	if currentSize <= oldSize && op.BackupPath == "" {
		return StateFailed, nil
	}

	// If we have a backup and disk size is not expected, can resume
	if op.BackupPath != "" && currentSize < expectedSize {
		return StateCanResume, nil
	}

	return StateUnknown, nil
}

// GetRecoveryRecommendation provides recovery recommendations for an operation
func GetRecoveryRecommendation(op *ResizeOperation) (*RecoveryRecommendation, error) {
	state, err := AssessOperationState(op)
	if err != nil {
		return &RecoveryRecommendation{
			Operation:    op,
			Action:       ActionInspect,
			Reason:       "Cannot assess operation state",
			RiskLevel:    "high",
			Description:  "Manual inspection required due to assessment error",
			Alternatives: []RecoveryAction{ActionInspect, ActionCancel},
		}, nil
	}

	switch state {
	case StateCanResume:
		return &RecoveryRecommendation{
			Operation:    op,
			Action:       ActionResume,
			Reason:       "Operation can be safely resumed from last phase",
			RiskLevel:    "low",
			Description:  "Resume the resize operation from where it left off",
			Alternatives: []RecoveryAction{ActionResume, ActionRollback, ActionCancel},
		}, nil
	case StateNeedsRollback:
		return &RecoveryRecommendation{
			Operation:    op,
			Action:       ActionRollback,
			Reason:       "Backup exists but operation state is inconsistent",
			RiskLevel:    "medium",
			Description:  "Rollback to original state and retry resize",
			Alternatives: []RecoveryAction{ActionRollback, ActionInspect, ActionCancel},
		}, nil
	case StateCompleted:
		return &RecoveryRecommendation{
			Operation:    op,
			Action:       ActionCancel,
			Reason:       "Operation appears to have completed successfully",
			RiskLevel:    "low",
			Description:  "No recovery needed, operation is complete",
			Alternatives: []RecoveryAction{ActionCancel},
		}, nil
	case StateFailed:
		return &RecoveryRecommendation{
			Operation:    op,
			Action:       ActionCancel,
			Reason:       "Operation failed and cannot be recovered",
			RiskLevel:    "low",
			Description:  "Operation failed, no automatic recovery possible",
			Alternatives: []RecoveryAction{ActionCancel},
		}, nil
	default:
		return &RecoveryRecommendation{
			Operation:    op,
			Action:       ActionInspect,
			Reason:       "Operation state unclear",
			RiskLevel:    "high",
			Description:  "Manual inspection required",
			Alternatives: []RecoveryAction{ActionInspect, ActionCancel},
		}, nil
	}
}

// ResumeOperation continues an interrupted resize from the last safe point
func ResumeOperation(operationID string) error {
	op, err := GetOperation(operationID)
	if err != nil {
		return fmt.Errorf("failed to get operation: %w", err)
	}

	state, err := AssessOperationState(op)
	if err != nil {
		return fmt.Errorf("failed to assess operation state: %w", err)
	}

	switch state {
	case StateCanResume:
		return resumeFromLastPhase(op)
	case StateNeedsRollback:
		return rollbackAndRetry(op)
	case StateCompleted:
		return fmt.Errorf("operation already completed")
	case StateFailed:
		return fmt.Errorf("operation failed, cannot resume")
	default:
		return fmt.Errorf("operation state unclear, manual intervention required")
	}
}

// GetOperation retrieves an operation by ID
func GetOperation(operationID string) (*ResizeOperation, error) {
	operationsDir, err := getOperationsDir()
	if err != nil {
		return nil, fmt.Errorf("failed to get operations directory: %w", err)
	}

	filename := filepath.Join(operationsDir, operationID+".json")
	return loadOperationFromFile(filename)
}

// SaveOperation saves an operation record
func SaveOperation(op *ResizeOperation) error {
	operationsDir, err := getOperationsDir()
	if err != nil {
		return fmt.Errorf("failed to get operations directory: %w", err)
	}

	if err := os.MkdirAll(operationsDir, 0755); err != nil {
		return fmt.Errorf("failed to create operations directory: %w", err)
	}

	data, err := json.MarshalIndent(op, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal operation: %w", err)
	}

	filename := filepath.Join(operationsDir, op.OperationID+".json")
	return os.WriteFile(filename, data, 0600)
}

// DeleteOperation removes an operation record
func DeleteOperation(operationID string) error {
	operationsDir, err := getOperationsDir()
	if err != nil {
		return fmt.Errorf("failed to get operations directory: %w", err)
	}

	filename := filepath.Join(operationsDir, operationID+".json")
	if err := os.Remove(filename); err != nil && !os.IsNotExist(err) {
		return fmt.Errorf("failed to delete operation file: %w", err)
	}

	return nil
}

// getOperationsDir returns the operations directory path
func getOperationsDir() (string, error) {
	configDir, err := config.GetConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(configDir, "operations"), nil
}

// loadOperationFromFile loads an operation from a JSON file
func loadOperationFromFile(filename string) (*ResizeOperation, error) {
	data, err := os.ReadFile(filename)
	if err != nil {
		return nil, err
	}

	var op ResizeOperation
	if err := json.Unmarshal(data, &op); err != nil {
		return nil, err
	}

	return &op, nil
}

// isOperationInterrupted checks if an operation appears to be interrupted
func isOperationInterrupted(op *ResizeOperation) bool {
	switch op.Status {
	case "in-progress", "interrupted":
		return true
	case "completed", "failed":
		return false
	default:
		// Check if operation started but never ended
		if op.EndTime == nil && time.Since(op.StartTime) > time.Hour {
			return true
		}
		return false
	}
}

// resumeFromLastPhase resumes operation from the last completed phase
func resumeFromLastPhase(op *ResizeOperation) error {
	inst, err := loadInstance(op.InstanceName)
	if err != nil {
		return fmt.Errorf("failed to load instance: %w", err)
	}

	// Update operation status
	op.Status = "in-progress"
	op.LastPhaseTime = time.Now()
	if err := SaveOperation(op); err != nil {
		return fmt.Errorf("failed to save operation: %w", err)
	}

	// Continue from appropriate phase
	switch op.Phase {
	case "backup":
		// Backup was created, proceed to resize
		if err := performDiskResize(inst, op.DiskPath, op.NewSize); err != nil {
			op.Status = "failed"
			op.ErrorMessage = err.Error()
			SaveOperation(op)
			return fmt.Errorf("resume failed during resize: %w", err)
		}
		fallthrough
	case "resize":
		// Validate the resize
		if err := validateResizeCompletion(op); err != nil {
			op.Status = "failed"
			op.ErrorMessage = err.Error()
			SaveOperation(op)
			return fmt.Errorf("resume failed during validation: %w", err)
		}
		fallthrough
	case "validate":
		// Update instance metadata
		inst.Disk = op.NewSize
		inst.ResizeState = ResizeStateCompleted
		now := time.Now()
		inst.ResizeCompleted = &now
		inst.ResizeError = ""

		if err := saveInstance(inst); err != nil {
			op.Status = "failed"
			op.ErrorMessage = fmt.Sprintf("Failed to save instance: %v", err)
			SaveOperation(op)
			return fmt.Errorf("failed to save instance metadata: %w", err)
		}

		// Cleanup backup
		if op.BackupPath != "" {
			CleanupBackup(op.BackupPath)
		}
		fallthrough
	case "cleanup":
		// Mark operation complete
		op.Status = "completed"
		now := time.Now()
		op.EndTime = &now
		if err := SaveOperation(op); err != nil {
			return fmt.Errorf("failed to mark operation complete: %w", err)
		}
	default:
		return fmt.Errorf("unknown phase: %s", op.Phase)
	}

	return nil
}

// rollbackAndRetry rolls back to original state and retries the operation
func rollbackAndRetry(op *ResizeOperation) error {
	inst, err := loadInstance(op.InstanceName)
	if err != nil {
		return fmt.Errorf("failed to load instance: %w", err)
	}

	// Restore from backup if available
	if op.BackupPath != "" {
		if err := RestoreBackup(inst.Name, op.BackupPath, op.DiskPath); err != nil {
			return fmt.Errorf("failed to restore from backup: %w", err)
		}
	}

	// Reset instance state
	inst.ResizeState = ResizeStateNone
	inst.ResizeError = ""
	inst.OriginalDiskSize = ""
	inst.TargetDiskSize = ""
	inst.ResizeStarted = time.Time{}
	inst.ResizeCompleted = nil
	inst.BackupPath = ""

	if err := saveInstance(inst); err != nil {
		return fmt.Errorf("failed to reset instance state: %w", err)
	}

	// Delete the failed operation record
	if err := DeleteOperation(op.OperationID); err != nil {
		return fmt.Errorf("failed to delete failed operation: %w", err)
	}

	// Retry the resize operation
	return ResizeDisk(ResizeDiskOptions{
		InstanceName: op.InstanceName,
		NewSize:      op.NewSize,
	})
}

// validateResizeCompletion checks if resize was completed successfully
func validateResizeCompletion(op *ResizeOperation) error {
	info, err := os.Stat(op.DiskPath)
	if err != nil {
		return fmt.Errorf("cannot stat resized disk: %w", err)
	}

	expectedBytes, err := ParseSize(op.NewSize)
	if err != nil {
		return fmt.Errorf("invalid expected size: %w", err)
	}

	if info.Size() < expectedBytes {
		return fmt.Errorf("disk size validation failed: got %d bytes, expected %d bytes", info.Size(), expectedBytes)
	}

	return nil
}
