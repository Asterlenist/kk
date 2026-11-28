package cmd

import (
	"fmt"
	"runtime"
	"strings"
)

func goVersion() string {
	return strings.TrimPrefix(runtime.Version(), "go")
}

// humanBytes formats a byte count using binary (IEC) units.
func humanBytes(n uint64) string {
	const unit = 1024
	if n < unit {
		return fmt.Sprintf("%d B", n)
	}
	div, exp := uint64(unit), 0
	for value := n / unit; value >= unit && exp < 5; value /= unit {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.1f %ciB", float64(n)/float64(div), "KMGTPE"[exp])
}

// percent returns used/total as a rounded percentage, or 0 when total is zero.
func percent(used, total uint64) float64 {
	if total == 0 {
		return 0
	}
	return float64(used) / float64(total) * 100
}
