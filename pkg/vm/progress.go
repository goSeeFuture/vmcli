// pkg/vm/progress.go
package vm

import (
	"fmt"
	"strings"
	"time"
)

// EstimateResizeTime provides time estimate for disk resize operations
func EstimateResizeTime(oldSize, newSize string) (time.Duration, error) {
	oldBytes, err := ParseSize(oldSize)
	if err != nil {
		return 0, err
	}

	newBytes, err := ParseSize(newSize)
	if err != nil {
		return 0, err
	}

	// Calculate size difference
	sizeDelta := newBytes - oldBytes
	if sizeDelta <= 0 {
		return 0, fmt.Errorf("new size must be larger than old size")
	}

	// Base estimation: ~50MB/s for qcow2 operations
	// Includes backup creation, filesystem operations, verification
	bytesPerSecond := int64(50 * 1024 * 1024) // 50 MB/s

	estimatedSeconds := sizeDelta / bytesPerSecond

	// Add fixed overhead for qcow2 metadata updates and verification
	overheadSeconds := int64(5) // 5 seconds base overhead

	totalSeconds := estimatedSeconds + overheadSeconds

	// Sanity check: minimum 2 seconds, maximum 30 minutes
	if totalSeconds < 2 {
		totalSeconds = 2
	}
	if totalSeconds > 30*60 {
		totalSeconds = 30 * 60
	}

	return time.Duration(totalSeconds) * time.Second, nil
}

// EstimateBatchTime provides time estimate for batch operations
func EstimateBatchTime(req *BatchResizeRequest) (time.Duration, error) {
	totalTime := time.Duration(0)

	for instance, newSize := range req.Instances {
		inst, err := loadInstance(instance)
		if err != nil {
			continue // Skip invalid instances
		}

		estTime, err := EstimateResizeTime(inst.Disk, newSize)
		if err != nil {
			continue
		}

		totalTime += estTime
	}

	// Apply concurrency factor (up to 3x speedup with concurrent processing)
	if req.Options.MaxConcurrency > 1 {
		speedup := float64(req.Options.MaxConcurrency)
		if speedup > 3.0 {
			speedup = 3.0
		}
		totalTime = time.Duration(float64(totalTime) / speedup)
	}

	return totalTime, nil
}

// ResizeProgress tracks progress of a resize operation
type ResizeProgress struct {
	OperationID  string    `json:"operation_id"`
	Phase        string    `json:"phase"`
	Progress     int       `json:"progress"` // 0-100
	Message      string    `json:"message"`
	StartTime    time.Time `json:"start_time"`
	EstimatedEnd time.Time `json:"estimated_end,omitempty"`
}

// ProgressCallback is called to report progress updates
type ProgressCallback func(progress *ResizeProgress)

// CreateProgressBar creates a progress bar for resize operations
func CreateProgressBar(operationID string, estimatedTime time.Duration, callback ProgressCallback) *ResizeProgress {
	now := time.Now()

	rp := &ResizeProgress{
		OperationID: operationID,
		Phase:       "initializing",
		Progress:    0,
		Message:     "Preparing resize operation...",
		StartTime:   now,
	}

	if estimatedTime > 0 {
		rp.EstimatedEnd = now.Add(estimatedTime)
	}

	if callback != nil {
		callback(rp)
	}

	return rp
}

// UpdateProgress updates progress and calls callback
func (rp *ResizeProgress) UpdateProgress(phase string, progress int, message string, callback ProgressCallback) {
	rp.Phase = phase
	rp.Progress = progress
	rp.Message = message

	if callback != nil {
		callback(rp)
	}
}

// ConsoleProgressBar displays progress in console
type ConsoleProgressBar struct {
	lastProgress int
	startTime    time.Time
	estimatedEnd time.Time
}

// NewConsoleProgressBar creates a console progress bar
func NewConsoleProgressBar(operationID string, estimatedTime time.Duration) *ConsoleProgressBar {
	now := time.Now()
	cpb := &ConsoleProgressBar{
		lastProgress: -1,
		startTime:    now,
	}

	if estimatedTime > 0 {
		cpb.estimatedEnd = now.Add(estimatedTime)
	}

	fmt.Printf("Resize operation: %s\n", operationID)
	fmt.Printf("Estimated time: %s\n", formatDuration(estimatedTime))
	fmt.Printf("Started at: %s\n", now.Format("15:04:05"))
	fmt.Println()

	return cpb
}

// Update displays progress update
func (cpb *ConsoleProgressBar) Update(progress *ResizeProgress) {
	if progress.Progress != cpb.lastProgress {
		cpb.lastProgress = progress.Progress

		// Simple progress bar
		width := 40
		filled := (progress.Progress * width) / 100
		bar := strings.Repeat("█", filled) + strings.Repeat("░", width-filled)

		remaining := ""
		if !cpb.estimatedEnd.IsZero() && progress.Progress > 0 {
			totalEstimated := cpb.estimatedEnd.Sub(cpb.startTime)
			remainingTime := time.Duration((100 - progress.Progress)) * totalEstimated / time.Duration(progress.Progress)
			remaining = fmt.Sprintf(" (%s remaining)", formatDuration(remainingTime))
		}

		fmt.Printf("\r[%s] %d%% %s %s", bar, progress.Progress, progress.Message, remaining)

		if progress.Progress >= 100 {
			fmt.Println() // New line at completion
		}
	}
}

func formatDuration(d time.Duration) string {
	if d < time.Minute {
		return fmt.Sprintf("%.0fs", d.Seconds())
	} else if d < time.Hour {
		minutes := int(d.Minutes())
		seconds := int(d.Seconds()) % 60
		return fmt.Sprintf("%dm%ds", minutes, seconds)
	} else {
		hours := int(d.Hours())
		minutes := int(d.Minutes()) % 60
		return fmt.Sprintf("%dh%dm", hours, minutes)
	}
}
