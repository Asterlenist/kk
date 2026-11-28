package sysinfo

import (
	"fmt"
	"net"
	"os"
	"sort"
	"strconv"
	"strings"
)

// Listener describes a socket in the listening state.
type Listener struct {
	Protocol string
	Address  string
	Port     int
}

// Listeners returns the TCP and UDP sockets currently listening on the host.
// It reads the proc filesystem, so it is available on Linux only.
func Listeners() ([]Listener, error) {
	files := []struct {
		path     string
		protocol string
		ipv6     bool
		udp      bool
	}{
		{"/proc/net/tcp", "tcp", false, false},
		{"/proc/net/tcp6", "tcp6", true, false},
		{"/proc/net/udp", "udp", false, true},
		{"/proc/net/udp6", "udp6", true, true},
	}

	var listeners []Listener
	read := 0
	for _, file := range files {
		data, err := os.ReadFile(file.path)
		if err != nil {
			if os.IsNotExist(err) {
				continue
			}
			return nil, fmt.Errorf("read %s: %w", file.path, err)
		}
		read++
		parsed, err := parseProcNet(data, file.protocol, file.ipv6, file.udp)
		if err != nil {
			return nil, fmt.Errorf("parse %s: %w", file.path, err)
		}
		listeners = append(listeners, parsed...)
	}
	if read == 0 {
		return nil, fmt.Errorf("socket information is not available on this platform")
	}

	sort.Slice(listeners, func(i, j int) bool {
		if listeners[i].Port != listeners[j].Port {
			return listeners[i].Port < listeners[j].Port
		}
		return listeners[i].Protocol < listeners[j].Protocol
	})
	return listeners, nil
}

// parseProcNet parses the table format shared by /proc/net/tcp and related files.
// TCP rows in state 0A (LISTEN) and UDP rows with no remote peer are returned.
func parseProcNet(data []byte, protocol string, ipv6, udp bool) ([]Listener, error) {
	var listeners []Listener
	lines := strings.Split(strings.TrimSpace(string(data)), "\n")
	for i, line := range lines {
		if i == 0 {
			continue // header
		}
		fields := strings.Fields(line)
		if len(fields) < 4 {
			continue
		}
		local, remote, state := fields[1], fields[2], fields[3]
		if udp {
			if !strings.HasSuffix(remote, ":0000") {
				continue
			}
		} else if state != "0A" {
			continue
		}

		addressHex, portHex, ok := strings.Cut(local, ":")
		if !ok {
			continue
		}
		port, err := strconv.ParseUint(portHex, 16, 16)
		if err != nil {
			continue
		}
		address, err := decodeAddress(addressHex, ipv6)
		if err != nil {
			continue
		}
		listeners = append(listeners, Listener{
			Protocol: protocol,
			Address:  address,
			Port:     int(port),
		})
	}
	return listeners, nil
}

// decodeAddress converts the kernel's little-endian hex address into a string.
func decodeAddress(hex string, ipv6 bool) (string, error) {
	if ipv6 {
		if len(hex) != 32 {
			return "", fmt.Errorf("invalid IPv6 address %q", hex)
		}
		bytes := make([]byte, 0, net.IPv6len)
		for word := 0; word < 4; word++ {
			chunk := hex[word*8 : word*8+8]
			value, err := strconv.ParseUint(chunk, 16, 32)
			if err != nil {
				return "", fmt.Errorf("invalid IPv6 address %q", hex)
			}
			bytes = append(bytes,
				byte(value), byte(value>>8), byte(value>>16), byte(value>>24))
		}
		return net.IP(bytes).String(), nil
	}

	if len(hex) != 8 {
		return "", fmt.Errorf("invalid IPv4 address %q", hex)
	}
	value, err := strconv.ParseUint(hex, 16, 32)
	if err != nil {
		return "", fmt.Errorf("invalid IPv4 address %q", hex)
	}
	ip := net.IPv4(
		byte(value), byte(value>>8), byte(value>>16), byte(value>>24),
	)
	return ip.String(), nil
}
