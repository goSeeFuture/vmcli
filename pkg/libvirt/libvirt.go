// Package libvirt provides integration with libvirt for VM management.
package libvirt

import (
	"encoding/xml"
	"fmt"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/google/uuid"
)

// DomainXML represents libvirt domain configuration
type DomainXML struct {
	XMLName    xml.Name `xml:"domain"`
	Type       string   `xml:"type,attr"`
	Name       string   `xml:"name"`
	UUID       string   `xml:"uuid"`
	Memory     Memory   `xml:"memory"`
	VCPU       VCPU     `xml:"vcpu"`
	OS         OS       `xml:"os"`
	Features   Features `xml:"features"`
	Clock      Clock    `xml:"clock"`
	OnPowerOff string   `xml:"on_poweroff"`
	OnReboot   string   `xml:"on_reboot"`
	OnCrash    string   `xml:"on_crash"`
	Devices    Devices  `xml:"devices"`
}

// Memory represents memory configuration
type Memory struct {
	Unit string `xml:"unit,attr"`
	MB   int64  `xml:",chardata"`
}

// VCPU represents CPU configuration
type VCPU struct {
	Placement string `xml:"placement,attr,omitempty"`
	Value     int    `xml:",chardata"`
}

// OS represents operating system configuration
type OS struct {
	Type        Type   `xml:"type"`
	BootDevices []Boot `xml:"boot"`
}

// Type represents the OS type
type Type struct {
	Arch    string `xml:"arch,attr"`
	Machine string `xml:"machine,attr"`
	Value   string `xml:",chardata"`
}

// Boot represents a boot device
type Boot struct {
	Dev string `xml:"dev,attr"`
}

// Features represents hardware features
type Features struct {
	ACPI *struct{} `xml:"acpi"`
	APIC *struct{} `xml:"apic"`
}

// Clock represents clock configuration
type Clock struct {
	Offset string `xml:"offset,attr"`
}

// Devices represents VM devices
type Devices struct {
	Disks      []Disk      `xml:"disk"`
	Interfaces []Interface `xml:"interface"`
	Graphics   []Graphics  `xml:"graphics"`
	Video      *Video      `xml:"video,omitempty"`
	Console    *Console    `xml:"console,omitempty"`
}

// Disk represents a disk device
type Disk struct {
	Type     string     `xml:"type,attr"`
	Device   string     `xml:"device,attr"`
	Source   DiskSource `xml:"source"`
	Driver   Driver     `xml:"driver"`
	Target   DiskTarget `xml:"target"`
	ReadOnly bool       `xml:"readonly,attr,omitempty"`
}

// DiskSource represents disk source
type DiskSource struct {
	File string `xml:"file,attr"`
}

// Driver represents disk driver
type Driver struct {
	Name string `xml:"name,attr"`
	Type string `xml:"type,attr"`
}

// DiskTarget represents disk target
type DiskTarget struct {
	Dev string `xml:"dev,attr"`
	Bus string `xml:"bus,attr"`
}

// Interface represents a network interface
type Interface struct {
	Type   string          `xml:"type,attr"`
	Source InterfaceSource `xml:"source"`
	Model  InterfaceModel  `xml:"model"`
}

// InterfaceSource represents interface source
type InterfaceSource struct {
	Network string `xml:"network,attr,omitempty"`
	Bridge  string `xml:"bridge,attr,omitempty"`
}

// InterfaceModel represents interface model
type InterfaceModel struct {
	Type string `xml:"type,attr"`
}

// Graphics represents graphics configuration
type Graphics struct {
	Type     string `xml:"type,attr"`
	AutoPort string `xml:"autoport,attr,omitempty"`
	Listen   string `xml:"listen,attr,omitempty"`
}

// Video represents video configuration
type Video struct {
	Model VideoModel `xml:"model"`
}

// VideoModel represents video model
type VideoModel struct {
	Type string `xml:"type,attr"`
}

