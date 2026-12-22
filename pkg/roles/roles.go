// Package roles provides a list of roles and a function to read a role file.
package roles

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
)

// List returns a list of role files (markdown, absolute paths).
//
// Searches: ./roles/, ./.roles/, ~/.config/orchard/roles/
func List() []string {
	var matches []string
	wd, _ := os.Getwd()
	if wd == "" {
		wd = "."
	}
	oroles := filepath.Join(getOrchardDir(), "roles") // ~/.config/orchard/roles/*.md
	for _, dir := range []string{filepath.Join(wd, "roles"), filepath.Join(wd, ".roles"), oroles} {
		m, _ := filepath.Glob(filepath.Join(dir, "*"))
		matches = append(matches, m...)
	}
	// filter out directories, keep only files
	var files []string
	for _, m := range matches {
		if strings.HasSuffix(m, ".md") {
			if filepath.Base(m) == "README.md" {
				continue
			}
			info, err := os.Stat(m)
			if err == nil && info.Mode().IsRegular() {
				files = append(files, m)
			}
		}
	}
	return slices.Compact(files)
}

func getOrchardDir() string {
	x := os.Getenv("XD" + "G_CONFIG_HOME")
	if x == "" {
		x = os.Getenv("HOME")
		if x != "" {
			x = filepath.Join(x, ".config")
		}
	}
	if x == "" {
		return ""
	}
	return filepath.Join(x, "orchard")
}

// FindRole based on filename
func FindRole(name string, list []string) string {
	if filepath.Base(name) != name { // name should be a word
		return name
	}
	if !strings.HasSuffix(name, "md") {
		name += ".md"
	}
	for _, path := range list {
		if filepath.Base(path) == name {
			return path
		}
	}
	return ""
}

func ReadRole(s string) (string, error) {
	if s == "" {
		return "", nil
	}
	s = FindRole(s, List()) // TODO: List could be cached
	if _, err := os.Stat(s); err != nil {
		return "", err
	}
	b, err := os.ReadFile(s)
	if err != nil {
		return "", err
	}
	s = string(b)
	// TODO: templateData
	return s, nil
}
