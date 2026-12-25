package catalog

import (
	"net/http"
	"os"
	"runtime"
	"time"

	"github.com/VeryComplexAndLongName/AgentGate/internal/repository"
)

type resources struct {
	Platform  string          `json:"platform"`
	Arch      string          `json:"arch"`
	OS        string          `json:"os"`
	Cores     int             `json:"cores"`
	Load      *float64        `json:"load"`
	Memory    uint64          `json:"memory"`
	Available uint64          `json:"available"`
	Free      uint64          `json:"free"`
	Root      string          `json:"root"`
	RootOK    bool            `json:"rootOK"`
	Tools     map[string]bool `json:"tools"`
	Checked   int64           `json:"checked"`
}

func (s *chats) resources(w http.ResponseWriter, r *http.Request) {
	root := s.cfg.Root
	info, err := os.Stat(root)
	v := resources{Platform: runtime.GOOS, Arch: runtime.GOARCH, Cores: runtime.NumCPU(), Root: root, RootOK: err == nil && info.IsDir(), Checked: time.Now().UnixMilli(), Tools: repository.WorkbenchTools()}
	if info, err := os.Stat(s.cfg.Socket); err == nil && info.Mode()&os.ModeSocket != 0 {
		v.Tools["Codex"] = true
	}
	v.Tools["code-server"] = s.editorAvailable()
	measure(&v)
	respond(w, 200, v)
}
