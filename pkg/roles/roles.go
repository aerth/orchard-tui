package roles

import (
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

func List() []string {
	var matches []string
	oroles := filepath.Join(getOrchardDir(), "roles")
	for _, dir := range []string{"roles", ".roles", oroles} {
		matches = append(matches, globs(dir)...)
	}
	return slices.Compact(matches)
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

func globs(path string) []string {
	matches, err := filepath.Glob("roles/" + path + "*")
	if err != nil {
		slog.Error("path glob", "err", err)
	}
	return matches
}

func ReadRole(s string) (string, error) {
	if !strings.Contains(s, "/") {
		s = filepath.Join("roles", s)
	}
	if s == "" {
		return "", nil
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
