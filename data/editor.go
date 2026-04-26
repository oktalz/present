package data

import (
	"os"
	"path/filepath"
	"sort"
	"strings"
)

type SlideFile struct {
	Name    string `json:"name"`
	Content string `json:"content,omitempty"`
}

func ListSlideFiles() ([]SlideFile, error) {
	files, err := os.ReadDir(".")
	if err != nil {
		return nil, err
	}

	var result []SlideFile
	for _, file := range files {
		if !file.IsDir() && (strings.HasSuffix(file.Name(), ".slide") || strings.HasSuffix(file.Name(), ".present")) {
			result = append(result, SlideFile{Name: file.Name()})
		}
	}
	sort.Slice(result, func(i, j int) bool {
		return result[i].Name < result[j].Name
	})
	return result, nil
}

func ReadSlideFile(name string) (string, error) {
	clean := filepath.Clean(name)
	if strings.Contains(clean, "/") || strings.Contains(clean, "\\") {
		return "", os.ErrPermission
	}
	content, err := os.ReadFile(clean)
	if err != nil {
		return "", err
	}
	return string(content), nil
}

func WriteSlideFile(name string, content string) error {
	clean := filepath.Clean(name)
	if strings.Contains(clean, "/") || strings.Contains(clean, "\\") {
		return os.ErrPermission
	}
	if !strings.HasSuffix(clean, ".slide") && !strings.HasSuffix(clean, ".present") {
		return os.ErrPermission
	}
	return os.WriteFile(clean, []byte(content), 0o644)
}
