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
