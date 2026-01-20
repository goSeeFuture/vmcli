package main

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestStartCommand(t *testing.T) {
	// Test that start command exists
	cmd, _, err := rootCmd.Find([]string{"start"})
	assert.NoError(t, err)
	assert.NotNil(t, cmd)
	assert.Equal(t, "start", cmd.Name())
}