// Console represents console configuration
type Console struct {
	Type string `xml:"type,attr"`
}

// DomainInfo holds information about a registered domain
type DomainInfo struct {
	Name       string
	UUID       string
	State      string
	Memory     int64
	VCPU       int
	DiskPath   string
	XMLPath    string
	Registered bool
}

// GenerateDomainXML creates a libvirt domain XML from instance info
func GenerateDomainXML(name, diskPath string, cpus int, memoryMB int64, networkType string) (*DomainXML, error) {
	domUUID := uuid.New().String()

	domain := &DomainXML{
		Type:       "kvm",
		Name:       name,
		UUID:       domUUID,
		Memory:     Memory{Unit: "MiB", MB: memoryMB},
		VCPU:       VCPU{Value: cpus},
		OnPowerOff: "destroy",
		OnReboot:   "restart",
		OnCrash:    "restart",
		OS: OS{
			Type: Type{
				Arch:    "x86_64",
				Machine: "q35",
				Value:   "hvm",
			},
			BootDevices: []Boot{
				{Dev: "hd"},
			},
		},
		Features: Features{
			ACPI: new(struct{}),
			APIC: new(struct{}),
		},
		Clock: Clock{
			Offset: "utc",
		},
		Devices: Devices{
			Disks: []Disk{
				{
					Type:   "file",
					Device: "disk",
					Source: DiskSource{File: diskPath},
					Driver: Driver{Name: "qemu", Type: "qcow2"},
					Target: DiskTarget{Dev: "vda", Bus: "virtio"},
				},
			},
			Interfaces: []Interface{
				{
					Type:   "network",
					Source: InterfaceSource{Network: "default"},
					Model:  InterfaceModel{Type: "virtio"},
				},
			},
			Graphics: []Graphics{
				{Type: "spice", AutoPort: "yes"},
			},
			Video: &Video{
				Model: VideoModel{Type: "qxl"},
			},
			Console: &Console{Type: "pty"},
		},
	}

	switch networkType {
	case "bridge":
		domain.Devices.Interfaces[0].Type = "bridge"
		domain.Devices.Interfaces[0].Source.Bridge = "br0"
		domain.Devices.Interfaces[0].Source.Network = ""
	case "isolated":
		domain.Devices.Interfaces[0].Source.Network = "isolated"
	default:
		domain.Devices.Interfaces[0].Type = "network"
		domain.Devices.Interfaces[0].Source.Network = "default"
	}

	return domain, nil
}

// ToXML converts domain config to XML string
func (d *DomainXML) ToXML() (string, error) {
	data, err := xml.MarshalIndent(d, "", "  ")
	if err != nil {
		return "", fmt.Errorf("failed to marshal domain XML: %w", err)
	}
	return "<?xml version=\"1.0\" encoding=\"UTF-8\"?>\n" + string(data), nil
}

// SaveDomainXML saves domain XML to file
func SaveDomainXML(domain *DomainXML, xmlPath string) error {
	xmlContent, err := domain.ToXML()
	if err != nil {
		return err
	}

	dir := filepath.Dir(xmlPath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return fmt.Errorf("failed to create directory: %w", err)
	}

	return os.WriteFile(xmlPath, []byte(xmlContent), 0644)
}

// ExecuteVirsh executes a virsh command
func ExecuteVirsh(args ...string) (string, error) {
	cmd := exec.Command("virsh", args...)
	output, err := cmd.Output()
	if err != nil {
		if exitErr, ok := err.(*exec.ExitError); ok {
			return string(exitErr.Stderr), fmt.Errorf("virsh failed: %s", string(exitErr.Stderr))
		}
		return "", err
	}
	return string(output), nil
}

