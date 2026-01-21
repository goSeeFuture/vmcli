package main

import (
	"bytes"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/user/vmcli/pkg/vm"
)

func TestListCommand(t *testing.T) {
	// Set up temporary directory as home
	tempDir := t.TempDir()
	oldHome := os.Getenv("HOME")
	os.Setenv("HOME", tempDir)
	defer os.Setenv("HOME", oldHome)

	// Create a test instance manually (without creating disk image)
	inst := &vm.Instance{
		Name:    "test-vm",
		Image:   "ubuntu:latest",
		State:   vm.StateCreating,
		Created: time.Now(),
		CPUs:    2,
	}
	err := vm.SaveInstance(inst)
	assert.NoError(t, err)
	assert.NotNil(t, inst)

	// Capture stdout
	oldStdout := os.Stdout
	r, w, _ := os.Pipe()
	os.Stdout = w

	// Run the list command
	listCmd.Run(listCmd, []string{})

	// Restore stdout
	w.Close()
	os.Stdout = oldStdout

	// Read captured output
	buf := new(bytes.Buffer)
	buf.ReadFrom(r)
	output := buf.String()

	// Verify output contains expected table format
	assert.Contains(t, output, "NAME")
	assert.Contains(t, output, "STATE")
	assert.Contains(t, output, "IMAGE")
	assert.Contains(t, output, "IP ADDRESS")
	assert.Contains(t, output, "test-vm")
	assert.Contains(t, output, "creating")
	assert.Contains(t, output, "ubuntu:latest")

	// Verify tab-separated format (tabwriter aligns with spaces)
	lines := strings.Split(strings.TrimSpace(output), "\n")
	assert.GreaterOrEqual(t, len(lines), 2)
	header := lines[0]
	data := lines[1]
	assert.Contains(t, header, "NAME")
	assert.Contains(t, header, "STATE")
	assert.Contains(t, header, "IMAGE")
	assert.Contains(t, header, "IP ADDRESS")
	assert.Contains(t, data, "test-vm")
	assert.Contains(t, data, "creating")
	assert.Contains(t, data, "ubuntu:latest")
}
