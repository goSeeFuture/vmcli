// pkg/vm/disk_test.go
package vm

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/user/vmcli/internal/config"
)

func TestGetDiskInfoInstanceNotFound(t *testing.T) {
	tempDir := t.TempDir()
	oldHome := os.Getenv("HOME")
	os.Setenv("HOME", tempDir)
	defer os.Setenv("HOME", oldHome)

	_, err := GetDiskInfo("nonexistent-instance")
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "instance nonexistent-instance not found")
}

func TestGetDiskInfoSuccess(t *testing.T) {
	tempDir := t.TempDir()
	oldHome := os.Getenv("HOME")
	os.Setenv("HOME", tempDir)
	defer os.Setenv("HOME", oldHome)

	opts := LaunchOptions{
		Name:  "test-disk-info",
		Image: "ubuntu:latest",
		CPUs:  2,
		Disk:  "10G",
	}

	_, err := CreateInstance(opts)
	assert.NoError(t, err)

	instancesDir, err := config.GetInstancesDir()
	assert.NoError(t, err)

	diskPath := filepath.Join(instancesDir, "test-disk-info.qcow2")
	diskContent := make([]byte, 1024*1024*100) // 100 MB
	err = os.WriteFile(diskPath, diskContent, 0644)
	assert.NoError(t, err)

	diskInfo, err := GetDiskInfo("test-disk-info")
	assert.NoError(t, err)
	assert.NotNil(t, diskInfo)
	assert.Contains(t, diskInfo.CurrentSize, "MB")
	assert.Contains(t, diskInfo.Path, "test-disk-info.qcow2")
	assert.Equal(t, "qcow2", diskInfo.Format)
}

func TestGetDiskInfoDiskNotFound(t *testing.T) {
	tempDir := t.TempDir()
	oldHome := os.Getenv("HOME")
	os.Setenv("HOME", tempDir)
	defer os.Setenv("HOME", oldHome)

	opts := LaunchOptions{
		Name:  "test-no-disk",
		Image: "ubuntu:latest",
		CPUs:  2,
		Disk:  "10G",
	}

	_, err := CreateInstance(opts)
	assert.NoError(t, err)

	_, err = GetDiskInfo("test-no-disk")
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "no such file or directory")
}

func TestFormatBytes(t *testing.T) {
	tests := []struct {
		name     string
		bytes    int64
		expected string
	}{
		{"bytes", 500, "500.0B"},
		{"kilobytes", 2048, "2.0KB"},
		{"megabytes", 1048576, "1.0MB"},
		{"gigabytes", 1073741824, "1.0GB"},
		{"terabytes", 1099511627776, "1.0TB"},
		{"petabytes", 1125899906842624, "1.0PB"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := formatBytes(tt.bytes)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestGetDiskPathFromInstance(t *testing.T) {
	tempDir := t.TempDir()
	oldHome := os.Getenv("HOME")
	os.Setenv("HOME", tempDir)
	defer os.Setenv("HOME", oldHome)

	opts := LaunchOptions{
		Name:  "test-disk-path",
		Image: "ubuntu:latest",
		CPUs:  2,
		Disk:  "10G",
	}

	inst, err := CreateInstance(opts)
	assert.NoError(t, err)

	diskPath, err := getDiskPath(inst)
	assert.NoError(t, err)
	assert.Contains(t, diskPath, "test-disk-path.qcow2")
}