// RegisterDomain registers a domain with libvirt using virsh define
func RegisterDomain(name, diskPath string, cpus int, memoryMB int64, networkType string) error {
	xmlPath, err := GetXMLPath(name)
	if err != nil {
		return fmt.Errorf("failed to get XML path: %w", err)
	}

	domain, err := GenerateDomainXML(name, diskPath, cpus, memoryMB, networkType)
	if err != nil {
		return fmt.Errorf("failed to generate domain XML: %w", err)
	}

	if err := SaveDomainXML(domain, xmlPath); err != nil {
		return fmt.Errorf("failed to save domain XML: %w", err)
	}

	output, err := ExecuteVirsh("define", xmlPath)
	if err != nil {
		return fmt.Errorf("failed to define domain: %w, output: %s", err, output)
	}

	return nil
}

// UnregisterDomain removes a domain from libvirt
func UnregisterDomain(name string) error {
	output, err := ExecuteVirsh("undefine", name)
	if err != nil {
		return fmt.Errorf("failed to undefine domain: %w, output: %s", err, output)
	}

	xmlPath, err := GetXMLPath(name)
	if err == nil {
		os.Remove(xmlPath)
	}

	return nil
}

// StartDomain starts a domain
func StartDomain(name string) error {
	output, err := ExecuteVirsh("start", name)
	if err != nil {
		return fmt.Errorf("failed to start domain: %w, output: %s", err, output)
	}
	return nil
}

// ShutdownDomain gracefully shuts down a domain
func ShutdownDomain(name string) error {
	output, err := ExecuteVirsh("shutdown", name)
	if err != nil {
		return fmt.Errorf("failed to shutdown domain: %w, output: %s", err, output)
	}
	return nil
}

// DestroyDomain forcefully stops a domain
func DestroyDomain(name string) error {
	output, err := ExecuteVirsh("destroy", name)
	if err != nil {
		return fmt.Errorf("failed to destroy domain: %w, output: %s", err, output)
	}
	return nil
}

// GetDomainState returns the state of a domain
func GetDomainState(name string) (string, error) {
	output, err := ExecuteVirsh("domstate", name)
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(output), nil
}

// ListDomains lists all domains
func ListDomains() ([]DomainInfo, error) {
	output, err := ExecuteVirsh("list", "--all", "--name", "--uuid")
	if err != nil {
		return nil, fmt.Errorf("failed to list domains: %w", err)
	}

	lines := strings.Split(strings.TrimSpace(output), "\n")
	var domains []DomainInfo

	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}

		parts := strings.Fields(line)
		if len(parts) >= 2 {
			domains = append(domains, DomainInfo{
				Name:  parts[0],
				UUID:  parts[1],
				State: "unknown",
			})
		} else if len(parts) == 1 {
			domains = append(domains, DomainInfo{
				Name:  parts[0],
				State: "unknown",
			})
		}
	}

	return domains, nil
}

// GetDomainInfo returns detailed info about a domain
func GetDomainInfo(name string) (*DomainInfo, error) {
	output, err := ExecuteVirsh("dominfo", name)
	if err != nil {
		return nil, fmt.Errorf("failed to get domain info: %w", err)
	}

	info := &DomainInfo{Name: name}

	lines := strings.Split(output, "\n")
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "Id:") {
			fields := strings.Fields(line)
			if len(fields) >= 2 {
				info.UUID = fields[1]
			}
		} else if strings.HasPrefix(line, "State:") {
			fields := strings.Fields(line)
			if len(fields) >= 2 {
				info.State = fields[1]
			}
		} else if strings.HasPrefix(line, "Max memory:") {
			fields := strings.Fields(line)
			if len(fields) >= 3 {
				fmt.Sscanf(fields[2], "%d", &info.Memory)
			}
		} else if strings.HasPrefix(line, "Used memory:") {
			fields := strings.Fields(line)
			if len(fields) >= 3 {
				fmt.Sscanf(fields[2], "%d", &info.Memory)
			}
		} else if strings.HasPrefix(line, "VCPU(s):") {
			fields := strings.Fields(line)
			if len(fields) >= 2 {
				fmt.Sscanf(fields[1], "%d", &info.VCPU)
			}
		}
	}

	return info, nil
}

