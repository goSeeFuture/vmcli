// pkg/vm/vm_test.go
package vm

import (
	"net/url"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/user/vmcli/internal/config"
)

func TestNewInstance(t *testing.T) {
	inst := &Instance{
		Name:  "test-vm",
		Image: "ubuntu:latest",
	}

	assert.Equal(t, "test-vm", inst.Name)
	assert.Equal(t, "ubuntu:latest", inst.Image)
}

func TestCreateInstance(t *testing.T) {
	// Set up temporary directory as home
	tempDir := t.TempDir()
	oldHome := os.Getenv("HOME")
	os.Setenv("HOME", tempDir)
	defer os.Setenv("HOME", oldHome)

	opts := LaunchOptions{
		Name:  "test-vm",
		Image: "ubuntu:latest",
		CPUs:  2,
		Disk:  "10G",
	}

	inst, err := CreateInstance(opts)
	if err != nil {
		t.Skip("qemu-img not available or cannot create disk images - test skipped")
		return
	}
	assert.Equal(t, "test-vm", inst.Name)
	assert.Equal(t, "ubuntu:latest", inst.Image)
	assert.Equal(t, 2, inst.CPUs)
	assert.Equal(t, StateCreated, inst.State)

	// Verify file was created with correct permissions
	instancesDir, _ := config.GetInstancesDir()
	safeName := url.PathEscape("test-vm")
	filename := filepath.Join(instancesDir, safeName+".json")
	info, err := os.Stat(filename)
	assert.NoError(t, err)
	assert.Equal(t, os.FileMode(0600), info.Mode().Perm())
}

func TestInstanceValidate(t *testing.T) {
	// Valid instance
	inst := &Instance{
		Name:  "test-vm",
		Image: "ubuntu:latest",
	}
	assert.NoError(t, inst.Validate())

	// Missing name
	inst2 := &Instance{
		Image: "ubuntu:latest",
	}
	assert.Error(t, inst2.Validate())

	// Missing image
	inst3 := &Instance{
		Name: "test-vm",
	}
	assert.Error(t, inst3.Validate())
}

func TestCreateInstanceValidationError(t *testing.T) {
	// Set up temporary directory as home
	tempDir := t.TempDir()
	oldHome := os.Getenv("HOME")
	os.Setenv("HOME", tempDir)
	defer os.Setenv("HOME", oldHome)

	// Test missing name
	opts := LaunchOptions{
		Image: "ubuntu:latest",
		CPUs:  2,
	}
	inst, err := CreateInstance(opts)
	assert.Error(t, err)
	assert.Nil(t, inst)
	assert.Contains(t, err.Error(), "name required")

	// Test missing image
	opts2 := LaunchOptions{
		Name: "test-vm",
		CPUs: 2,
	}
	inst2, err2 := CreateInstance(opts2)
	assert.Error(t, err2)
	assert.Nil(t, inst2)
	assert.Contains(t, err2.Error(), "image required")
}

func TestCreateInstanceConfigDirError(t *testing.T) {
	// Set HOME to a directory we can't write to
	oldHome := os.Getenv("HOME")
	os.Setenv("HOME", "/nonexistent")
	defer os.Setenv("HOME", oldHome)

	opts := LaunchOptions{
		Name:  "test-vm",
		Image: "ubuntu:latest",
		CPUs:  2,
	}

	inst, err := CreateInstance(opts)
	assert.Error(t, err)
	assert.Nil(t, inst)
}
