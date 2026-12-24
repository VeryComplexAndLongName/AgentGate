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
	info, err := os.ReadFile("/proc/meminfo")
	if err != nil {
		return "Waiting for memory measurements."
	}
	available := int64(0)
	for _, line := range strings.Split(string(info), "\n") {
		if strings.HasPrefix(line, "MemAvailable:") {
			fmt.Sscanf(line, "MemAvailable: %d", &available)
			break
		}
	}
	need := int64(2560)
	if provider == "deepseek" {
		need = 2048
	}
	if available < need*1024 {
		return fmt.Sprintf("Waiting for %d MiB of available memory.", need)
	}
	load, err := os.ReadFile("/proc/loadavg")
	var average float64
	if err != nil {
		return "Waiting for CPU measurements."
	}
	if _, err = fmt.Sscan(string(load), &average); err != nil {
		return "Waiting for CPU measurements."
	}
	if average >= float64(runtime.NumCPU()) {
		return "Waiting for CPU load to fall."
	}
	return ""
}
