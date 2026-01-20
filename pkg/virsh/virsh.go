// pkg/virsh/virsh.go
package virsh

import (
	"os/exec"
	"strings"
)

// ExecuteCommand executes a virsh command and returns output
func ExecuteCommand(args ...string) (string, error) {
	cmd := exec.Command("virsh", args...)
	output, err := cmd.Output()
	if err != nil {
		return "", err
	}
	return string(output), nil
}

// ListDomains lists all domains (VMs)
func ListDomains() ([]string, error) {
	output, err := ExecuteCommand("list", "--all", "--name")
	if err != nil {
		return nil, err
	}
	lines := strings.Split(strings.TrimSpace(output), "\n")
	var domains []string
	for _, line := range lines {
		if strings.TrimSpace(line) != "" {
			domains = append(domains, strings.TrimSpace(line))
		}
	}
	return domains, nil
}
