// pkg/vm/history_test.go
package vm

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/user/vmcli/internal/config"
)

func TestRecordResizeHistory(t *testing.T) {
	// Setup temporary config directory
	tempDir := t.TempDir()
	originalHome := os.Getenv("HOME")
	os.Setenv("HOME", tempDir)
	defer os.Setenv("HOME", originalHome)

	// Create a test history entry
	entry := ResizeHistoryEntry{
		OperationID:   "test-op-1",
		InstanceName:  "test-vm",
		OldSize:       "10G",
		NewSize:       "20G",
		StartTime:     time.Now().Add(-time.Minute),
		EndTime:       time.Now(),
		Duration:      time.Minute,
		Status:        "success",
		UserInitiated: true,
		BackupUsed:    true,
	}

	// Record the history
	err := RecordResizeHistory(entry)
	require.NoError(t, err)

	// Verify it was saved
	history, err := loadHistory()
	require.NoError(t, err)
	require.Len(t, history.Entries, 1)
	assert.Equal(t, entry.OperationID, history.Entries[0].OperationID)
	assert.Equal(t, entry.InstanceName, history.Entries[0].InstanceName)
	assert.Equal(t, entry.OldSize, history.Entries[0].OldSize)
	assert.Equal(t, entry.NewSize, history.Entries[0].NewSize)
	assert.Equal(t, entry.Status, history.Entries[0].Status)
	assert.Equal(t, entry.UserInitiated, history.Entries[0].UserInitiated)
	assert.Equal(t, entry.BackupUsed, history.Entries[0].BackupUsed)
}

func TestGetInstanceHistory(t *testing.T) {
	// Setup temporary config directory
	tempDir := t.TempDir()
	originalHome := os.Getenv("HOME")
	os.Setenv("HOME", tempDir)
	defer os.Setenv("HOME", originalHome)

	// Create test entries
	now := time.Now()
	entries := []ResizeHistoryEntry{
		{
			OperationID:  "op-1",
			InstanceName: "vm1",
			OldSize:      "5G",
			NewSize:      "10G",
			StartTime:    now.Add(-time.Hour),
			EndTime:      now.Add(-time.Hour).Add(time.Minute),
			Duration:     time.Minute,
			Status:       "success",
		},
		{
			OperationID:  "op-2",
			InstanceName: "vm1",
			OldSize:      "10G",
			NewSize:      "15G",
			StartTime:    now.Add(-time.Minute),
			EndTime:      now,
			Duration:     time.Minute,
			Status:       "success",
		},
		{
			OperationID:  "op-3",
			InstanceName: "vm2",
			OldSize:      "8G",
			NewSize:      "12G",
			StartTime:    now.Add(-time.Hour * 2),
			EndTime:      now.Add(-time.Hour * 2).Add(time.Minute),
			Duration:     time.Minute,
			Status:       "success",
		},
	}

	// Save entries
	for _, entry := range entries {
		err := RecordResizeHistory(entry)
		require.NoError(t, err)
	}

	// Test getting history for vm1
	vm1History, err := GetInstanceHistory("vm1", 0)
	require.NoError(t, err)
	assert.Len(t, vm1History, 2)
	// Should be sorted by start time, most recent first
	assert.Equal(t, "op-2", vm1History[0].OperationID)
	assert.Equal(t, "op-1", vm1History[1].OperationID)

	// Test getting history for vm2
	vm2History, err := GetInstanceHistory("vm2", 0)
	require.NoError(t, err)
	assert.Len(t, vm2History, 1)
	assert.Equal(t, "op-3", vm2History[0].OperationID)

	// Test getting history for non-existent vm
	nonExistentHistory, err := GetInstanceHistory("non-existent", 0)
	require.NoError(t, err)
	assert.Len(t, nonExistentHistory, 0)

	// Test limit
	vm1LimitedHistory, err := GetInstanceHistory("vm1", 1)
	require.NoError(t, err)
	assert.Len(t, vm1LimitedHistory, 1)
	assert.Equal(t, "op-2", vm1LimitedHistory[0].OperationID)
}

func TestGetAllHistory(t *testing.T) {
	// Setup temporary config directory
	tempDir := t.TempDir()
	originalHome := os.Getenv("HOME")
	os.Setenv("HOME", tempDir)
	defer os.Setenv("HOME", originalHome)

	// Create test entries
	now := time.Now()
	entries := []ResizeHistoryEntry{
		{
			OperationID:  "op-1",
			InstanceName: "vm1",
			StartTime:    now.Add(-time.Hour * 2),
			Status:       "success",
		},
		{
			OperationID:  "op-2",
			InstanceName: "vm2",
			StartTime:    now.Add(-time.Hour),
			Status:       "success",
		},
		{
			OperationID:  "op-3",
			InstanceName: "vm1",
			StartTime:    now,
			Status:       "success",
		},
	}

	// Save entries
	for _, entry := range entries {
		err := RecordResizeHistory(entry)
		require.NoError(t, err)
	}

	// Test getting all history
	allHistory, err := GetAllHistory(0)
	require.NoError(t, err)
	assert.Len(t, allHistory, 3)
	// Should be sorted by start time, most recent first
	assert.Equal(t, "op-3", allHistory[0].OperationID)
	assert.Equal(t, "op-2", allHistory[1].OperationID)
	assert.Equal(t, "op-1", allHistory[2].OperationID)

	// Test limit
	limitedHistory, err := GetAllHistory(2)
	require.NoError(t, err)
	assert.Len(t, limitedHistory, 2)
	assert.Equal(t, "op-3", limitedHistory[0].OperationID)
	assert.Equal(t, "op-2", limitedHistory[1].OperationID)
}

