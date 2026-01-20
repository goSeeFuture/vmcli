package vm

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"time"

	"github.com/user/vmcli/internal/config"
)

// Validate checks if the instance has required fields
func (i *Instance) Validate() error {
	if i.Name == "" {
		return errors.New("name required")
	}
	if i.Image == "" {
		return errors.New("image required")
	}
	return nil
}

// CreateInstance creates a new VM instance
func CreateInstance(opts LaunchOptions) (*Instance, error) {
	if err := config.EnsureConfigDir(); err != nil {
		return nil, err
	}

	inst := &Instance{
		Name:        opts.Name,
		Image:       opts.Image,
		Created:     time.Now(),
		CPUs:        opts.CPUs,
		Memory:      opts.Memory,
		Disk:        opts.Disk,
		NetworkType: opts.Network,
		CloudInit:   opts.CloudInit,
		State:       "creating",
	}

	// Save instance metadata
	if err := saveInstance(inst); err != nil {
		return nil, err
	}

	// TODO: Execute virsh create command
	// For now, just mark as created
	inst.State = "created"

	return inst, nil
}

// saveInstance saves instance metadata to JSON file
func saveInstance(inst *Instance) error {
	data, err := json.MarshalIndent(inst, "", "  ")
	if err != nil {
		return err
	}

	instancesDir, err := config.GetInstancesDir()
	if err != nil {
		return err
	}

	if err := os.MkdirAll(instancesDir, 0755); err != nil {
		return err
	}

	filename := filepath.Join(instancesDir, inst.Name+".json")
	return os.WriteFile(filename, data, 0644)
}
