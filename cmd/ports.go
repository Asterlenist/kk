package cmd

import (
	"fmt"

	"kk/internal/sysinfo"
)

// Ports prints the TCP and UDP sockets that are currently listening.
func Ports(args []string) error {
	if err := rejectArgs(args, "usage: kk ports"); err != nil {
		return err
	}
	listeners, err := sysinfo.Listeners()
	if err != nil {
		return err
	}
	if len(listeners) == 0 {
		Info("No listening sockets found")
		return nil
	}
	fmt.Println(bold(fmt.Sprintf("%-6s %-45s %s", "PROTO", "ADDRESS", "PORT")))
	for _, listener := range listeners {
		fmt.Printf("%-6s %-45s %d\n", listener.Protocol, listener.Address, listener.Port)
	}
	return nil
}
