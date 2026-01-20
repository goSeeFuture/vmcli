package main

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestDeleteCommand(t *testing.T) {
	// Test that delete command exists
	cmd, _, err := rootCmd.Find([]string{"delete"})
	assert.NoError(t, err)
	assert.NotNil(t, cmd)
	assert.Equal(t, "delete", cmd.Name())
}
