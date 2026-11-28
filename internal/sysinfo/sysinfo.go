// Package sysinfo reports local host statistics: kernel version, architecture,
// uptime, load average, memory usage, and root filesystem usage.
package sysinfo

import (
	"fmt"
	"os"
	"runtime"
	"strconv"
	"strings"
	"time"
)

// Memory describes physical memory usage in bytes.
type Memory struct {
	Total     uint64
	Available uint64
	Used      uint64
}

// Disk describes filesystem usage in bytes.
type Disk struct {
	Total uint64
	Used  uint64
	Free  uint64
}

// Stats describes the current host.
type Stats struct {
	Hostname     string
	Kernel       string
	Architecture string
	CPUs         int
	Uptime       time.Duration
	LoadAverage  [3]float64
	Memory       Memory
	RootDisk     Disk
}

// Collect gathers host statistics. Values that are not available on the current
// platform are left at their zero value.
func Collect() (Stats, error) {
	stats := Stats{
		Architecture: runtime.GOARCH,
		CPUs:         runtime.NumCPU(),
	}

	hostname, err := os.Hostname()
	if err != nil {
		return stats, fmt.Errorf("read hostname: %w", err)
	}
	stats.Hostname = hostname

	if data, err := os.ReadFile("/proc/sys/kernel/osrelease"); err == nil {
		stats.Kernel = strings.TrimSpace(string(data))
	}
	if data, err := os.ReadFile("/proc/uptime"); err == nil {
		if uptime, err := parseUptime(data); err == nil {
			stats.Uptime = uptime
		}
	}
	if data, err := os.ReadFile("/proc/loadavg"); err == nil {
		if load, err := parseLoadAverage(data); err == nil {
			stats.LoadAverage = load
		}
	}
	if data, err := os.ReadFile("/proc/meminfo"); err == nil {
		if memory, err := parseMeminfo(data); err == nil {
			stats.Memory = memory
		}
	}
	stats.RootDisk = rootDisk()
	return stats, nil
}

// parseUptime reads the first field of /proc/uptime, which is seconds since boot.
func parseUptime(data []byte) (time.Duration, error) {
	fields := strings.Fields(string(data))
	if len(fields) == 0 {
		return 0, fmt.Errorf("empty uptime data")
	}
	seconds, err := strconv.ParseFloat(fields[0], 64)
	if err != nil || seconds < 0 {
		return 0, fmt.Errorf("invalid uptime value %q", fields[0])
	}
	return time.Duration(seconds * float64(time.Second)), nil
}

// parseLoadAverage reads the one-, five-, and fifteen-minute load averages.
func parseLoadAverage(data []byte) ([3]float64, error) {
	var load [3]float64
	fields := strings.Fields(string(data))
	if len(fields) < len(load) {
		return load, fmt.Errorf("load average data has %d fields, want at least %d", len(fields), len(load))
	}
	for i := range load {
		value, err := strconv.ParseFloat(fields[i], 64)
		if err != nil || value < 0 {
			return load, fmt.Errorf("invalid load average value %q", fields[i])
		}
		load[i] = value
	}
	return load, nil
}

// parseMeminfo reads total and available memory from /proc/meminfo. Values in
// that file are expressed in kibibytes and are converted to bytes.
func parseMeminfo(data []byte) (Memory, error) {
	values := make(map[string]uint64)
	for _, line := range strings.Split(string(data), "\n") {
		key, rest, ok := strings.Cut(line, ":")
		if !ok {
			continue
		}
		fields := strings.Fields(rest)
		if len(fields) == 0 {
			continue
		}
		amount, err := strconv.ParseUint(fields[0], 10, 64)
		if err != nil {
			continue
		}
		values[key] = amount * 1024
	}

	total, ok := values["MemTotal"]
	if !ok {
		return Memory{}, fmt.Errorf("MemTotal is missing from meminfo")
	}
	memory := Memory{Total: total, Available: values["MemAvailable"]}
	if memory.Available > memory.Total {
		memory.Available = memory.Total
	}
	memory.Used = memory.Total - memory.Available
	return memory, nil
}
