// internal/config/config.go
package config

import (
	"os"
	"path/filepath"
)

const (
	AppName = "vmcli"
)

func GetConfigDir() string {
	home, _ := os.UserHomeDir()
	return filepath.Join(home, ".local", "share", AppName)
}

func GetInstancesDir() string {
	return filepath.Join(GetConfigDir(), "instances")
}

func GetImagesDir() string {
	return filepath.Join(GetConfigDir(), "images")
}

func EnsureConfigDir() error {
	return os.MkdirAll(GetConfigDir(), 0755)
}
