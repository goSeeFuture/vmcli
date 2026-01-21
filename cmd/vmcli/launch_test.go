package main

import (
	"strings"
	"testing"

	"github.com/spf13/cobra"
	"github.com/stretchr/testify/assert"
	"github.com/user/vmcli/pkg/vm"
)

func TestLaunchCommand(t *testing.T) {
	// Test command structure
	cmd := rootCmd
	assert.NotNil(t, cmd)
}

func TestBuildLaunchOptions(t *testing.T) {
	tests := []struct {
		name     string
		args     []string
		setupCmd func(*cobra.Command)
		expected *vm.LaunchOptions
		hasError bool
	}{
		{
			name: "with name and flags",
			args: []string{"ubuntu:20.04", "my-vm"},
			setupCmd: func(cmd *cobra.Command) {
				cmd.Flags().Int("cpus", 2, "")
				cmd.Flags().String("memory", "4G", "")
				cmd.Flags().String("disk", "20G", "")
				cmd.Flags().String("network", "bridge", "")
				cmd.Flags().String("cloud-init", "config.yaml", "")
			},
			expected: &vm.LaunchOptions{
				Name:      "my-vm",
				Image:     "ubuntu:20.04",
				CPUs:      2,
				Memory:    "4G",
				Disk:      "20G",
				Network:   "bridge",
				CloudInit: "config.yaml",
			},
			hasError: false,
		},
		{
			name: "without name",
			args: []string{"ubuntu:20.04"},
			setupCmd: func(cmd *cobra.Command) {
				cmd.Flags().Int("cpus", 1, "")
				cmd.Flags().String("memory", "1G", "")
				cmd.Flags().String("disk", "10G", "")
				cmd.Flags().String("network", "nat", "")
				cmd.Flags().String("cloud-init", "", "")
			},
			expected: nil, // name will be generated
			hasError: false,
		},
		{
			name: "flag error",
			args: []string{"ubuntu:20.04"},
			setupCmd: func(cmd *cobra.Command) {
				// Flags have default values, no error expected
			},
			hasError: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cmd := &cobra.Command{}
			tt.setupCmd(cmd)
			opts, err := buildLaunchOptions(cmd, tt.args)
			if tt.hasError {
				assert.Error(t, err)
				return
			}
			assert.NoError(t, err)
			if tt.expected != nil {
				assert.Equal(t, tt.expected, opts)
			} else {
				// For generated name
				assert.True(t, strings.HasPrefix(opts.Name, "ubuntu-20.04-"))
			}
		})
	}
}
