package analytics

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"time"

	"github.com/vjranagit/tekton-pipeline/pkg/types"
)

// ExecutionRecord represents a single task or pipeline execution
type ExecutionRecord struct {
	ID           string              `json:"id"`
	Type         string              `json:"type"` // "task" or "pipeline"
	Name         string              `json:"name"`
	Status       types.RunStatus     `json:"status"`
	StartTime    time.Time           `json:"start_time"`
	EndTime      time.Time           `json:"end_time"`
	Duration     time.Duration       `json:"duration"`
	Params       map[string]string   `json:"params"`
	CacheHit     bool                `json:"cache_hit"`
	ErrorMessage string              `json:"error_message,omitempty"`
}

// Analytics tracks and analyzes execution performance
type Analytics struct {
	dataDir string
}

// NewAnalytics creates a new analytics instance
func NewAnalytics(dataDir string) (*Analytics, error) {
	if dataDir == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			return nil, fmt.Errorf("failed to get home directory: %w", err)
		}
		dataDir = filepath.Join(home, ".tknctl", "analytics")
	}

	if err := os.MkdirAll(dataDir, 0755); err != nil {
		return nil, fmt.Errorf("failed to create analytics directory: %w", err)
	}

	return &Analytics{dataDir: dataDir}, nil
}

// Record saves an execution record
func (a *Analytics) Record(record ExecutionRecord) error {
	record.ID = fmt.Sprintf("%s_%d", record.Name, time.Now().UnixNano())
	
	// Store in daily file for efficient querying
	dateKey := record.StartTime.Format("2006-01-02")
	filePath := filepath.Join(a.dataDir, fmt.Sprintf("%s.jsonl", dateKey))

	f, err := os.OpenFile(filePath, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		return fmt.Errorf("failed to open analytics file: %w", err)
	}
	defer f.Close()

	data, err := json.Marshal(record)
	if err != nil {
		return fmt.Errorf("failed to marshal record: %w", err)
	}

	if _, err := f.Write(append(data, '\n')); err != nil {
		return fmt.Errorf("failed to write record: %w", err)
	}

	return nil
}

// GetRecords retrieves execution records within a time range
func (a *Analytics) GetRecords(startDate, endDate time.Time) ([]ExecutionRecord, error) {
	var records []ExecutionRecord

	// Iterate through date range
	for d := startDate; !d.After(endDate); d = d.AddDate(0, 0, 1) {
		dateKey := d.Format("2006-01-02")
		filePath := filepath.Join(a.dataDir, fmt.Sprintf("%s.jsonl", dateKey))

		data, err := os.ReadFile(filePath)
		if err != nil {
			if os.IsNotExist(err) {
				continue
			}
			return nil, fmt.Errorf("failed to read analytics file: %w", err)
		}

		// Parse JSONL
		lines := []byte{}
		for _, b := range data {
			if b == '\n' {
				if len(lines) > 0 {
					var record ExecutionRecord
					if err := json.Unmarshal(lines, &record); err == nil {
						records = append(records, record)
					}
					lines = []byte{}
				}
			} else {
				lines = append(lines, b)
			}
		}
	}

	return records, nil
}

// Stats represents execution statistics
type Stats struct {
	TotalExecutions int
	SuccessRate     float64
	AverageDuration time.Duration
	CacheHitRate    float64
	ByTask          map[string]TaskStats
	ByDate          map[string]DateStats
	SlowestTasks    []TaskStats
}

// TaskStats represents statistics for a specific task
type TaskStats struct {
	TaskName        string
	ExecutionCount  int
	SuccessCount    int
	FailureCount    int
	AverageDuration time.Duration
	MinDuration     time.Duration
	MaxDuration     time.Duration
	CacheHitCount   int
}

// DateStats represents statistics for a specific date
type DateStats struct {
	Date            string
	ExecutionCount  int
	SuccessCount    int
	AverageDuration time.Duration
}

