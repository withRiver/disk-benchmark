package benchmark

import (
	"bufio"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"syscall"
	"time"

	"disk-benchmark/internal/models"
)

// CollectSystemInfo gathers system information for the benchmark report
func CollectSystemInfo(targetPath string) (*models.SystemInfo, error) {
	info := models.NewSystemInfo()

	// Hostname
	hostname, err := os.Hostname()
	if err == nil {
		info.Hostname = hostname
	}

	// OS information
	info.OS = getOSInfo()

	// Kernel version
	info.Kernel = getKernelVersion()

	// CPU information
	info.CPUModel, info.CPUCores = getCPUInfo()

	// Memory information
	info.MemoryGB = getMemoryGB()

	// Disk information for target path
	info.DiskModel = getDiskModel(targetPath)
	info.DiskSizeGB = getDiskSizeGB(targetPath)
	info.Filesystem = getFilesystem(targetPath)
	info.MountOptions = getMountOptions(targetPath)

	return info, nil
}

// GetAvailableDisks returns a list of available disks/partitions for testing
func GetAvailableDisks() ([]models.DiskInfo, error) {
	disks := make([]models.DiskInfo, 0)

	// Read /proc/mounts to get mounted filesystems
	file, err := os.Open("/proc/mounts")
	if err != nil {
		return nil, fmt.Errorf("failed to read mounts: %w", err)
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		fields := strings.Fields(scanner.Text())
		if len(fields) < 4 {
			continue
		}

		device := fields[0]
		mountPoint := fields[1]
		fsType := fields[2]

		// Skip virtual filesystems
		if !strings.HasPrefix(device, "/dev/") {
			continue
		}

		// Skip special devices
		if strings.Contains(device, "loop") || strings.Contains(device, "ram") {
			continue
		}

		// Get disk stats
		var stat syscall.Statfs_t
		if err := syscall.Statfs(mountPoint, &stat); err != nil {
			continue
		}

		totalGB := float64(stat.Blocks*uint64(stat.Bsize)) / (1024 * 1024 * 1024)
		availGB := float64(stat.Bavail*uint64(stat.Bsize)) / (1024 * 1024 * 1024)

		disk := models.DiskInfo{
			Path:        device,
			MountPoint:  mountPoint,
			Filesystem:  fsType,
			SizeGB:      totalGB,
			AvailableGB: availGB,
			Model:       getDiskModel(mountPoint),
		}

		disks = append(disks, disk)
	}

	return disks, nil
}

func getOSInfo() string {
	// Try /etc/os-release first
	file, err := os.Open("/etc/os-release")
	if err == nil {
		defer file.Close()
		scanner := bufio.NewScanner(file)
		for scanner.Scan() {
			line := scanner.Text()
			if strings.HasPrefix(line, "PRETTY_NAME=") {
				value := strings.TrimPrefix(line, "PRETTY_NAME=")
				return strings.Trim(value, "\"")
			}
		}
	}

	// Fallback to uname
	out, err := exec.Command("uname", "-o").Output()
	if err == nil {
		return strings.TrimSpace(string(out))
	}

	return "Linux"
}

func getKernelVersion() string {
	out, err := exec.Command("uname", "-r").Output()
	if err != nil {
		return "unknown"
	}
	return strings.TrimSpace(string(out))
}

func getCPUInfo() (model string, cores int) {
	file, err := os.Open("/proc/cpuinfo")
	if err != nil {
		return "unknown", 0
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := scanner.Text()
		if strings.HasPrefix(line, "model name") {
			parts := strings.SplitN(line, ":", 2)
			if len(parts) == 2 {
				model = strings.TrimSpace(parts[1])
			}
		}
		if strings.HasPrefix(line, "processor") {
			cores++
		}
	}

	if model == "" {
		model = "unknown"
	}
	return model, cores
}