// IsRegistered checks if a domain is registered with libvirt
func IsRegistered(name string) bool {
	output, err := ExecuteVirsh("domstate", name)
	if err != nil {
		return false
	}
	state := strings.TrimSpace(output)
	return state != "" && state != "not found"
}

// GetDomainXML returns the XML configuration for a domain
func GetDomainXML(name string) (string, error) {
	output, err := ExecuteVirsh("domxml-to-native", "qemu-argv", name)
	if err != nil {
		return "", fmt.Errorf("failed to get domain XML: %w", err)
	}
	return output, nil
}

// UpdateDiskPath updates the disk path in domain XML
func UpdateDiskPath(name string, newDiskPath string) error {
	xmlPath, err := GetXMLPath(name)
	if err != nil {
		return err
	}

	data, err := os.ReadFile(xmlPath)
	if err != nil {
		return fmt.Errorf("failed to read domain XML: %w", err)
	}

	xmlStr := string(data)
	oldSource := `<source file="`
	newSource := fmt.Sprintf(`<source file="%s"`, newDiskPath)
	xmlStr = strings.ReplaceAll(xmlStr, oldSource, newSource)

	return os.WriteFile(xmlPath, []byte(xmlStr), 0644)
}

// CreateNetwork creates an isolated network
func CreateNetwork(name string) error {
	xml := fmt.Sprintf(`<network><name>%s</name><bridge name="virbr%s"/><isolated/></network>`,
		name, strings.TrimPrefix(name, "isolated-"))

	tmpFile, err := os.CreateTemp("", "net-*.xml")
	if err != nil {
		return err
	}
	defer os.Remove(tmpFile.Name())

	tmpFile.WriteString(xml)
	tmpFile.Close()

	_, err = ExecuteVirsh("net-define", tmpFile.Name())
	if err != nil {
		return fmt.Errorf("failed to define network: %w", err)
	}

	_, err = ExecuteVirsh("net-start", name)
	if err != nil {
		return fmt.Errorf("failed to start network: %w", err)
	}

	return nil
}

// GetLibvirtDir returns the libvirt qemu directory
func GetLibvirtDir() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".config", "libvirt", "qemu"), nil
}

// GetXMLPath returns the XML file path for a domain
func GetXMLPath(name string) (string, error) {
	libvirtDir, err := GetLibvirtDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(libvirtDir, name+".xml"), nil
}

// EnsureLibvirtDir creates the libvirt directory if it doesn't exist
func EnsureLibvirtDir() error {
	dir, err := GetLibvirtDir()
	if err != nil {
		return err
	}
	return os.MkdirAll(dir, 0755)
}

// ParseMemory converts memory string to MB
func ParseMemory(memStr string) (int64, error) {
	if memStr == "" {
		return 1024, nil
	}

	var num float64
	var unit string
	_, err := fmt.Sscanf(memStr, "%f%s", &num, &unit)
	if err != nil {
		return 0, fmt.Errorf("failed to parse memory: %w", err)
	}

	multiplier := float64(1)
	switch unit {
	case "K", "KB", "k", "kb":
		multiplier = 1
	case "M", "MB", "m", "mb":
		multiplier = 1024
	case "G", "GB", "g", "gb":
		multiplier = 1024 * 1024
	case "T", "TB", "t", "tb":
		multiplier = 1024 * 1024 * 1024
	default:
		if unit == "" {
			return int64(num), nil
		}
		return 0, fmt.Errorf("unknown memory unit: %s", unit)
	}

	return int64(num * multiplier), nil
}

