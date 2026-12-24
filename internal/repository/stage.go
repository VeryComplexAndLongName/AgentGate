package repository

import (
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"unicode/utf8"
)

// A Stage is an internal message between the catalog and its Git worker.
type Stage struct {
	Kind, Change, Base, Head string
	Paths                    []string
	Edits                    []Edit
}
type Edit struct {
	Path   string  `json:"path"`
	Before *string `json:"before"`
	After  *string `json:"after"`
}
type Preview struct {
	Stage   string `json:"stage"`
	Change  string `json:"change"`
	Edits   []Edit `json:"edits"`
	Applied bool   `json:"applied"`
}

const maxStageBytes = 2 << 20
const maxStageFiles = 1000

var badStage = errors.New("Check the selected files, change and project size. Only ordinary text files are supported.")

func stageFile(path string) bool {
	if !fs.ValidPath(path) || path == "." || strings.ContainsAny(path, "\\:\x00\r\n") || len(path) > 240 {
		return false
	}
	for _, part := range strings.Split(path, "/") {
		if strings.HasPrefix(part, ".") || part == "node_modules" || part == "vendor" || part == "dist" || part == "openspec" {
			return false
		}
	}
	switch strings.ToLower(filepath.Ext(path)) {
	case ".md", ".txt", ".go", ".ts", ".tsx", ".js", ".jsx", ".mjs", ".css", ".html", ".py", ".rs", ".java", ".cs", ".vue", ".sql", ".rb", ".c", ".h", ".cpp", ".kt", ".swift":
		return true
	}
	return false
}

func (s Stage) allows(path string) bool {
	prefix := "openspec/changes/" + s.Change + "/"
	switch s.Kind {
	case "propose", "plan":
		name, ok := strings.CutPrefix(path, prefix)
		if !ok {
			return false
		}
		if name == "proposal.md" || name == "design.md" || name == "tasks.md" {
			return true
		}
		parts := strings.Split(name, "/")
		return len(parts) == 3 && parts[0] == "specs" && ValidName(parts[1]) && parts[2] == "spec.md"
	case "apply":
		return stageFile(path) && slices.Contains(s.Paths, path)
	case "verify":
		return path == prefix+"tasks.md"
	case "archive":
		return strings.HasPrefix(path, prefix) || strings.HasPrefix(path, "openspec/specs/") || strings.HasPrefix(path, "openspec/changes/archive/") && strings.Contains(path, "-"+s.Change+"/")
	}
	return false
}

// goPackage identifies the single package selected for automatic tests.
func (s Stage) goPackage() (string, error) {
	var pkg string
	for _, name := range s.Paths {
		if s.Kind != "verify" || !strings.HasSuffix(name, ".go") {
			continue
		}
		dir := filepath.ToSlash(filepath.Dir(name))
		if pkg != "" && pkg != dir {
			return "", errors.New("Verify one Go package at a time.")
		}
		pkg = dir
	}
	return pkg, nil
}

