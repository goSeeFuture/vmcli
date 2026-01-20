// pkg/vm/vm_test.go
package vm

import (
	"testing"

	"github.com/stretchr/testify/assert"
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
	opts := LaunchOptions{
		Name:  "test-vm",
		Image: "ubuntu:latest",
		CPUs:  2,
	}

	inst, err := CreateInstance(opts)
	assert.NoError(t, err)
	assert.Equal(t, "test-vm", inst.Name)
	assert.Equal(t, "ubuntu:latest", inst.Image)
	assert.Equal(t, 2, inst.CPUs)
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
