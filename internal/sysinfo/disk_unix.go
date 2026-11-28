//go:build unix

package sysinfo

import "syscall"

// rootDisk reports usage of the filesystem mounted at "/".
func rootDisk() Disk {
	var stat syscall.Statfs_t
	if err := syscall.Statfs("/", &stat); err != nil {
		return Disk{}
	}
	blockSize := uint64(stat.Bsize)
	return Disk{
		Total: stat.Blocks * blockSize,
		Used:  (stat.Blocks - stat.Bfree) * blockSize,
		Free:  stat.Bavail * blockSize,
	}
}
