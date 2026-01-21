// pkg/vm/progress_test.go
package vm

import (
	"os"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestEstimateResizeTime(t *testing.T) {
	tests := []struct {
		name     string
		oldSize  string
		newSize  string
		expected time.Duration
		hasError bool
	}{
		{
			name:     "small increase",
			oldSize:  "10G",
			newSize:  "20G",
			expected: 209 * time.Second, // (10*1024*1024*1024)/50MB/s = 204.8s + 5s = 209.8s
			hasError: false,
		},
		{
			name:     "large increase",
			oldSize:  "10G",
			newSize:  "100G",
			expected: 30 * 60 * time.Second, // Should be clamped to 30 minutes
			hasError: false,
		},
		{
			name:     "invalid old size",
			oldSize:  "invalid",
			newSize:  "20G",
			hasError: true,
		},
		{
			name:     "invalid new size",
			oldSize:  "10G",
			newSize:  "invalid",
			hasError: true,
		},
		{
			name:     "same size",
			oldSize:  "10G",
			newSize:  "10G",
			hasError: true,
		},
		{
			name:     "smaller size",
			oldSize:  "20G",
			newSize:  "10G",
			hasError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := EstimateResizeTime(tt.oldSize, tt.newSize)
			if tt.hasError {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
				assert.Equal(t, tt.expected, result)
			}
		})
	}
}

func TestEstimateBatchTime(t *testing.T) {
	// Create a temp dir for the test
	tempDir := t.TempDir()
	oldHome := os.Getenv("HOME")
	os.Setenv("HOME", tempDir)
	defer os.Setenv("HOME", oldHome)

	// Create mock instances that don't exist - EstimateBatchTime will skip them
	// and return 0 with no error
	instances := map[string]string{
		"nonexistent-vm1": "20G",
		"nonexistent-vm2": "30G",
	}

	req := &BatchResizeRequest{
		Instances: instances,
		Options: BatchResizeOptions{
			MaxConcurrency: 1,
		},
	}

	// When all instances don't exist, EstimateBatchTime returns 0 with no error
	// (it skips invalid instances and returns the total)
	result, err := EstimateBatchTime(req)
	assert.NoError(t, err)
	assert.Equal(t, time.Duration(0), result)
}

func TestCreateProgressBar(t *testing.T) {
	operationID := "test-op"
	estimatedTime := 10 * time.Second

	var receivedProgress *ResizeProgress
	callback := func(progress *ResizeProgress) {
		receivedProgress = progress
	}

	progress := CreateProgressBar(operationID, estimatedTime, callback)

	assert.Equal(t, operationID, progress.OperationID)
	assert.Equal(t, "initializing", progress.Phase)
	assert.Equal(t, 0, progress.Progress)
	assert.Equal(t, "Preparing resize operation...", progress.Message)
	assert.True(t, progress.StartTime.After(time.Now().Add(-1*time.Second)))
	assert.True(t, progress.EstimatedEnd.After(progress.StartTime))

	assert.NotNil(t, receivedProgress)
	assert.Equal(t, progress, receivedProgress)
}

func TestUpdateProgress(t *testing.T) {
	progress := &ResizeProgress{
		OperationID: "test-op",
		Phase:       "initializing",
		Progress:    0,
		Message:     "Starting...",
		StartTime:   time.Now(),
	}

	var receivedProgress *ResizeProgress
	callback := func(p *ResizeProgress) {
		receivedProgress = p
	}

	progress.UpdateProgress("resizing", 50, "Halfway done", callback)

	assert.Equal(t, "resizing", progress.Phase)
	assert.Equal(t, 50, progress.Progress)
	assert.Equal(t, "Halfway done", progress.Message)

	assert.NotNil(t, receivedProgress)
	assert.Equal(t, progress, receivedProgress)
}

func TestFormatDuration(t *testing.T) {
	tests := []struct {
		duration time.Duration
		expected string
	}{
		{5 * time.Second, "5s"},
		{90 * time.Second, "1m30s"},
		{3661 * time.Second, "1h1m"},
		{30 * time.Minute, "30m0s"},
		{2 * time.Hour, "2h0m"},
	}

	for _, tt := range tests {
		result := formatDuration(tt.duration)
		assert.Equal(t, tt.expected, result)
	}
}
