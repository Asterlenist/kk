package sysinfo

import (
	"testing"
	"time"
)

func TestParseMeminfo(t *testing.T) {
	memory, err := parseMeminfo([]byte("MemTotal:       16000000 kB\nMemFree:         1000000 kB\nMemAvailable:    4000000 kB\n"))
	if err != nil {
		t.Fatal(err)
	}
	if memory.Total != 16000000*1024 {
		t.Errorf("Total = %d, want %d", memory.Total, 16000000*1024)
	}
	if memory.Available != 4000000*1024 {
		t.Errorf("Available = %d, want %d", memory.Available, 4000000*1024)
	}
	if memory.Used != (16000000-4000000)*1024 {
		t.Errorf("Used = %d, want %d", memory.Used, (16000000-4000000)*1024)
	}
}

func TestParseMeminfoClampsAvailable(t *testing.T) {
	memory, err := parseMeminfo([]byte("MemTotal: 1000 kB\nMemAvailable: 5000 kB\n"))
	if err != nil {
		t.Fatal(err)
	}
	if memory.Available != memory.Total || memory.Used != 0 {
		t.Fatalf("memory = %+v, want available clamped to total", memory)
	}
}

func TestParseMeminfoRequiresTotal(t *testing.T) {
	if _, err := parseMeminfo([]byte("MemFree: 1000 kB\n")); err == nil {
		t.Fatal("expected an error for meminfo without MemTotal")
	}
}

func TestParseUptime(t *testing.T) {
	got, err := parseUptime([]byte("12345.67 67890.12\n"))
	if err != nil {
		t.Fatal(err)
	}
	want := 12345*time.Second + 670*time.Millisecond
	if got != want {
		t.Fatalf("parseUptime() = %v, want %v", got, want)
	}
}

func TestParseUptimeRejectsInvalidInput(t *testing.T) {
	for _, input := range []string{"", "abc 1.0", "-5 1.0"} {
		if _, err := parseUptime([]byte(input)); err == nil {
			t.Errorf("parseUptime(%q) unexpectedly succeeded", input)
		}
	}
}

func TestParseLoadAverage(t *testing.T) {
	got, err := parseLoadAverage([]byte("0.52 0.58 0.59 1/234 5678\n"))
	if err != nil {
		t.Fatal(err)
	}
	want := [3]float64{0.52, 0.58, 0.59}
	if got != want {
		t.Fatalf("parseLoadAverage() = %v, want %v", got, want)
	}
}

func TestParseLoadAverageRejectsShortInput(t *testing.T) {
	if _, err := parseLoadAverage([]byte("0.52 0.58\n")); err == nil {
		t.Fatal("expected an error for incomplete load average data")
	}
}
