package main

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestStopCommand(t *testing.T) {
	// Test that stop command exists
	cmd, _, err := rootCmd.Find([]string{"stop"})
	assert.NoError(t, err)
	assert.NotNil(t, cmd)
	assert.Equal(t, "stop", cmd.Name())
}
