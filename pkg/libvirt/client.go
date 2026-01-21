package libvirt

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/digitalocean/go-libvirt"
	"github.com/digitalocean/go-libvirt/socket/dialers"
)

type GuestExecResult struct {
	ExitCode   int
	Stdout     string
	Stderr     string
	ExitCode64 int64
}

var libvirtConn *libvirt.Libvirt
var connError error

func connectLibvirt() (*libvirt.Libvirt, error) {
	l := libvirt.NewWithDialer(dialers.NewLocal())
	if err := l.Connect(); err != nil {
		return nil, fmt.Errorf("failed to connect to libvirt: %w", err)
	}
	return l, nil
}

func getLibvirtConn() (*libvirt.Libvirt, error) {
	// Always try to (re)connect if we have no connection or had an error
	if libvirtConn == nil || connError != nil {
		connError = nil
		var err error
		libvirtConn, err = connectLibvirt()
		if err != nil {
			connError = err
			return nil, fmt.Errorf("libvirt connection failed: %w\nHint: Run 'groups' and ensure your user is in the 'libvirt' group.\nIf not, run: sudo usermod -aG libvirt $USER && newgrp libvirt", err)
		}
	}
	return libvirtConn, nil
}

func disconnectLibvirt() {
	if libvirtConn != nil {
		libvirtConn.Disconnect()
		libvirtConn = nil
	}
}

func lookupDomainByName(l *libvirt.Libvirt, name string) (libvirt.Domain, error) {
	domains, _, err := l.ConnectListAllDomains(1, libvirt.ConnectListDomainsActive|libvirt.ConnectListDomainsInactive)
	if err != nil {
		return libvirt.Domain{}, fmt.Errorf("failed to list domains: %w", err)
	}

	for _, d := range domains {
		if d.Name == name {
			return d, nil
		}
	}

	return libvirt.Domain{}, fmt.Errorf("domain not found: %s", name)
}

func IsGuestAgentAvailable(name string) (bool, error) {
	l, err := getLibvirtConn()
	if err != nil {
		return false, err
	}

	domain, err := lookupDomainByName(l, name)
	if err != nil {
		return false, err
	}

	testCmd := `{"execute":"guest-ping"}`
	result, err := l.QEMUDomainAgentCommand(domain, testCmd, 5, 0)
	if err != nil {
		return false, nil
	}

	if len(result) == 0 {
		return false, nil
	}

	responseStr := result[0]
	if responseStr == "" {
		return false, nil
	}

	var response map[string]interface{}
	if err := json.Unmarshal([]byte(responseStr), &response); err != nil {
		return false, nil
	}

	if _, ok := response["return"]; ok {
		return true, nil
	}

	return false, nil
}

