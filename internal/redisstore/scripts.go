package redisstore

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
)

type scriptBundle struct {
	Name   string
	Source string
	SHA    string
	Loaded bool
}

func loadScriptSource(name string) (string, error) {
	_, currentFile, _, ok := runtime.Caller(0)
	if !ok {
		return "", fmt.Errorf("resolve script path: runtime caller unavailable")
	}
	root := filepath.Clean(filepath.Join(filepath.Dir(currentFile), "..", ".."))
	path := filepath.Join(root, "scripts", "redis", fmt.Sprintf("%s.lua", name))
	data, err := os.ReadFile(path)
	if err != nil {
		return "", fmt.Errorf("read script %s: %w", name, err)
	}
	return string(data), nil
}
