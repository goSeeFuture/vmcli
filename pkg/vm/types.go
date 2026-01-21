// pkg/vm/types.go
package vm

import "time"

// VM instance states
const (
	StateCreating        = "creating"
	StateCreated         = "created"
	StateRunning         = "running"
	StateStopped         = "stopped"
	StateError           = "error"
	StateResizing        = "resizing"
	StateResizeCompleted = "completed"
	StateResizeFailed    = "failed"
)

// Disk resize operation states
const (
	ResizeStateNone       = ""
	ResizeStateInProgress = "in-progress"
	ResizeStateCompleted  = "completed"
	ResizeStateFailed     = "failed"
)

// Instance represents a VM instance
type Instance struct {
	Name             string     `json:"name"`
	State            string     `json:"state"`
	Image            string     `json:"image"`
	Created          time.Time  `json:"created"`
	CPUs             int        `json:"cpus,omitempty"`
	Memory           string     `json:"memory,omitempty"`
	Disk             string     `json:"disk,omitempty"`
	IPAddress        string     `json:"ip_address,omitempty"`
	NetworkType      string     `json:"network_type,omitempty"`
	CloudInit        string     `json:"cloud_init,omitempty"`
	OriginalDiskSize string     `json:"original_disk_size,omitempty"`
	TargetDiskSize   string     `json:"target_disk_size,omitempty"`
	ResizeState      string     `json:"resize_state,omitempty"`
	ResizeStarted    time.Time  `json:"resize_started,omitempty"`
	ResizeCompleted  *time.Time `json:"resize_completed,omitempty"`
	ResizeError      string     `json:"resize_error,omitempty"`
	BackupPath       string     `json:"backup_path,omitempty"`
	Imported         bool       `json:"imported,omitempty"`
	ImportedFrom     string     `json:"imported_from,omitempty"`
	OriginalUUID     string     `json:"original_uuid,omitempty"`
}

// LaunchOptions contains options for launching a VM instance
type LaunchOptions struct {
	Name                string
	Image               string
	CPUs                int
	Memory              string
	Disk                string
	Network             string
	CloudInit           string
	RegisterWithLibvirt bool // Register with libvirt for virt-manager visibility
}