func ExecuteGuestCommand(name string, command string, timeoutSeconds int) (GuestExecResult, error) {
	l, err := getLibvirtConn()
	if err != nil {
		return GuestExecResult{}, err
	}

	domain, err := lookupDomainByName(l, name)
	if err != nil {
		return GuestExecResult{}, err
	}

	execCmd := fmt.Sprintf(`{"execute":"guest-exec","arguments":{"path":"sh","arg":["-c","%s"],"capture-output":true}}`,
		strings.ReplaceAll(command, `"`, `\"`))

	result, err := l.QEMUDomainAgentCommand(domain, execCmd, int32(timeoutSeconds), 0)
	if err != nil {
		return GuestExecResult{}, fmt.Errorf("guest agent command failed: %w", err)
	}

	if len(result) == 0 || result[0] == "" {
		return GuestExecResult{}, fmt.Errorf("empty response from guest agent")
	}

	var response map[string]interface{}
	if err := json.Unmarshal([]byte(result[0]), &response); err != nil {
		return GuestExecResult{}, fmt.Errorf("failed to parse response: %w", err)
	}

	// Check for error
	if errMsg, ok := response["error"]; ok {
		if errMap, ok := errMsg.(map[string]interface{}); ok {
			if desc, ok := errMap["desc"]; ok {
				return GuestExecResult{}, fmt.Errorf("guest error: %v", desc)
			}
		}
		return GuestExecResult{}, fmt.Errorf("guest agent error: %v", errMsg)
	}

	// PID is inside "return" object
	returnData, ok := response["return"].(map[string]interface{})
	if !ok {
		return GuestExecResult{}, fmt.Errorf("invalid response format: no return data")
	}

	pidData, ok := returnData["pid"]
	if !ok {
		return GuestExecResult{}, fmt.Errorf("no PID in response")
	}

	pid, ok := pidData.(float64)
	if !ok {
		return GuestExecResult{}, fmt.Errorf("invalid PID type")
	}

	// Poll for command completion
	execResult := GuestExecResult{}
	maxAttempts := 60

	// Wait for command to potentially complete before polling
	time.Sleep(500 * time.Millisecond)

	for i := 0; i < maxAttempts; i++ {
		statusCmd := fmt.Sprintf(`{"execute":"guest-exec-status","arguments":{"pid":%d}}`, int(pid))
		statusResult, err := l.QEMUDomainAgentCommand(domain, statusCmd, 5, 0)

		// If error and not last attempt, retry after longer delay
		if err != nil && i < maxAttempts-1 {
			time.Sleep(200 * time.Millisecond)
			statusResult, err = l.QEMUDomainAgentCommand(domain, statusCmd, 5, 0)
		}

		// If still error, continue polling
		if err != nil {
			continue
		}

		if len(statusResult) == 0 || statusResult[0] == "" {
			continue
		}

		var statusResponse map[string]interface{}
		if err := json.Unmarshal([]byte(statusResult[0]), &statusResponse); err != nil {
			continue
		}

		// Check if there's an error
		if errMsg, ok := statusResponse["error"]; ok {
			if _, ok := errMsg.(map[string]interface{}); ok {
				if i > 0 {
					if execResult.ExitCode != 0 || execResult.Stdout != "" || execResult.Stderr != "" {
						return execResult, nil
					}
				}
			}
			time.Sleep(200 * time.Millisecond)
			continue
		}

		// Status data is inside "return" object
		returnData, ok := statusResponse["return"].(map[string]interface{})
		if !ok {
			time.Sleep(200 * time.Millisecond)
			continue
		}

		// Check if command has exited
		if exited, ok := returnData["exited"].(bool); ok && exited {
			// Parse the completed status
			if exitCode, ok := returnData["exitcode"]; ok {
				if ec, ok := exitCode.(float64); ok {
					execResult.ExitCode = int(ec)
				} else if ec64, ok := exitCode.(int64); ok {
					execResult.ExitCode64 = ec64
					execResult.ExitCode = int(ec64)
				}
			}

			if stdoutData, ok := returnData["out-data"]; ok {
				if stdout, ok := stdoutData.(string); ok {
					if data, err := base64.StdEncoding.DecodeString(stdout); err == nil {
						execResult.Stdout = string(data)
					} else {
						execResult.Stdout = stdout
					}
				}
			}

			if stderrData, ok := returnData["err-data"]; ok {
				if stderr, ok := stderrData.(string); ok {
					if data, err := base64.StdEncoding.DecodeString(stderr); err == nil {
						execResult.Stderr = string(data)
					} else {
						execResult.Stderr = stderr
					}
				}
			}

			return execResult, nil
		}
	}

	return GuestExecResult{}, fmt.Errorf("command did not complete within timeout")
}

func DomainExists(name string) (bool, error) {
	l, err := getLibvirtConn()
	if err != nil {
		return false, err
	}

	_, err = lookupDomainByName(l, name)
	if err != nil {
		if strings.Contains(err.Error(), "not found") {
			return false, nil
		}
		return false, err
	}

	return true, nil
}

func GetDomainStateByName(name string) (string, error) {
	l, err := getLibvirtConn()
	if err != nil {
		return "", err
	}

	domain, err := lookupDomainByName(l, name)
	if err != nil {
		return "", err
	}

	state, _, _, _, _, err := l.DomainGetInfo(domain)
	if err != nil {
		return "", err
	}

	switch state {
	case 1:
		return "running", nil
	case 2:
		return "paused", nil
	case 3:
		return "shutdown", nil
	case 4:
		return "crashed", nil
	case 0:
		return "no state", nil
	default:
		return "unknown", nil
	}
}
