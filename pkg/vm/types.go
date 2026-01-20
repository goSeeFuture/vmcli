// pkg/vm/types.go
package vm

import "time"

// VM instance states
const (
	StateCreating = "creating"
	StateCreated  = "created"
	StateRunning  = "running"
	StateStopped  = "stopped"
	StateError    = "error"
)

// Instance represents a VM instance
type Instance struct {
	Name        string    `json:"name"`
	State       string    `json:"state"`
	Image       string    `json:"image"`
	Created     time.Time `json:"created"`
	CPUs        int       `json:"cpus,omitempty"`
	Memory      string    `json:"memory,omitempty"`
	Disk        string    `json:"disk,omitempty"`
	IPAddress   string    `json:"ip_address,omitempty"`
	NetworkType string    `json:"network_type,omitempty"`
	CloudInit   string    `json:"cloud_init,omitempty"`
}

// LaunchOptions contains options for launching a VM instance
type LaunchOptions struct {
	Name      string
	Image     string
	CPUs      int
	Memory    string
	Disk      string
	Network   string
	CloudInit string
}
