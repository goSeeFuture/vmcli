// pkg/vm/types.go
package vm

import "time"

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

type LaunchOptions struct {
	Name      string
	Image     string
	CPUs      int
	Memory    string
	Disk      string
	Network   string
	CloudInit string
}
