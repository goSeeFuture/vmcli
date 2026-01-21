// Package vm provides VM instance management functionality.
package vm

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/user/vmcli/internal/config"
	"github.com/user/vmcli/pkg/libvirt"
)

// ImportOptions contains options for importing a VM
type ImportOptions struct {
	Name   string
	Force  bool
	DryRun bool
}

// ImportResult represents the result of an import operation
type ImportResult struct {
	Name    string
	Success bool
	State   string
	Memory  string
	Disk    string
	CPUs    int
	Error   string
}

// ImportVM imports an existing libvirt VM into vmcli management
func ImportVM(opts ImportOptions) (*ImportResult, error) {
	result := &ImportResult{
		Name: opts.Name,
	}

	if !libvirt.IsVMExists(opts.Name) {
		return nil, fmt.Errorf("VM '%s' not found in libvirt", opts.Name)
	}

	detail, err := libvirt.GetDomainDetail(opts.Name)
	if err != nil {
		return nil, fmt.Errorf("failed to get domain details: %w", err)
	}

	result.State = detail.State
	result.CPUs = detail.CPUs

	existing, err := loadInstance(opts.Name)
	if err == nil && existing != nil {
		if !opts.Force {
			return nil, fmt.Errorf("VM '%s' already imported (use --force to re-import)", opts.Name)
		}
		fmt.Printf("Warning: Re-importing existing VM '%s'\n", opts.Name)
	}

	if detail.DiskPath != "" {
		if _, err := os.Stat(detail.DiskPath); os.IsNotExist(err) {
			return nil, fmt.Errorf("disk file not found: %s", detail.DiskPath)
		}
		result.Disk = formatBytes(detail.DiskSize)
	}

	result.Memory = formatMemoryKB(detail.Memory)

	if opts.DryRun {
		result.Success = true
		fmt.Printf("[DRY RUN] Would import: %s (CPUs: %d, Memory: %s, Disk: %s)\n",
			opts.Name, result.CPUs, result.Memory, result.Disk)
		return result, nil
	}

	inst := &Instance{
		Name:         opts.Name,
		State:        detail.State,
		Image:        "unknown",
		Created:      time.Now(),
		CPUs:         detail.CPUs,
		Memory:       result.Memory,
		Disk:         result.Disk,
		IPAddress:    detail.IPAddress,
		NetworkType:  detail.Network,
		Imported:     true,
		ImportedFrom: "libvirt",
		OriginalUUID: detail.UUID,
	}

	if err := saveInstance(inst); err != nil {
		return nil, fmt.Errorf("failed to save instance: %w", err)
	}

	result.Success = true
	fmt.Printf("Imported: %s (CPUs: %d, Memory: %s, Disk: %s)\n",
		opts.Name, result.CPUs, result.Memory, result.Disk)

	return result, nil
}

// ImportAllVMs imports all VMs from libvirt
func ImportAllVMs(force bool, dryRun bool) ([]ImportResult, error) {
	domains, err := libvirt.ListAllDomains()
	if err != nil {
		return nil, fmt.Errorf("failed to list libvirt domains: %w", err)
	}

	var results []ImportResult
	for _, name := range domains {
		if !force {
			if _, err := loadInstance(name); err == nil {
				fmt.Printf("Skipping %s: already imported (use --force to re-import)\n", name)
				continue
			}
		}

		result, err := ImportVM(ImportOptions{
			Name:   name,
			Force:  force,
			DryRun: dryRun,
		})
		if err != nil {
			results = append(results, ImportResult{
				Name:    name,
				Success: false,
				Error:   err.Error(),
			})
		} else {
			results = append(results, *result)
		}
	}

	return results, nil
}

// ListLibvirtVMs returns all VMs from libvirt with their details
func ListLibvirtVMs() ([]*Instance, error) {
	domains, err := libvirt.ListAllDomains()
	if err != nil {
		return nil, fmt.Errorf("failed to list libvirt domains: %w", err)
	}

	var instances []*Instance
	for _, name := range domains {
		detail, err := libvirt.GetDomainDetail(name)
		if err != nil {
			continue
		}

		inst := &Instance{
			Name:        name,
			State:       detail.State,
			Image:       "unknown",
			CPUs:        detail.CPUs,
			Memory:      formatMemoryKB(detail.Memory),
			Disk:        formatBytes(detail.DiskSize),
			IPAddress:   detail.IPAddress,
			NetworkType: detail.Network,
			Imported:    false,
		}

		if _, err := loadInstance(name); err == nil {
			inst.Imported = true
		}

		instances = append(instances, inst)
	}

	return instances, nil
}

func formatMemoryKB(kb int64) string {
	if kb >= 1024*1024 {
		return fmt.Sprintf("%dG", kb/(1024*1024))
	} else if kb >= 1024 {
		return fmt.Sprintf("%dM", kb/1024)
	}
	return fmt.Sprintf("%dK", kb)
}

// UnimportOptions contains options for unimporting a VM
type UnimportOptions struct {
	Name  string
	Force bool
}

// UnimportResult represents the result of an unimport operation
type UnimportResult struct {
	Name    string
	Success bool
	Message string
}

// UnimportVM removes a VM from vmcli management
func UnimportVM(name string, force bool) (*UnimportResult, error) {
	result := &UnimportResult{
		Name: name,
	}

	// Load instance to verify it exists and is imported
	inst, err := loadInstance(name)
	if err != nil {
		return nil, fmt.Errorf("VM '%s' not found in vmcli", name)
	}

	if !inst.Imported {
		return nil, fmt.Errorf("VM '%s' is not an imported VM", name)
	}

	// Remove the instance metadata file
	instancesDir, err := config.GetInstancesDir()
	if err != nil {
		return nil, fmt.Errorf("failed to get instances dir: %w", err)
	}

	metadataPath := filepath.Join(instancesDir, name+".json")
	if _, err := os.Stat(metadataPath); os.IsNotExist(err) {
		return nil, fmt.Errorf("metadata file not found: %s", metadataPath)
	}

	// Confirmation (unless force flag is set)
	if !force {
		fmt.Printf("Unimporting '%s' will remove it from vmcli management.\n", name)
		fmt.Printf("The VM will remain in libvirt and can be re-imported later.\n")
		fmt.Printf("Are you sure you want to continue? [y/N]: ")

		var response string
		fmt.Scanln(&response)
		if response != "y" && response != "Y" {
			result.Success = false
			result.Message = "cancelled by user"
			return result, nil
		}
	}

	// Remove metadata file
	if err := os.Remove(metadataPath); err != nil {
		return nil, fmt.Errorf("failed to remove metadata: %w", err)
	}

	result.Success = true
	fmt.Printf("Unimported: %s\n", name)

	return result, nil
}

// UnimportAllVMs removes all imported VMs from vmcli management
func UnimportAllVMs(force bool) ([]UnimportResult, error) {
	instancesDir, err := config.GetInstancesDir()
	if err != nil {
		return nil, fmt.Errorf("failed to get instances dir: %w", err)
	}

	files, err := filepath.Glob(filepath.Join(instancesDir, "*.json"))
	if err != nil {
		return nil, err
	}

	var results []UnimportResult
	for _, file := range files {
		name := strings.TrimSuffix(filepath.Base(file), ".json")
		inst, err := loadInstance(name)
		if err != nil {
			continue
		}

		if !inst.Imported {
			continue
		}

		result, err := UnimportVM(name, force)
		if err != nil {
			results = append(results, UnimportResult{
				Name:    name,
				Success: false,
				Message: err.Error(),
			})
		} else {
			results = append(results, *result)
		}
	}

	return results, nil
}
