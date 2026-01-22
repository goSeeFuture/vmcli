// pkg/vm/info.go
package vm

import (
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/user/vmcli/pkg/libvirt"
)

type InstanceInfo struct {
	Name         string    `json:"name"`
	State        string    `json:"state"`
	IPv4         string    `json:"ipv4,omitempty"`
	Release      string    `json:"release,omitempty"`
	ImageHash    string    `json:"image_hash,omitempty"`
	CPUs         int       `json:"cpus"`
	Load         string    `json:"load,omitempty"`
	DiskUsage    string    `json:"disk_usage,omitempty"`
	DiskTotal    string    `json:"disk_total,omitempty"`
	DiskPct      float64   `json:"disk_pct,omitempty"`
	MemoryUsage  string    `json:"memory_usage,omitempty"`
	MemoryTotal  string    `json:"memory_total,omitempty"`
	MemoryPct    float64   `json:"memory_pct,omitempty"`
	Mounts       string    `json:"mounts,omitempty"`
	Image        string    `json:"image,omitempty"`
	Created      time.Time `json:"created"`
	NetworkType  string    `json:"network_type,omitempty"`
	Imported     bool      `json:"imported"`
	ImportedFrom string    `json:"imported_from,omitempty"`
}

func GetInstanceInfo(name string) (*InstanceInfo, error) {
	instance, err := loadInstance(name)
	if err != nil {
		return nil, fmt.Errorf("instance %s not found: %w", name, err)
	}

	state := instance.State
	if instance.Imported {
		realState, err := libvirt.GetDomainState(name)
		if err == nil {
			state = realState
		}
	}

	info := &InstanceInfo{
		Name:         instance.Name,
		State:        state,
		Image:        instance.Image,
		CPUs:         instance.CPUs,
		DiskTotal:    instance.Disk,
		IPv4:         instance.IPAddress,
		NetworkType:  instance.NetworkType,
		Created:      instance.Created,
		Imported:     instance.Imported,
		ImportedFrom: instance.ImportedFrom,
	}

	if strings.Contains(strings.ToLower(state), "running") {
		stats, err := getRuntimeStatsViaGuestAgent(name)
		if err == nil {
			info.Release = stats.Release
			info.ImageHash = stats.ImageHash
			info.Load = stats.Load
			info.DiskUsage = stats.DiskUsed
			info.DiskTotal = stats.DiskTotal
			info.DiskPct = stats.DiskPct
			info.MemoryUsage = stats.MemUsed
			info.MemoryTotal = stats.MemTotal
			info.MemoryPct = stats.MemPct
		}

		if info.IPv4 == "" {
			if ip, err := libvirt.GetDomainIPAddress(name); err == nil && ip != "" {
				info.IPv4 = ip
			}
		}
	}

	return info, nil
}

type RuntimeStats struct {
	Release   string
	ImageHash string
	Load      string
	DiskUsed  string
	DiskTotal string
	DiskPct   float64
	MemUsed   string
	MemTotal  string
	MemPct    float64
}

func getRuntimeStatsViaGuestAgent(name string) (*RuntimeStats, error) {
	stats := &RuntimeStats{}

	available, err := libvirt.IsGuestAgentAvailable(name)
	if err != nil || !available {
		return stats, fmt.Errorf("guest agent not available: %w", err)
	}

	var diskUsedRaw, memUsedRaw string

	commands := []struct {
		cmd    string
		output *string
	}{
		{"grep PRETTY_NAME /etc/os-release", &stats.Release},
		{"cat /etc/machine-id | head -c 8", &stats.ImageHash},
		{"cat /proc/loadavg", &stats.Load},
		{"df -h / | tail -1", &diskUsedRaw},
		{"free -h | grep Mem", &memUsedRaw},
	}

	for _, c := range commands {
		result, err := libvirt.ExecuteGuestCommand(name, "sh -c '"+c.cmd+"'", 10)
		if err == nil && result.ExitCode == 0 {
			output := strings.TrimSpace(result.Stdout)
			switch c.output {
			case &stats.Release:
				if idx := strings.Index(output, "="); idx >= 0 {
					stats.Release = strings.Trim(output[idx+1:], `"`)
				}
			case &stats.ImageHash:
				stats.ImageHash = output
			case &stats.Load:
				parts := strings.Fields(output)
				if len(parts) >= 3 {
					stats.Load = fmt.Sprintf("%s %s %s", parts[0], parts[1], parts[2])
				}
			case &diskUsedRaw:
				parts := strings.Fields(output)
				if len(parts) >= 2 {
					diskUsedRaw = parts[2]
					stats.DiskUsed = fmt.Sprintf("%s out of %s", parts[2], parts[1])
					if usedBytes, totalBytes := parseSizeToBytes(parts[2]), parseSizeToBytes(parts[1]); totalBytes > 0 {
						stats.DiskPct = float64(usedBytes) / float64(totalBytes) * 100
					}
				}
			case &memUsedRaw:
				parts := strings.Fields(output)
				if len(parts) >= 3 {
					memUsedRaw = parts[2]
					stats.MemUsed = fmt.Sprintf("%s out of %s", parts[2], parts[1])
					if usedBytes, totalBytes := parseSizeToBytes(parts[2]), parseSizeToBytes(parts[1]); totalBytes > 0 {
						stats.MemPct = float64(usedBytes) / float64(totalBytes) * 100
					}
				}
			}
		}
	}

	return stats, nil
}

