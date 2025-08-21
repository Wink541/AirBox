package path

import (
	"AirBox/pkg/env"
	"os"
	"path/filepath"
)

func Parse(path string) (string, string, bool) {
	s, err := os.Stat(path)
	if err != nil {
		return env.GetSystem32(), env.GetCmd(), false
	}

	if s.IsDir() {
		return path, "", true
	}

	dir, file := filepath.Split(path)
	return dir, file, true
}

func IsAbs(path string) bool {
	return filepath.IsAbs(path)
}

func WalkFile(dir string) []string {
	var files []string
	err := filepath.Walk(dir, func(path string, info os.FileInfo, err error) error {
		if info.IsDir() {
			return nil
		}
		files = append(files, path)
		return nil
	})
	if err != nil {
		return nil
	}
	return files
}
