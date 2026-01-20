// Package vm provides VM instance management functionality.
package vm

import (
	"encoding/json"
	"errors"
	"log"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/tailscale/hujson"
	"github.com/user/vmcli/internal/config"
	"github.com/user/vmcli/pkg/virsh"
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
		State:       StateCreating,
	}

	if err := inst.Validate(); err != nil {
		return nil, err
	}

	// Save instance metadata
	if err := saveInstance(inst); err != nil {
		return nil, err
	}

	// TODO: Execute virsh create command
	// For now, just mark as created
	inst.State = StateCreated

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

	safeName := url.PathEscape(inst.Name)
	filename := filepath.Join(instancesDir, safeName+".json")
	return os.WriteFile(filename, data, 0600)
}

// ListInstances returns all VM instances
func ListInstances() ([]*Instance, error) {
	instancesDir, err := config.GetInstancesDir()
	if err != nil {
		return nil, err
	}

	files, err := filepath.Glob(filepath.Join(instancesDir, "*.json"))
	if err != nil {
		return nil, err
	}

	var instances []*Instance
	for _, file := range files {
		inst, err := loadInstance(strings.TrimSuffix(filepath.Base(file), ".json"))
		if err != nil {
			log.Printf("Warning: failed to load instance from %s: %v", file, err)
			continue // Skip corrupted files
		}
		instances = append(instances, inst)
	}

	return instances, nil
}

// loadInstance loads instance metadata from JSON file
func loadInstance(name string) (*Instance, error) {
	instancesDir, err := config.GetInstancesDir()
	if err != nil {
		return nil, err
	}
	filename := filepath.Join(instancesDir, name+".json")
	data, err := os.ReadFile(filename)
	if err != nil {
		return nil, err
	}

	// Parse JSON with comments support
	ast, err := hujson.Parse(data)
	if err != nil {
		return nil, err
	}
	ast.Standardize()

	inst := &Instance{}
	err = json.Unmarshal(ast.Pack(), inst)
	return inst, err
}

// StartInstance starts a VM instance
func StartInstance(name string) error {
	_, err := virsh.ExecuteCommand("start", name)
	return err
}

// StopInstance stops a VM instance
func StopInstance(name string) error {
	_, err := virsh.ExecuteCommand("shutdown", name)
	return err
}

// DeleteInstance deletes a VM instance
func DeleteInstance(name string, purge bool) error {
	// Stop if running
	if err := StopInstance(name); err != nil {
		// Ignore error if already stopped
	}

	// Undefine the domain
	_, err := virsh.ExecuteCommand("undefine", name)
	if err != nil {
		return err
	}

	// Remove metadata file
	instancesDir, err := config.GetInstancesDir()
	if err != nil {
		return err
	}
	safeName := url.PathEscape(name)
	filename := filepath.Join(instancesDir, safeName+".json")
	if err := os.Remove(filename); err != nil {
		return err
	}

	// TODO: Handle purge flag for disk cleanup
	return nil
}
