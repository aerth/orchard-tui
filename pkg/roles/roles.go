package roles

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

func List() []string {
	var matches []string
	oroles := filepath.Join(getOrchardDir(), "roles")
	for _, dir := range []string{"roles", ".roles", oroles} {
		m, _ := filepath.Glob(filepath.Join(dir, "*"))
		matches = append(matches, m...)
	}
	// filter out directories, keep only files
	var files []string
	for _, m := range matches {
		if !strings.HasSuffix(m, string(filepath.Separator)) {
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

func ReadRole(s string) (string, error) {
	if s == "" {
		return "", nil
	}
	if !strings.Contains(s, "/") {
		// bare role name: try local roles/ dir, then the orchard config dir
		for _, dir := range []string{filepath.Join("roles", s), filepath.Join(getOrchardDir(), "roles", s)} {
			matches, err := filepath.Glob(dir + "*")
			if err == nil && len(matches) == 1 {
				s = matches[0]
				break
			}
		}
	}
	if !strings.HasSuffix(s, "*") && !strings.HasSuffix(s, ".md") {
		s += "*"
	}
	matches, err := filepath.Glob(s)
	if err != nil {
		return "", err
	}
	if len(matches) != 1 {
		return "", fmt.Errorf("found %d matches", len(matches))
	}
	b, err := os.ReadFile(matches[0])
	if err != nil {
		return "", err
	}
	s = string(b)

	// TODO: templateData

	return s, nil
}
