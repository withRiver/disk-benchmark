package benchmark

import (
	"os"
	"os/exec"
)

// ClearCache clears the system page cache.
// This requires root privileges on Linux.
func ClearCache() error {
	// Check if running as root
	if os.Geteuid() != 0 {
		return nil // Silently skip if not root
	}

	// Sync filesystems first
	if err := exec.Command("sync").Run(); err != nil {
		return err
	}

	// Drop caches
	// 1 = free pagecache
	// 2 = free dentries and inodes
	// 3 = free pagecache, dentries and inodes
	if err := os.WriteFile("/proc/sys/vm/drop_caches", []byte("3"), 0644); err != nil {
		return err
	}

	return nil
}

// ClearPageCache clears only the page cache.
func ClearPageCache() error {
	if os.Geteuid() != 0 {
		return nil
	}

	if err := exec.Command("sync").Run(); err != nil {
		return err
	}

	return os.WriteFile("/proc/sys/vm/drop_caches", []byte("1"), 0644)
}
