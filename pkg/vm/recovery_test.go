// pkg/vm/recovery_test.go
package vm

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/user/vmcli/internal/config"
)

func TestDetectInterruptedOperations(t *testing.T) {
	tempDir := t.TempDir()
	oldHome := os.Getenv("HOME")
	os.Setenv("HOME", tempDir)
	defer os.Setenv("HOME", oldHome)

	// Create a mock interrupted operation
	op := &ResizeOperation{
		OperationID:   "test-op-123",
		InstanceName:  "test-instance",
		Status:        "in-progress",
		Phase:         "resize",
		OldSize:       "10G",
		NewSize:       "20G",
		DiskPath:      "/tmp/test-disk.qcow2",
		BackupPath:    "/tmp/test-backup.qcow2",
		StartTime:     time.Now().Add(-time.Hour),
		LastPhaseTime: time.Now().Add(-time.Hour),
		CanResume:     true,
	}

	err := SaveOperation(op)
	assert.NoError(t, err)

	// Detect interrupted operations
	interrupted, err := DetectInterruptedOperations()
	assert.NoError(t, err)
	assert.Len(t, interrupted, 1)
	assert.Equal(t, "test-op-123", interrupted[0].OperationID)
}

func TestAssessOperationState(t *testing.T) {
	tempDir := t.TempDir()
	oldHome := os.Getenv("HOME")
	os.Setenv("HOME", tempDir)
	defer os.Setenv("HOME", oldHome)

	// Create instances directory and mock disk file
	instancesDir, err := config.GetInstancesDir()
	assert.NoError(t, err)
	err = os.MkdirAll(instancesDir, 0755)
	assert.NoError(t, err)
	diskPath := filepath.Join(instancesDir, "test-assess.qcow2")
	err = os.WriteFile(diskPath, make([]byte, 1024*1024*100), 0644) // 100MB
	assert.NoError(t, err)

	// Create backup directory and file
	backupDir, err := config.GetConfigDir()
	assert.NoError(t, err)
	backupDir = filepath.Join(backupDir, "backups")
	err = os.MkdirAll(backupDir, 0755)
	assert.NoError(t, err)
	backupPath := filepath.Join(backupDir, "test-assess-backup.qcow2")
	err = os.WriteFile(backupPath, make([]byte, 1024*1024*50), 0644) // 50MB backup
	assert.NoError(t, err)

	// Test operation that can resume
	op := &ResizeOperation{
		OperationID:   "test-assess-1",
		InstanceName:  "test-assess",
		Status:        "interrupted",
		OldSize:       "10G",
		NewSize:       "20G",
		DiskPath:      diskPath,
		BackupPath:    backupPath,
		StartTime:     time.Now(),
		LastPhaseTime: time.Now(),
		CanResume:     true,
	}

	state, err := AssessOperationState(op)
	assert.NoError(t, err)
	assert.Equal(t, StateCanResume, state)
}

func TestGetRecoveryRecommendation(t *testing.T) {
	tempDir := t.TempDir()
	oldHome := os.Getenv("HOME")
	os.Setenv("HOME", tempDir)
	defer os.Setenv("HOME", oldHome)

	// Create instances directory and mock disk file
	instancesDir, err := config.GetInstancesDir()
	assert.NoError(t, err)
	err = os.MkdirAll(instancesDir, 0755)
	assert.NoError(t, err)
	diskPath := filepath.Join(instancesDir, "test-rec.qcow2")
	err = os.WriteFile(diskPath, make([]byte, 1024*1024*100), 0644) // 100MB
	assert.NoError(t, err)

	// Create backup directory and file
	backupDir, err := config.GetConfigDir()
	assert.NoError(t, err)
	backupDir = filepath.Join(backupDir, "backups")
	err = os.MkdirAll(backupDir, 0755)
	assert.NoError(t, err)
	backupPath := filepath.Join(backupDir, "test-rec-backup.qcow2")
	err = os.WriteFile(backupPath, make([]byte, 1024*1024*50), 0644) // 50MB backup
	assert.NoError(t, err)

	op := &ResizeOperation{
		OperationID:   "test-rec-1",
		InstanceName:  "test-rec",
		Status:        "interrupted",
		OldSize:       "10G",
		NewSize:       "20G",
		DiskPath:      diskPath,
		BackupPath:    backupPath,
		StartTime:     time.Now(),
		LastPhaseTime: time.Now(),
		CanResume:     true,
	}

	rec, err := GetRecoveryRecommendation(op)
	assert.NoError(t, err)
	assert.NotNil(t, rec)
	assert.Equal(t, ActionResume, rec.Action)
	assert.Equal(t, "low", rec.RiskLevel)
}