func TestHistoryMaxEntries(t *testing.T) {
	// Setup temporary config directory
	tempDir := t.TempDir()
	originalHome := os.Getenv("HOME")
	os.Setenv("HOME", tempDir)
	defer os.Setenv("HOME", originalHome)

	// Create more than max entries (100)
	now := time.Now()
	for i := 0; i < 105; i++ {
		entry := ResizeHistoryEntry{
			OperationID:  fmt.Sprintf("op-%d", i),
			InstanceName: "test-vm",
			StartTime:    now.Add(time.Duration(i) * time.Minute),
			Status:       "success",
		}
		err := RecordResizeHistory(entry)
		require.NoError(t, err)
	}

	// Verify only max entries are kept
	history, err := loadHistory()
	require.NoError(t, err)
	assert.Len(t, history.Entries, 100)

	// Verify oldest entries were removed (should have op-5 to op-104)
	assert.Equal(t, "op-5", history.Entries[0].OperationID)
	assert.Equal(t, "op-104", history.Entries[99].OperationID)
}

func TestHistoryPersistence(t *testing.T) {
	// Setup temporary config directory
	tempDir := t.TempDir()
	originalHome := os.Getenv("HOME")
	os.Setenv("HOME", tempDir)
	defer os.Setenv("HOME", originalHome)

	// Create and save history
	entry := ResizeHistoryEntry{
		OperationID:  "test-op",
		InstanceName: "test-vm",
		StartTime:    time.Now(),
		Status:       "success",
	}
	err := RecordResizeHistory(entry)
	require.NoError(t, err)

	// Load history in new instance
	history, err := loadHistory()
	require.NoError(t, err)
	require.Len(t, history.Entries, 1)
	assert.Equal(t, "test-op", history.Entries[0].OperationID)

	// Verify file exists
	configDir := filepath.Join(tempDir, ".local", "share", "vmcli")
	historyFile := filepath.Join(configDir, "history", "resize_history.json")
	assert.FileExists(t, historyFile)
}

func TestLoadHistoryEmpty(t *testing.T) {
	// Setup temporary config directory
	tempDir := t.TempDir()
	originalHome := os.Getenv("HOME")
	os.Setenv("HOME", tempDir)
	defer os.Setenv("HOME", originalHome)

	// Load history when no file exists
	history, err := loadHistory()
	require.NoError(t, err)
	assert.NotNil(t, history)
	assert.Len(t, history.Entries, 0)
	assert.Equal(t, 100, history.MaxEntries)
}

func TestHistoryIntegrationWithResize(t *testing.T) {
	// Setup temporary config directory
	tempDir := t.TempDir()
	originalHome := os.Getenv("HOME")
	os.Setenv("HOME", tempDir)
	defer os.Setenv("HOME", originalHome)

	// Create a test instance manually (avoiding CreateInstance's disk creation)
	inst := &Instance{
		Name:    "test-history-integration",
		Image:   "ubuntu:latest",
		Created: time.Now(),
		CPUs:    2,
		Disk:    "10G",
		State:   StateStopped,
	}

	// Ensure directories exist
	instancesDir, err := config.GetInstancesDir()
	require.NoError(t, err)
	require.NoError(t, os.MkdirAll(instancesDir, 0755))

	// Save instance metadata
	err = saveInstance(inst)
	require.NoError(t, err)

	// Create a dummy disk file
	diskPath := filepath.Join(instancesDir, "test-history-integration.qcow2")
	diskContent := make([]byte, 1024*1024*10) // 10 MB
	err = os.WriteFile(diskPath, diskContent, 0644)
	require.NoError(t, err)

	// Attempt resize (will likely fail due to qemu-img not being available, but should record history)
	resizeOpts := ResizeDiskOptions{
		InstanceName: "test-history-integration",
		NewSize:      "20G",
		Force:        false,
	}

	err = ResizeDisk(resizeOpts)

	// The resize may fail due to qemu-img not being available, but history should still be recorded
	if err != nil && !strings.Contains(err.Error(), "qemu-img") {
		// If it's not a qemu-img related error, it might be unexpected
		t.Logf("Resize failed with error: %v", err)
	}

	// Check that history was recorded
	history, err := GetInstanceHistory("test-history-integration", 0)
	require.NoError(t, err)
	assert.Len(t, history, 1)

	entry := history[0]
	assert.Equal(t, "test-history-integration", entry.InstanceName)
	assert.Equal(t, "10G", entry.OldSize)
	assert.Equal(t, "20G", entry.NewSize)
	assert.True(t, entry.UserInitiated)
	assert.True(t, entry.StartTime.Before(entry.EndTime) || entry.StartTime.Equal(entry.EndTime))

	// Status should be either "success", "failed", or "rolled_back"
	assert.Contains(t, []string{"success", "failed", "rolled_back"}, entry.Status)
}