func GetAllInstanceInfo() ([]*InstanceInfo, error) {
	instances, err := ListInstances()
	if err != nil {
		return nil, err
	}

	var infoList []*InstanceInfo
	for _, inst := range instances {
		info, err := GetInstanceInfo(inst.Name)
		if err != nil {
			continue
		}
		infoList = append(infoList, info)
	}

	return infoList, nil
}

func (i *InstanceInfo) ToJSON() (string, error) {
	data, err := json.MarshalIndent(i, "", "  ")
	if err != nil {
		return "", err
	}
	return string(data), nil
}

func FormatBytes(sizeStr string) string {
	if sizeStr == "" {
		return "--"
	}

	sizeStr = strings.TrimSpace(sizeStr)

	if strings.Contains(sizeStr, " out of ") {
		parts := strings.Split(sizeStr, " out of ")
		if len(parts) == 2 {
			used := formatSizeValue(parts[0])
			total := formatSizeValue(parts[1])
			return fmt.Sprintf("%s out of %s", used, total)
		}
	}

	formatted := formatSizeValue(sizeStr)
	if formatted == "" {
		return "--"
	}
	return formatted
}

func formatSizeValue(s string) string {
	s = strings.TrimSpace(s)

	multipliers := map[string]int64{
		"K":  1000,
		"Ki": 1024,
		"M":  1000 * 1000,
		"Mi": 1024 * 1024,
		"G":  1000 * 1000 * 1000,
		"Gi": 1024 * 1024 * 1024,
		"T":  1000 * 1000 * 1000 * 1000,
		"Ti": 1024 * 1024 * 1024 * 1024,
	}

	for unit, mult := range multipliers {
		if strings.HasSuffix(s, unit) {
			numStr := strings.TrimSuffix(s, unit)
			num, err := strconv.ParseFloat(numStr, 64)
			if err != nil {
				return s
			}

			bytes := int64(num * float64(mult))

			if bytes >= 1024*1024*1024*1024 {
				return fmt.Sprintf("%.2fGiB", float64(bytes)/(1024*1024*1024*1024))
			}
			if bytes >= 1024*1024*1024 {
				return fmt.Sprintf("%.2fMiB", float64(bytes)/(1024*1024))
			}
			if bytes >= 1024*1024 {
				return fmt.Sprintf("%.2fKiB", float64(bytes)/1024)
			}
			return fmt.Sprintf("%dB", bytes)
		}
	}

	return s
}

func parseSizeToBytes(s string) int64 {
	s = strings.TrimSpace(s)

	multipliers := map[string]int64{
		"K":  1000,
		"Ki": 1024,
		"M":  1000 * 1000,
		"Mi": 1024 * 1024,
		"G":  1000 * 1000 * 1000,
		"Gi": 1024 * 1024 * 1024,
		"T":  1000 * 1000 * 1000 * 1000,
		"Ti": 1024 * 1024 * 1024 * 1024,
	}

	for unit, mult := range multipliers {
		if strings.HasSuffix(s, unit) {
			numStr := strings.TrimSuffix(s, unit)
			num, err := strconv.ParseFloat(numStr, 64)
			if err != nil {
				return 0
			}
			return int64(num * float64(mult))
		}
	}

	if num, err := strconv.ParseFloat(s, 64); err == nil {
		return int64(num)
	}

	return 0
}