// DomainDetail holds detailed information about a libvirt domain
type DomainDetail struct {
	Name       string
	UUID       string
	State      string
	CPUs       int
	Memory     int64 // in KB
	MaxMemory  int64 // in KB
	DiskPath   string
	DiskSize   int64 // in bytes
	DiskFormat string
	Network    string
	IPAddress  string
}

// GetDomainDetail returns detailed information about a domain for import
func GetDomainDetail(name string) (*DomainDetail, error) {
	detail := &DomainDetail{
		Name: name,
	}

	// Get domain info
	output, err := ExecuteVirsh("dominfo", name)
	if err != nil {
		return nil, fmt.Errorf("failed to get domain info: %w", err)
	}

	lines := strings.Split(output, "\n")
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "Id:") {
			fields := strings.Fields(line)
			if len(fields) >= 2 && fields[1] != "-" {
				detail.UUID = fields[1]
			}
		} else if strings.HasPrefix(line, "UUID:") {
			fields := strings.Fields(line)
			if len(fields) >= 2 {
				detail.UUID = fields[1]
			}
		} else if strings.HasPrefix(line, "State:") {
			fields := strings.Fields(line)
			if len(fields) >= 2 {
				// Join all fields after "State:" to get full state (e.g., "shut off")
				if len(fields) > 2 {
					detail.State = strings.Join(fields[1:], " ")
				} else {
					detail.State = fields[1]
				}
			}
		} else if strings.HasPrefix(line, "Max memory:") {
			fields := strings.Fields(line)
			if len(fields) >= 3 {
				fmt.Sscanf(fields[2], "%d", &detail.MaxMemory)
				detail.Memory = detail.MaxMemory
			}
		} else if strings.HasPrefix(line, "Used memory:") {
			fields := strings.Fields(line)
			if len(fields) >= 3 {
				fmt.Sscanf(fields[2], "%d", &detail.Memory)
			}
		} else if strings.HasPrefix(line, "VCPU(s):") || strings.HasPrefix(line, "CPU(s):") {
			fields := strings.Fields(line)
			if len(fields) >= 2 {
				fmt.Sscanf(fields[1], "%d", &detail.CPUs)
			}
		}
	}

	// Get disk path from domain XML
	diskPath, err := GetDiskPathFromDomain(name)
	if err != nil {
		return nil, fmt.Errorf("failed to get disk path: %w", err)
	}
	detail.DiskPath = diskPath

	// Get disk size
	if diskPath != "" {
		fileInfo, err := os.Stat(diskPath)
		if err == nil {
			detail.DiskSize = fileInfo.Size()
		}
		diskInfo, _ := GetDiskInfo(diskPath)
		if diskInfo != nil {
			detail.DiskFormat = diskInfo.Format
			if detail.DiskSize == 0 {
				detail.DiskSize = diskInfo.VirtualSize
			}
		}
	}

	// Get network from XML
	network, _ := GetNetworkFromDomain(name)
	detail.Network = network

	// Get IP address if VM is running
	ip, _ := GetDomainIPAddress(name)
	detail.IPAddress = ip

	return detail, nil
}

// GetDiskPathFromDomain extracts the disk path from domain XML
func GetDiskPathFromDomain(name string) (string, error) {
	output, err := ExecuteVirsh("dumpxml", name)
	if err != nil {
		return "", err
	}

	// Look for <source file='...'>
	lines := strings.Split(output, "\n")
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if strings.Contains(line, "<source file=") {
			// Extract file path from: <source file='path' or <source file="path"
			idx := strings.Index(line, "file=")
			if idx >= 0 {
				filePart := line[idx+5:] // skip file= to start at quote
				// Find closing quote
				if filePart[0] == '"' || filePart[0] == '\'' {
					quoteChar := filePart[0]
					endIdx := -1
					for i := 1; i < len(filePart); i++ {
						if filePart[i] == quoteChar {
							endIdx = i
							break
						}
					}
					if endIdx > 0 {
						return filePart[1:endIdx], nil
					}
				}
			}
		}
	}

	return "", fmt.Errorf("disk path not found")
}

