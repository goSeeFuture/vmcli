// pkg/virsh/virsh_test.go
package virsh

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestExecuteCommand(t *testing.T) {
	result, err := ExecuteCommand("echo", "hello")
	assert.NoError(t, err)
	assert.Equal(t, "hello\n", result)
}

func TestListDomains(t *testing.T) {
	domains, err := ListDomains()
	assert.NoError(t, err)
	assert.IsType(t, []string{}, domains)
}
