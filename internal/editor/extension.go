package editor

import (
	"embed"
	"os"
	"path/filepath"
)

//go:embed extension/*
var extension embed.FS

func installExtension() error {
	path := "/home/extensions/agentgate.chat-1.0.0"
	if err := os.MkdirAll(path, 0700); err != nil {
		return err
	}
	files, err := extension.ReadDir("extension")
	if err != nil {
		return err
	}
	for _, f := range files {
		data, err := extension.ReadFile("extension/" + f.Name())
		if err != nil {
			return err
		}
		if err = os.WriteFile(filepath.Join(path, f.Name()), data, 0600); err != nil {
			return err
		}
	}
	return nil
}