// DiskInfo contains detailed disk information
type DiskInfo struct {
	Path        string
	Format      string
	VirtualSize int64 // Virtual size in bytes
	ActualSize  int64 // Actual allocated size in bytes
	Encryption  string
}

// GetDiskInfo returns detailed disk information using qemu-img
func GetDiskInfo(diskPath string) (*DiskInfo, error) {
	info := &DiskInfo{
		Path: diskPath,
	}

	// Get file info as fallback
	fileInfo, err := os.Stat(diskPath)
	if err != nil {
		return nil, fmt.Errorf("failed to stat disk file: %w", err)
	}
	info.ActualSize = fileInfo.Size()

	// Get qemu-img info
	cmd := exec.Command("qemu-img", "info", "--output=json", diskPath)
	output, err := cmd.Output()
	if err != nil {
		return info, nil // Return what we have
	}

	outputStr := string(output)

	// Parse format
	if strings.Contains(outputStr, `"format": "qcow2"`) {
		info.Format = "qcow2"
	} else if strings.Contains(outputStr, `"format": "raw"`) {
		info.Format = "raw"
	} else if strings.Contains(outputStr, `"format": "vmdk"`) {
		info.Format = "vmdk"
	} else {
		info.Format = "unknown"
	}

	// Parse virtual size (looking for "virtual size: N (X bytes)")
	virtualSizePattern := `"virtual-size": (\d+)`
	re := regexp.MustCompile(virtualSizePattern)
	matches := re.FindStringSubmatch(outputStr)
	if len(matches) >= 2 {
		fmt.Sscanf(matches[1], "%d", &info.VirtualSize)
	}

	// If virtual size not found, use actual size
	if info.VirtualSize == 0 {
		info.VirtualSize = info.ActualSize
	}

	// Parse actual size from on-disk size
	actualSizeRe := regexp.MustCompile(`"actual-size": (\d+)`)
	matches = actualSizeRe.FindStringSubmatch(outputStr)
	if len(matches) >= 2 {
		fmt.Sscanf(matches[1], "%d", &info.ActualSize)
	}

	// Check for encryption
	if strings.Contains(outputStr, `"encrypted": true`) {
		info.Encryption = "yes"
	}

	return info, nil
}

// GetDiskFormat detects the disk format using qemu-img
func GetDiskFormat(diskPath string) string {
	info, err := GetDiskInfo(diskPath)
	if err != nil {
		return "unknown"
	}
	return info.Format
}

// GetNetworkFromDomain extracts the network type from domain XML
func GetNetworkFromDomain(name string) (string, error) {
	output, err := ExecuteVirsh("domxml-to-native", "qemu-argv", name)
	if err != nil {
		return "default", err
	}

	if strings.Contains(output, "-netdev") && strings.Contains(output, "bridge") {
		return "bridge", nil
	}
	return "default", nil
}

// GetDomainIPAddress returns the IP address of a domain
func GetDomainIPAddress(name string) (string, error) {
	// First try domifaddr for running VMs
	output, err := ExecuteVirsh("domifaddr", name)
	if err == nil {
		lines := strings.Split(output, "\n")
		for _, line := range lines {
			line = strings.TrimSpace(line)
			if strings.HasPrefix(line, " ") || strings.HasPrefix(line, "\t") || strings.Contains(line, "ipv4") {
				fields := strings.Fields(line)
				if len(fields) >= 4 {
					ip := fields[3]
					if strings.Contains(ip, "/") {
						ip = ip[:strings.Index(ip, "/")]
					}
					if net.ParseIP(ip) != nil {
						return ip, nil
					}
				}
			}
		}
	}

	// Fallback: try to get IP from DHCP lease files using MAC address
	mac, err := GetDomainMAC(name)
	if err == nil && mac != "" {
		ip, _ := getIPFromDHCPLeases(mac)
		if ip != "" {
			return ip, nil
		}
	}

	// Fallback: try to get IP from ARP table using MAC address
	if mac != "" {
		ip, _ := getIPFromARP(mac)
		if ip != "" {
			return ip, nil
		}
	}

	return "", nil
}

