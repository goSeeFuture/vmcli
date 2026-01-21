// pkg/vm/history.go
package vm

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sort"
	"time"

	"github.com/user/vmcli/internal/config"
)

// ResizeHistoryEntry represents a completed resize operation record
type ResizeHistoryEntry struct {
	OperationID   string        `json:"operation_id"`
	InstanceName  string        `json:"instance_name"`
	OldSize       string        `json:"old_size"`
	NewSize       string        `json:"new_size"`
	StartTime     time.Time     `json:"start_time"`
	EndTime       time.Time     `json:"end_time"`
	Duration      time.Duration `json:"duration"`
	Status        string        `json:"status"` // "success", "failed", "rolled_back"
	ErrorMessage  string        `json:"error_message,omitempty"`
	UserInitiated bool          `json:"user_initiated"`
	BackupUsed    bool          `json:"backup_used"`
}

// ResizeHistory manages resize operation history
type ResizeHistory struct {
	Entries    []ResizeHistoryEntry `json:"entries"`
	MaxEntries int                  `json:"max_entries"`
}

// RecordResizeHistory saves a resize operation to history
func RecordResizeHistory(entry ResizeHistoryEntry) error {
	history, err := loadHistory()
	if err != nil {
		return err
	}

	// Add new entry
	history.Entries = append(history.Entries, entry)

	// Maintain max entries (default 100 per instance)
	maxEntries := 100
	if len(history.Entries) > maxEntries {
		history.Entries = history.Entries[len(history.Entries)-maxEntries:]
	}

	return saveHistory(history)
}

// GetInstanceHistory retrieves resize history for a specific instance
func GetInstanceHistory(instanceName string, limit int) ([]ResizeHistoryEntry, error) {
	history, err := loadHistory()
	if err != nil {
		return nil, err
	}

	var instanceHistory []ResizeHistoryEntry
	for _, entry := range history.Entries {
		if entry.InstanceName == instanceName {
			instanceHistory = append(instanceHistory, entry)
		}
	}

	// Return most recent entries (limit)
	if limit > 0 && len(instanceHistory) > limit {
		start := len(instanceHistory) - limit
		instanceHistory = instanceHistory[start:]
	}

	// Sort by start time (most recent first)
	sort.Slice(instanceHistory, func(i, j int) bool {
		return instanceHistory[i].StartTime.After(instanceHistory[j].StartTime)
	})

	return instanceHistory, nil
}

// GetAllHistory retrieves all resize history
func GetAllHistory(limit int) ([]ResizeHistoryEntry, error) {
	history, err := loadHistory()
	if err != nil {
		return nil, err
	}

	entries := history.Entries

	// Return most recent entries
	if limit > 0 && len(entries) > limit {
		start := len(entries) - limit
		entries = entries[start:]
	}

	// Sort by start time (most recent first)
	sort.Slice(entries, func(i, j int) bool {
		return entries[i].StartTime.After(entries[j].StartTime)
	})

	return entries, nil
}

// loadHistory loads the resize history from disk
func loadHistory() (*ResizeHistory, error) {
	configDir, err := config.GetConfigDir()
	if err != nil {
		return nil, err
	}

	historyFile := filepath.Join(configDir, "history", "resize_history.json")

	data, err := os.ReadFile(historyFile)
	if err != nil {
		if os.IsNotExist(err) {
			return &ResizeHistory{MaxEntries: 100}, nil
		}
		return nil, err
	}

	var history ResizeHistory
	if err := json.Unmarshal(data, &history); err != nil {
		return nil, err
	}

	return &history, nil
}

// saveHistory saves the resize history to disk
func saveHistory(history *ResizeHistory) error {
	configDir, err := config.GetConfigDir()
	if err != nil {
		return err
	}

	historyDir := filepath.Join(configDir, "history")
	if err := os.MkdirAll(historyDir, 0755); err != nil {
		return err
	}

	historyFile := filepath.Join(historyDir, "resize_history.json")
	data, err := json.MarshalIndent(history, "", "  ")
	if err != nil {
		return err
	}

	return os.WriteFile(historyFile, data, 0600)
}
