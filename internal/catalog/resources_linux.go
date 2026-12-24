package catalog

import (
	"os"
	"strings"
	"syscall"
)

func measure(v *resources) {
	v.OS = readPlatform()
	if v.RootOK {
		var disk syscall.Statfs_t
		if syscall.Statfs(v.Root, &disk) == nil {
			v.Free = disk.Bavail * uint64(disk.Bsize)
		} else {
			v.RootOK = false
		}
	}
	v.Memory, v.Available = memory()
	v.Load = loadAverage()
}

func readPlatform() string {
	data, _ := os.ReadFile("/etc/os-release")
	for _, line := range strings.Split(string(data), "\n") {
		if strings.HasPrefix(line, "PRETTY_NAME=") {
			return strings.Trim(strings.TrimPrefix(line, "PRETTY_NAME="), "\"")
		}
	}
	return "Linux"
}