func TestRecoveryActionString(t *testing.T) {
	assert.Equal(t, "resume", ActionResume.String())
	assert.Equal(t, "rollback", ActionRollback.String())
	assert.Equal(t, "inspect", ActionInspect.String())
	assert.Equal(t, "cancel", ActionCancel.String())
}

func TestSaveAndGetOperation(t *testing.T) {
	tempDir := t.TempDir()
	oldHome := os.Getenv("HOME")
	os.Setenv("HOME", tempDir)
	defer os.Setenv("HOME", oldHome)

	op := &ResizeOperation{
		OperationID:   "test-save-get",
		InstanceName:  "test-instance",
		Status:        "completed",
		Phase:         "cleanup",
		OldSize:       "10G",
		NewSize:       "20G",
		StartTime:     time.Now(),
		LastPhaseTime: time.Now(),
		CanResume:     false,
	}

	// Save operation
	err := SaveOperation(op)
	assert.NoError(t, err)

	// Get operation
	retrieved, err := GetOperation("test-save-get")
	assert.NoError(t, err)
	assert.NotNil(t, retrieved)
	assert.Equal(t, op.OperationID, retrieved.OperationID)
	assert.Equal(t, op.InstanceName, retrieved.InstanceName)
	assert.Equal(t, op.Status, retrieved.Status)
}

func TestDeleteOperation(t *testing.T) {
	tempDir := t.TempDir()
	oldHome := os.Getenv("HOME")
	os.Setenv("HOME", tempDir)
	defer os.Setenv("HOME", oldHome)

	op := &ResizeOperation{
		OperationID:   "test-delete",
		InstanceName:  "test-instance",
		Status:        "completed",
		StartTime:     time.Now(),
		LastPhaseTime: time.Now(),
	}

	// Save operation
	err := SaveOperation(op)
	assert.NoError(t, err)

	// Verify it exists
	retrieved, err := GetOperation("test-delete")
	assert.NoError(t, err)
	assert.NotNil(t, retrieved)

	// Delete operation
	err = DeleteOperation("test-delete")
	assert.NoError(t, err)

	// Verify it's gone
	_, err = GetOperation("test-delete")
	assert.Error(t, err)
}

func TestIsOperationInterrupted(t *testing.T) {
	now := time.Now()

	// Test in-progress operation
	op1 := &ResizeOperation{
		Status:    "in-progress",
		StartTime: now,
	}
	assert.True(t, isOperationInterrupted(op1))

	// Test completed operation
	op2 := &ResizeOperation{
		Status:  "completed",
		EndTime: &now,
	}
	assert.False(t, isOperationInterrupted(op2))

	// Test old operation without end time
	oldTime := now.Add(-2 * time.Hour)
	op3 := &ResizeOperation{
		Status:    "unknown",
		StartTime: oldTime,
	}
	assert.True(t, isOperationInterrupted(op3))

	// Test recent operation without end time
	recentTime := now.Add(-30 * time.Minute)
	op4 := &ResizeOperation{
		Status:    "unknown",
		StartTime: recentTime,
	}
	assert.False(t, isOperationInterrupted(op4))
}
