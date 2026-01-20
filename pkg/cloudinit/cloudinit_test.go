// pkg/cloudinit/cloudinit_test.go
package cloudinit

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestGenerateISO(t *testing.T) {
	userData := "#cloud-config\nusers:\n- name: ubuntu"

	isoPath, err := GenerateISO(userData, "")
	assert.NoError(t, err)
	assert.NotEmpty(t, isoPath)
}