// getIPFromDHCPLeases looks up the IP address from DHCP lease files based on MAC address
func getIPFromDHCPLeases(mac string) (string, error) {
	mac = strings.ToLower(mac)

	// Common locations for DHCP lease files
	leasePaths := []string{
		"/var/lib/libvirt/dnsmasq/default.leases",
		"/var/lib/libvirt/dnsmasq/virbr0.leases",
		"/var/lib/libvirt/dnsmasq/" + mac + ".leases",
	}

	for _, path := range leasePaths {
		data, err := os.ReadFile(path)
		if err != nil {
			continue
		}

		lines := strings.Split(string(data), "\n")
		for _, line := range lines {
			fields := strings.Fields(line)
			if len(fields) >= 5 {
				// Format: expiry_time mac_address hostname ip_address client_id
				leaseMac := strings.ToLower(fields[1])
				if leaseMac == mac {
					ip := fields[3]
					if net.ParseIP(ip) != nil {
						return ip, nil
					}
				}
			}
		}
	}

	return "", nil
}

// GetDomainMAC returns the MAC address of a domain
func GetDomainMAC(name string) (string, error) {
	output, err := ExecuteVirsh("dumpxml", name)
	if err != nil {
		return "", err
	}

	lines := strings.Split(output, "\n")
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if strings.Contains(line, "<mac address=") {
			idx := strings.Index(line, "address=")
			if idx >= 0 {
				macPart := line[idx+8:]
				if len(macPart) >= 17 && (macPart[0] == '"' || macPart[0] == '\'') {
					return macPart[1:18], nil
				}
			}
		}
	}
	return "", fmt.Errorf("MAC address not found")
}

// getIPFromARP looks up the IP address for a given MAC address in the ARP table
func getIPFromARP(mac string) (string, error) {
	// Normalize MAC format
	mac = strings.ToLower(mac)

	// Try reading from /proc/net/arp
	data, err := os.ReadFile("/proc/net/arp")
	if err == nil {
		lines := strings.Split(string(data), "\n")
		for _, line := range lines[1:] { // Skip header
			fields := strings.Fields(line)
			if len(fields) >= 4 {
				arpMac := strings.ToLower(fields[3])
				if arpMac == mac {
					ip := fields[0]
					if net.ParseIP(ip) != nil && ip != "0.0.0.0" {
						return ip, nil
					}
				}
			}
		}
	}

	// Try using arp command as fallback
	cmd := exec.Command("arp", "-n", "-e")
	output, err := cmd.Output()
	if err == nil {
		lines := strings.Split(string(output), "\n")
		for _, line := range lines {
			fields := strings.Fields(line)
			if len(fields) >= 5 {
				arpMac := strings.ToLower(fields[4])
				if arpMac == mac {
					ip := fields[0]
					if net.ParseIP(ip) != nil && ip != "?" {
						return ip, nil
					}
				}
			}
		}
	}

	return "", nil
}

// ListAllDomains returns all domains from libvirt
func ListAllDomains() ([]string, error) {
	output, err := ExecuteVirsh("list", "--all", "--name")
	if err != nil {
		return nil, fmt.Errorf("failed to list domains: %w", err)
	}

	lines := strings.Split(strings.TrimSpace(output), "\n")
	var domains []string
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line != "" {
			domains = append(domains, line)
		}
	}
	return domains, nil
}

// IsVMExists checks if a VM exists in libvirt
func IsVMExists(name string) bool {
	domains, err := ListAllDomains()
	if err != nil {
		return false
	}
	for _, d := range domains {
		if d == name {
			return true
		}
	}
	return false
}