func getMemoryGB() float64 {
	file, err := os.Open("/proc/meminfo")
	if err != nil {
		return 0
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := scanner.Text()
		if strings.HasPrefix(line, "MemTotal:") {
			re := regexp.MustCompile(`\d+`)
			match := re.FindString(line)
			if kb, err := strconv.ParseFloat(match, 64); err == nil {
				return kb / (1024 * 1024) // Convert KB to GB
			}
		}
	}
	return 0
}

func getDiskModel(path string) string {
	// Get the device for the path
	device := getDeviceForPath(path)
	if device == "" {
		return "unknown"
	}

	// Extract base device name (e.g., sda from sda1)
	baseName := filepath.Base(device)
	re := regexp.MustCompile(`^([a-z]+)`)
	match := re.FindString(baseName)
	if match == "" {
		return "unknown"
	}

	// Try to read model from /sys/block
	modelPath := fmt.Sprintf("/sys/block/%s/device/model", match)
	data, err := os.ReadFile(modelPath)
	if err == nil {
		return strings.TrimSpace(string(data))
	}

	return "unknown"
}

func getDiskSizeGB(path string) float64 {
	var stat syscall.Statfs_t
	if err := syscall.Statfs(path, &stat); err != nil {
		return 0
	}
	return float64(stat.Blocks*uint64(stat.Bsize)) / (1024 * 1024 * 1024)
}

func getFilesystem(path string) string {
	file, err := os.Open("/proc/mounts")
	if err != nil {
		return "unknown"
	}
	defer file.Close()

	absPath, _ := filepath.Abs(path)
	var bestMatch string
	var bestFs string

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		fields := strings.Fields(scanner.Text())
		if len(fields) < 3 {
			continue
		}
		mountPoint := fields[1]
		fsType := fields[2]

		if strings.HasPrefix(absPath, mountPoint) && len(mountPoint) > len(bestMatch) {
			bestMatch = mountPoint
			bestFs = fsType
		}
	}

	if bestFs == "" {
		return "unknown"
	}
	return bestFs
}

func getMountOptions(path string) string {
	file, err := os.Open("/proc/mounts")
	if err != nil {
		return ""
	}
	defer file.Close()

	absPath, _ := filepath.Abs(path)
	var bestMatch string
	var bestOptions string

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		fields := strings.Fields(scanner.Text())
		if len(fields) < 4 {
			continue
		}
		mountPoint := fields[1]
		options := fields[3]

		if strings.HasPrefix(absPath, mountPoint) && len(mountPoint) > len(bestMatch) {
			bestMatch = mountPoint
			bestOptions = options
		}
	}

	return bestOptions
}

func getDeviceForPath(path string) string {
	file, err := os.Open("/proc/mounts")
	if err != nil {
		return ""
	}
	defer file.Close()

	absPath, _ := filepath.Abs(path)
	var bestMatch string
	var bestDevice string

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		fields := strings.Fields(scanner.Text())
		if len(fields) < 2 {
			continue
		}
		device := fields[0]
		mountPoint := fields[1]

		if strings.HasPrefix(absPath, mountPoint) && len(mountPoint) > len(bestMatch) {
			bestMatch = mountPoint
			bestDevice = device
		}
	}

	return bestDevice
}

// CheckDiskSpace verifies there's enough space for the test file
func CheckDiskSpace(path string, requiredBytes int64) error {
	var stat syscall.Statfs_t
	if err := syscall.Statfs(path, &stat); err != nil {
		return fmt.Errorf("failed to check disk space: %w", err)
	}

	availableBytes := int64(stat.Bavail) * int64(stat.Bsize)
	if availableBytes < requiredBytes {
		return fmt.Errorf("insufficient disk space: need %.2f GB, have %.2f GB",
			float64(requiredBytes)/(1024*1024*1024),
			float64(availableBytes)/(1024*1024*1024))
	}

	return nil
}

// GetTestFilePath returns the path for the test file
func GetTestFilePath(targetPath string) string {
	return filepath.Join(targetPath, fmt.Sprintf(".disk_benchmark_test_%d", time.Now().UnixNano()))
}