// Include test inputs in the approval digest without sending them to the agent.
func (s Stage) snapshot(dir string) (map[string]string, error) {
	if !ValidName(s.Change) || s.Change == "archive" || len(s.Paths) > 12 {
		return nil, badStage
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		return nil, badStage
	}
	defer root.Close()
	if info, err := root.Lstat("openspec"); err != nil || !info.IsDir() {
		return nil, badStage
	}
	files := map[string]string{}
	remaining := int64(maxStageBytes)
	read := func(name string) error {
		info, err := root.Lstat(name)
		if err != nil || !info.Mode().IsRegular() || info.Size() > remaining || len(files) >= maxStageFiles {
			return badStage
		}
		f, err := root.Open(name)
		if err != nil {
			return badStage
		}
		defer f.Close()
		data, err := io.ReadAll(io.LimitReader(f, remaining+1))
		if err != nil || int64(len(data)) > remaining || !utf8.Valid(data) || strings.ContainsRune(string(data), 0) {
			return badStage
		}
		remaining -= int64(len(data))
		files[name] = string(data)
		return nil
	}
	err = fs.WalkDir(root.FS(), "openspec", func(name string, d fs.DirEntry, err error) error {
		if err != nil || d.Type()&os.ModeSymlink != 0 {
			return badStage
		}
		if d.IsDir() {
			return nil
		}
		return read(name)
	})
	if err != nil {
		return nil, badStage
	}
	for _, name := range s.Paths {
		if !stageFile(name) {
			return nil, badStage
		}
		parent := filepath.Dir(name)
		for parent != "." {
			info, err := root.Lstat(parent)
			if err != nil || !info.IsDir() {
				return nil, badStage
			}
			parent = filepath.Dir(parent)
		}
		if _, err := root.Lstat(name); os.IsNotExist(err) {
			continue
		}
		if err := read(name); err != nil {
			return nil, err
		}
	}
	pkg, err := s.goPackage()
	if err != nil || pkg == "" {
		return files, err
	}
	for _, name := range []string{"go.mod", "go.sum"} {
		if _, err := root.Lstat(name); name == "go.sum" && os.IsNotExist(err) {
			continue
		}
		if read(name) != nil {
			return nil, errors.New("Verify requires a readable root Go module and ordinary module files.")
		}
	}
	directory, err := root.Open(pkg)
	if err != nil {
		return nil, badStage
	}
	defer directory.Close()
	entries, err := directory.ReadDir(maxStageFiles + 1)
	if err != nil || len(entries) > maxStageFiles {
		return nil, badStage
	}
	for _, entry := range entries {
		if !strings.HasSuffix(entry.Name(), ".go") || strings.HasPrefix(entry.Name(), "_") || strings.HasPrefix(entry.Name(), ".") {
			continue
		}
		name := filepath.ToSlash(filepath.Join(pkg, entry.Name()))
		if _, present := files[name]; !present && (!stageFile(name) || read(name) != nil) {
			return nil, badStage
		}
	}
	for _, name := range s.Paths {
		if _, ok := files[name]; !ok {
			return nil, errors.New("Verify requires existing project files.")
		}
	}
	return files, nil
}

func stageHash(files map[string]string) string {
	data, _ := json.Marshal(files)
	return fmt.Sprintf("%x", sha256.Sum256(data))
}

func (s Stage) changes(before, after map[string]string) ([]Edit, error) {
	var edits []Edit
	for path, old := range before {
		value, ok := after[path]
		if ok && value == old {
			continue
		}
		edit := Edit{Path: path, Before: &old}
		if ok {
			edit.After = &value
		}
		edits = append(edits, edit)
	}
	for path, value := range after {
		if _, ok := before[path]; !ok {
			edits = append(edits, Edit{Path: path, After: &value})
		}
	}
	slices.SortFunc(edits, func(a, b Edit) int { return strings.Compare(a.Path, b.Path) })
	size := 0
	for _, e := range edits {
		if !fs.ValidPath(e.Path) || strings.ContainsAny(e.Path, "\\:") || !s.allows(e.Path) || (e.After == nil && s.Kind != "archive") {
			return nil, badStage
		}
		if e.Before != nil {
			size += len(*e.Before)
		}
		if e.After != nil {
			size += len(*e.After)
		}
	}
	if len(edits) > 100 || size > 256<<10 {
		return nil, badStage
	}
	return edits, nil
}

func (g checkout) writeStage(op Operation) Result {
	s := op.Stage
	if s == nil || !op.Confirm || len(s.Edits) == 0 || s.Head != op.Head {
		return failure("Approve a staged preview first.")
	}
	before, err := s.snapshot(g.path)
	if err != nil || stageHash(before) != s.Base {
		return failure("The project changed. Run the stage again.")
	}
	after := map[string]string{}
	for k, v := range before {
		after[k] = v
	}
	for _, e := range s.Edits {
		if e.After == nil {
			delete(after, e.Path)
		} else {
			after[e.Path] = *e.After
		}
	}
	changes, err := s.changes(before, after)
	if err != nil || len(changes) != len(s.Edits) {
		return failure("Invalid stage preview.")
	}
	if err := installEdits(g.path, changes); err != nil {
		return failure(err.Error())
	}
	result := g.inspectProject()
	result.Notice = "Approved changes applied. Review the working tree in Git."
	return result
}
