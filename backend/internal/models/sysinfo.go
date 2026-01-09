package models

import "time"

// SystemInfo contains system environment information at test time
type SystemInfo struct {
	Hostname     string    `json:"hostname"`
	OS           string    `json:"os"`
	Kernel       string    `json:"kernel"`
	CPUModel     string    `json:"cpu_model"`
	CPUCores     int       `json:"cpu_cores"`
	MemoryGB     float64   `json:"memory_gb"`
	DiskModel    string    `json:"disk_model"`
	DiskSizeGB   float64   `json:"disk_size_gb"`
	Filesystem   string    `json:"filesystem"`
	MountOptions string    `json:"mount_options"`
	TestTime     time.Time `json:"test_time"`
}

// NewSystemInfo creates a new SystemInfo with current timestamp
func NewSystemInfo() *SystemInfo {
	return &SystemInfo{
		TestTime: time.Now(),
	}
}

// DiskInfo represents information about a disk/partition
type DiskInfo struct {
	Path        string  `json:"path"`
	MountPoint  string  `json:"mount_point"`
	Filesystem  string  `json:"filesystem"`
	SizeGB      float64 `json:"size_gb"`
	AvailableGB float64 `json:"available_gb"`
	Model       string  `json:"model"`
}
