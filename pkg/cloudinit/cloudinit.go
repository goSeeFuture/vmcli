// pkg/cloudinit/cloudinit.go
package cloudinit

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"

	"github.com/user/vmcli/internal/config"
)

// GenerateISO creates a cloud-init ISO from user data and metadata
func GenerateISO(userData, metaData string) (string, error) {
	if err := config.EnsureConfigDir(); err != nil {
		return "", err
	}

	configDir, err := config.GetConfigDir()
	if err != nil {
		return "", err
	}

	tmpDir := filepath.Join(configDir, "tmp")
	if err := os.MkdirAll(tmpDir, 0755); err != nil {
		return "", err
	}

	// Write user-data
	userDataFile := filepath.Join(tmpDir, "user-data")
	if err := os.WriteFile(userDataFile, []byte(userData), 0644); err != nil {
		return "", err
	}

	// Write meta-data
	metaDataFile := filepath.Join(tmpDir, "meta-data")
	metaDataContent := metaData
	if metaDataContent == "" {
		metaDataContent = "instance-id: vmcli-instance\nlocal-hostname: vmcli\n"
	}
	if err := os.WriteFile(metaDataFile, []byte(metaDataContent), 0644); err != nil {
		return "", err
	}

	// Generate ISO using cloud-localds
	isoPath := filepath.Join(tmpDir, "cloud-init.iso")
	cmd := exec.Command("cloud-localds", isoPath, userDataFile, metaDataFile)
	if err := cmd.Run(); err != nil {
		return "", fmt.Errorf("cloud-localds failed: %v", err)
	}

	return isoPath, nil
}
