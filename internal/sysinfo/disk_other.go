//go:build !unix

package sysinfo

// rootDisk reports no filesystem data on platforms without statfs support.
func rootDisk() Disk {
	return Disk{}
}
