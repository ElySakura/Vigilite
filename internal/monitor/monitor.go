package monitor

import (
	"context"
	"fmt"
	"sort"
	"time"

	"github.com/katou/vigilite/internal/config"
	"github.com/shirou/gopsutil/v3/cpu"
	"github.com/shirou/gopsutil/v3/disk"
	"github.com/shirou/gopsutil/v3/mem"
	"github.com/shirou/gopsutil/v3/process"
)

type Collector struct {
	cfg config.Config
}

type Snapshot struct {
	CheckedAt        time.Time
	CPUPercent       float64
	MemoryPercent    float64
	DiskPercent      float64
	DiskMountPoint   string
	MissingProcesses []string
}

type Alert struct {
	Key         string
	Title       string
	Description string
	Value       string
	Threshold   string
}

func NewCollector(cfg config.Config) *Collector {
	return &Collector{cfg: cfg}
}

func (c *Collector) Check(ctx context.Context) ([]Alert, Snapshot, error) {
	snapshot := Snapshot{
		CheckedAt:      time.Now(),
		DiskMountPoint: c.cfg.DiskMountPoint,
	}

	cpuValues, err := cpu.PercentWithContext(ctx, 500*time.Millisecond, false)
	if err != nil {
		return nil, snapshot, fmt.Errorf("collect cpu usage: %w", err)
	}
	if len(cpuValues) > 0 {
		snapshot.CPUPercent = cpuValues[0]
	}

	vm, err := mem.VirtualMemoryWithContext(ctx)
	if err != nil {
		return nil, snapshot, fmt.Errorf("collect memory usage: %w", err)
	}
	snapshot.MemoryPercent = vm.UsedPercent

	du, err := disk.UsageWithContext(ctx, c.cfg.DiskMountPoint)
	if err != nil {
		return nil, snapshot, fmt.Errorf("collect disk usage for %s: %w", c.cfg.DiskMountPoint, err)
	}
	snapshot.DiskPercent = du.UsedPercent

	running, err := runningProcessNames(ctx)
	if err != nil {
		return nil, snapshot, fmt.Errorf("collect processes: %w", err)
	}

	for _, name := range c.cfg.MonitorProcesses {
		if !running[name] {
			snapshot.MissingProcesses = append(snapshot.MissingProcesses, name)
		}
	}
	sort.Strings(snapshot.MissingProcesses)

	alerts := buildAlerts(c.cfg, snapshot)
	return alerts, snapshot, nil
}

func buildAlerts(cfg config.Config, snapshot Snapshot) []Alert {
	alerts := make([]Alert, 0, 3+len(snapshot.MissingProcesses))

	if snapshot.CPUPercent >= cfg.Thresholds.CPUPercent {
		alerts = append(alerts, Alert{
			Key:         "resource:cpu",
			Title:       "CPU usage threshold exceeded",
			Description: "CPU usage is above the configured threshold.",
			Value:       fmt.Sprintf("%.1f%%", snapshot.CPUPercent),
			Threshold:   fmt.Sprintf("%.1f%%", cfg.Thresholds.CPUPercent),
		})
	}
	if snapshot.MemoryPercent >= cfg.Thresholds.MemoryPercent {
		alerts = append(alerts, Alert{
			Key:         "resource:memory",
			Title:       "Memory usage threshold exceeded",
			Description: "Memory usage is above the configured threshold.",
			Value:       fmt.Sprintf("%.1f%%", snapshot.MemoryPercent),
			Threshold:   fmt.Sprintf("%.1f%%", cfg.Thresholds.MemoryPercent),
		})
	}
	if snapshot.DiskPercent >= cfg.Thresholds.DiskPercent {
		alerts = append(alerts, Alert{
			Key:         "resource:disk:" + snapshot.DiskMountPoint,
			Title:       "Disk usage threshold exceeded",
			Description: fmt.Sprintf("Disk usage on %s is above the configured threshold.", snapshot.DiskMountPoint),
			Value:       fmt.Sprintf("%.1f%%", snapshot.DiskPercent),
			Threshold:   fmt.Sprintf("%.1f%%", cfg.Thresholds.DiskPercent),
		})
	}

	for _, name := range snapshot.MissingProcesses {
		alerts = append(alerts, Alert{
			Key:         "process:" + name,
			Title:       "Process is not running",
			Description: fmt.Sprintf("Required process %q was not found.", name),
			Value:       "missing",
			Threshold:   "running",
		})
	}

	return alerts
}

func runningProcessNames(ctx context.Context) (map[string]bool, error) {
	processes, err := process.ProcessesWithContext(ctx)
	if err != nil {
		return nil, err
	}

	names := make(map[string]bool, len(processes))
	for _, proc := range processes {
		name, err := proc.NameWithContext(ctx)
		if err != nil || name == "" {
			continue
		}
		names[name] = true
	}
	return names, nil
}
