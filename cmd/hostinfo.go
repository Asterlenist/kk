package cmd

import (
	"fmt"
	"strings"
	"time"

	"kk/internal/sysinfo"
	"kk/systeminfo"
)

// HostInfo prints a compact host report.
func HostInfo() error {
	info, err := systeminfo.Detect()
	if err != nil {
		return err
	}
	stats, err := sysinfo.Collect()
	if err != nil {
		return err
	}

	label := info.Distribution
	if label == "" {
		label = info.OS
	}

	fmt.Println(bold(label))
	fmt.Printf("Host:      %s (%s, %d CPUs)\n", stats.Hostname, stats.Architecture, stats.CPUs)
	if stats.Kernel != "" {
		fmt.Printf("Kernel:    %s\n", stats.Kernel)
	}
	if stats.Uptime > 0 {
		fmt.Printf("Uptime:    %s\n", formatDuration(stats.Uptime))
	}
	fmt.Printf("Load:      %.2f %.2f %.2f\n", stats.LoadAverage[0], stats.LoadAverage[1], stats.LoadAverage[2])
	if stats.Memory.Total > 0 {
		fmt.Printf("Memory:    %s / %s (%.0f%%)\n", humanBytes(stats.Memory.Used), humanBytes(stats.Memory.Total), percent(stats.Memory.Used, stats.Memory.Total))
	}
	if stats.RootDisk.Total > 0 {
		fmt.Printf("Disk (/):  %s / %s (%.0f%%)\n", humanBytes(stats.RootDisk.Used), humanBytes(stats.RootDisk.Total), percent(stats.RootDisk.Used, stats.RootDisk.Total))
	}
	if info.PackageManager == "" {
		fmt.Println("Packages:  no supported package manager")
	} else {
		fmt.Printf("Packages:  %s\n", info.PackageManager)
	}
	return nil
}

// Memory prints memory usage.
func Memory(args []string) error {
	if err := rejectArgs(args, "usage: kk memory"); err != nil {
		return err
	}
	stats, err := sysinfo.Collect()
	if err != nil {
		return err
	}
	if stats.Memory.Total == 0 {
		return fmt.Errorf("memory information is not available on this platform")
	}
	fmt.Printf("Total:     %s\n", humanBytes(stats.Memory.Total))
	fmt.Printf("Used:      %s (%.0f%%)\n", humanBytes(stats.Memory.Used), percent(stats.Memory.Used, stats.Memory.Total))
	fmt.Printf("Available: %s\n", humanBytes(stats.Memory.Available))
	return nil
}

// Disk prints root filesystem usage.
func Disk(args []string) error {
	if err := rejectArgs(args, "usage: kk disk"); err != nil {
		return err
	}
	stats, err := sysinfo.Collect()
	if err != nil {
		return err
	}
	disk := stats.RootDisk
	if disk.Total == 0 {
		return fmt.Errorf("filesystem information is not available on this platform")
	}
	fmt.Println("Path:  /")
	fmt.Printf("Total: %s\n", humanBytes(disk.Total))
	fmt.Printf("Used:  %s (%.0f%%)\n", humanBytes(disk.Used), percent(disk.Used, disk.Total))
	fmt.Printf("Free:  %s\n", humanBytes(disk.Free))
	return nil
}

// Uptime prints uptime and load average.
func Uptime(args []string) error {
	if err := rejectArgs(args, "usage: kk uptime"); err != nil {
		return err
	}
	stats, err := sysinfo.Collect()
	if err != nil {
		return err
	}
	if stats.Uptime <= 0 {
		return fmt.Errorf("uptime information is not available on this platform")
	}
	fmt.Printf("Uptime: %s\n", formatDuration(stats.Uptime))
	fmt.Printf("Load:   %.2f %.2f %.2f\n", stats.LoadAverage[0], stats.LoadAverage[1], stats.LoadAverage[2])
	return nil
}

// formatDuration renders a duration as days, hours, and minutes.
func formatDuration(d time.Duration) string {
	if d <= 0 {
		return "unknown"
	}
	days := d / (24 * time.Hour)
	d -= days * 24 * time.Hour
	hours := d / time.Hour
	d -= hours * time.Hour
	minutes := d / time.Minute

	parts := make([]string, 0, 3)
	if days > 0 {
		parts = append(parts, fmt.Sprintf("%dd", days))
	}
	if hours > 0 || days > 0 {
		parts = append(parts, fmt.Sprintf("%dh", hours))
	}
	parts = append(parts, fmt.Sprintf("%dm", minutes))
	return strings.Join(parts, " ")
}