// ComputeStats analyzes execution records and returns statistics
func (a *Analytics) ComputeStats(days int) (*Stats, error) {
	endDate := time.Now()
	startDate := endDate.AddDate(0, 0, -days)

	records, err := a.GetRecords(startDate, endDate)
	if err != nil {
		return nil, err
	}

	stats := &Stats{
		ByTask: make(map[string]TaskStats),
		ByDate: make(map[string]DateStats),
	}

	taskDurations := make(map[string][]time.Duration)
	successCount := 0
	cacheHitCount := 0

	for _, record := range records {
		stats.TotalExecutions++

		if record.Status == types.StatusSucceeded {
			successCount++
		}

		if record.CacheHit {
			cacheHitCount++
		}

		// Update task stats
		taskStat, exists := stats.ByTask[record.Name]
		if !exists {
			taskStat = TaskStats{
				TaskName:    record.Name,
				MinDuration: record.Duration,
				MaxDuration: record.Duration,
			}
		}

		taskStat.ExecutionCount++
		if record.Status == types.StatusSucceeded {
			taskStat.SuccessCount++
		} else {
			taskStat.FailureCount++
		}

		if record.CacheHit {
			taskStat.CacheHitCount++
		}

		if record.Duration < taskStat.MinDuration {
			taskStat.MinDuration = record.Duration
		}
		if record.Duration > taskStat.MaxDuration {
			taskStat.MaxDuration = record.Duration
		}

		taskDurations[record.Name] = append(taskDurations[record.Name], record.Duration)
		stats.ByTask[record.Name] = taskStat

		// Update date stats
		dateKey := record.StartTime.Format("2006-01-02")
		dateStat := stats.ByDate[dateKey]
		dateStat.Date = dateKey
		dateStat.ExecutionCount++
		if record.Status == types.StatusSucceeded {
			dateStat.SuccessCount++
		}
		stats.ByDate[dateKey] = dateStat
	}

	// Calculate averages
	if stats.TotalExecutions > 0 {
		stats.SuccessRate = float64(successCount) / float64(stats.TotalExecutions) * 100
		stats.CacheHitRate = float64(cacheHitCount) / float64(stats.TotalExecutions) * 100
	}

	for taskName, durations := range taskDurations {
		if len(durations) > 0 {
			var total time.Duration
			for _, d := range durations {
				total += d
			}
			taskStat := stats.ByTask[taskName]
			taskStat.AverageDuration = total / time.Duration(len(durations))
			stats.ByTask[taskName] = taskStat
		}
	}

	// Find slowest tasks
	var taskStatsList []TaskStats
	for _, ts := range stats.ByTask {
		taskStatsList = append(taskStatsList, ts)
	}
	sort.Slice(taskStatsList, func(i, j int) bool {
		return taskStatsList[i].AverageDuration > taskStatsList[j].AverageDuration
	})
	if len(taskStatsList) > 5 {
		stats.SlowestTasks = taskStatsList[:5]
	} else {
		stats.SlowestTasks = taskStatsList
	}

	return stats, nil
}

// FormatStats returns a human-readable statistics report
func (s *Stats) FormatStats() string {
	report := "📊 Performance Analytics\n\n"
	report += fmt.Sprintf("Total Executions: %d\n", s.TotalExecutions)
	report += fmt.Sprintf("Success Rate: %.1f%%\n", s.SuccessRate)
	report += fmt.Sprintf("Cache Hit Rate: %.1f%%\n\n", s.CacheHitRate)

	report += "🐌 Slowest Tasks:\n"
	for i, task := range s.SlowestTasks {
		report += fmt.Sprintf("%d. %s - %.2fs avg (min: %.2fs, max: %.2fs)\n",
			i+1,
			task.TaskName,
			task.AverageDuration.Seconds(),
			task.MinDuration.Seconds(),
			task.MaxDuration.Seconds())
	}

	report += "\n📈 Task Statistics:\n"
	for _, task := range s.ByTask {
		successRate := 0.0
		if task.ExecutionCount > 0 {
			successRate = float64(task.SuccessCount) / float64(task.ExecutionCount) * 100
		}
		report += fmt.Sprintf("  %s: %d runs, %.1f%% success, %.2fs avg\n",
			task.TaskName,
			task.ExecutionCount,
			successRate,
			task.AverageDuration.Seconds())
	}

	return report
}
