package catalog

import (
	"fmt"
	"os"
	"runtime"
	"strings"
	"syscall"
)

func capacity(folder, provider string) string {
	const mib = 1 << 20
	var disk syscall.Statfs_t
	if syscall.Statfs(folder, &disk) != nil {
		return "Waiting for workspace storage."
	}
	if disk.Bavail*uint64(disk.Bsize) < 512*mib {
		return "Waiting for at least 512 MiB of free disk space."
	}
	_, available := memory()
	if available == 0 {
		return "Waiting for memory measurements."
	}
	need := uint64(2560)
	if provider == "deepseek" {
		need = 2048
	}
	if available < need*mib {
		return fmt.Sprintf("Waiting for %d MiB of available memory.", need)
	}
	average := loadAverage()
	if average == nil {
		return "Waiting for CPU measurements."
	}
	if *average >= float64(runtime.NumCPU()) {
		return "Waiting for CPU load to fall."
	}
	return ""
}

func memory() (uint64, uint64) {
	var total, available uint64
	info, err := os.ReadFile("/proc/meminfo")
	if err != nil {
		return 0, 0
	}
	for _, line := range strings.Split(string(info), "\n") {
		if strings.HasPrefix(line, "MemTotal:") {
			fmt.Sscanf(line, "MemTotal: %d", &total)
		}
		if strings.HasPrefix(line, "MemAvailable:") {
			fmt.Sscanf(line, "MemAvailable: %d", &available)
		}
	}
	return total * 1024, available * 1024
}
func loadAverage() *float64 {
	load, err := os.ReadFile("/proc/loadavg")
	if err != nil {
		return nil
	}
	var average float64
	if _, err = fmt.Sscan(string(load), &average); err != nil {
		return nil
	}
	return &average
}
