package repository

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// Prepare every replacement before publishing any. Keep the originals in a
// private directory until all renames succeed, including archive removals.
func installEdits(dir string, edits []Edit) error {
	root, err := os.OpenRoot(dir)
	if err != nil {
		return badStage
	}
	defer root.Close()
	tmp, err := os.MkdirTemp(dir, ".agentgate-stage-")
	if err != nil {
		return badStage
	}
	scratch := filepath.Base(tmp)
	keep := false
	defer func() {
		if !keep {
			os.RemoveAll(tmp)
		}
	}()
	var created []string
	var done int
	original := func(i int) string { return fmt.Sprintf("%s/old-%d", scratch, i) }
	replacement := func(i int) string { return fmt.Sprintf("%s/new-%d", scratch, i) }
	for i, e := range edits {
		if !filepath.IsLocal(e.Path) || strings.ContainsAny(e.Path, "\\:") {
			return badStage
		}
		mode := os.FileMode(0640)
		if e.Before != nil {
			info, err := root.Lstat(e.Path)
			if err != nil || !info.Mode().IsRegular() {
				return badStage
			}
			mode = info.Mode().Perm()
		}
		if e.After != nil {
			if err := root.WriteFile(replacement(i), []byte(*e.After), mode); err != nil {
				return badStage
			}
		}
	}
	rollback := func() error {
		for i := done - 1; i >= 0; i-- {
			e := edits[i]
			if e.After != nil {
				if err := root.Remove(e.Path); err != nil && !os.IsNotExist(err) {
					keep = true
				}
			}
			if e.Before != nil {
				if err := root.Rename(original(i), e.Path); err != nil {
					keep = true
				}
			}
		}
		for i := len(created) - 1; i >= 0; i-- {
			root.Remove(created[i])
		}
		if keep {
			return errors.New("Recovery needed. Inspect the preserved backups in " + scratch)
		}
		return errors.New("The checkout changed or a file could not be written. Review Git status.")
	}
	for i, e := range edits {
		parts := strings.Split(e.Path, "/")
		for j := 1; j < len(parts); j++ {
			parent := strings.Join(parts[:j], "/")
			info, err := root.Lstat(parent)
			if os.IsNotExist(err) {
				if err := root.Mkdir(parent, 0750); err != nil {
					return rollback()
				}
				created = append(created, parent)
			} else if err != nil || !info.IsDir() {
				return rollback()
			}
		}
		if e.Before != nil {
			data, err := root.ReadFile(e.Path)
			if err != nil || string(data) != *e.Before {
				return rollback()
			}
			if err := root.Rename(e.Path, original(i)); err != nil {
				return rollback()
			}
		} else if _, err := root.Lstat(e.Path); !os.IsNotExist(err) {
			return rollback()
		}
		done++
		if e.After != nil {
			if err := root.Rename(replacement(i), e.Path); err != nil {
				return rollback()
			}
		}
	}
	for _, e := range edits {
		if e.After == nil {
			for parent := filepath.Dir(e.Path); strings.HasPrefix(parent, "openspec/changes/"); parent = filepath.Dir(parent) {
				if err := root.Remove(parent); err != nil {
					break
				}
			}
		}
	}
	return nil
}
