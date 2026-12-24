package skillfinder

import (
	"bytes"
	"context"
	"fmt"
	"io/fs"
	"log/slog"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"unicode"
)

type SkillManager struct {
	Dirs [][2]string // name path
}

func (s SkillManager) Resolve(ctx context.Context, name string) string {
	for _, v := range s.Dirs {
		if v[0] == name {
			return v[1]
		}
	}
	return ""
}

func (s SkillManager) SkillToolExec(ctx context.Context, args map[string]any) (any, error) {
	name, _ := args["name"].(string)
	if name == "" {
		return "Missing skill 'name' argument.", nil
	}
	path := s.Resolve(ctx, name)
	if path == "" {
		return fmt.Sprintf("Unknown skill named %q", name), nil
	}
	// name  = "hf-cli" => .agents/skills/hf-cli/SKILL.md
	b, err := os.ReadFile(path)
	if err != nil {
		return fmt.Sprintf("Error reading skill file: %v", err), nil
	}
	return string(b), nil
}

func LoadSkill(skills ...[2]string) string {
	var str strings.Builder
	for _, v := range skills {
		name := v[0]
		path := v[1]
		b, err := os.ReadFile(path)
		if err != nil {
			slog.Error("loading skill", "err", err, "name", name, "path", path)
			continue
		}
		str.Write(bytes.TrimRightFunc(b, unicode.IsSpace))
		str.WriteByte('\n')
	}
	return str.String()
}

// FindSkills returns name=>full-path combos
func FindSkills(hint ...string) [][2]string {
	if len(hint) == 0 {
		hint = []string{
			".skills",
			"skills",
			"${HOME}/.config/orchard/skills", // TODO: other dir, use orchardenv for outsideworld directory
			"${HOME}/.agents/skills",
			"${SKILLS_DIR}",
		}
	}
	hint = slices.DeleteFunc(hint, func(dir string) bool {
		dir = os.ExpandEnv(dir)
		st, err := os.Stat(dir)
		if err != nil || !st.IsDir() {
			return true
		}
		return false
	})
	var a [][2]string
	for _, dir := range hint {
		oerr := filepath.WalkDir(os.ExpandEnv(dir), func(path string, d fs.DirEntry, err error) error {
			if err != nil {
				return fmt.Errorf("walk: %w", err)
			}
			info, err := d.Info()
			if err != nil {
				return err
			}
			// func(path string, info fs.FileInfo, incomerr error) error {
			if info != nil && info.Mode()&os.ModeSymlink != 0 {
				realInfo, err := os.Stat(path)
				if err != nil {
					return err
				}
				info = realInfo
				fmt.Println("found symlink", "path", info)
			}
			st, err := os.Lstat(path)
			if err != nil {
				return err
			}
			if info != nil && st.IsDir() {
				if strings.HasPrefix(filepath.Base(path), ".") {
					return filepath.SkipDir
				}
				return nil
			}

			if !strings.HasSuffix(filepath.Base(path), ".md") {
				return nil
			}
			if strings.HasPrefix(filepath.Base(path), ".") {
				return nil
			}
			name := filepath.Base(filepath.Dir(path))
			a = append(a, [2]string{name, path})
			return nil
		})
		if oerr != nil {
			slog.Error("walk dir", "err", oerr)
			continue
		}
	}
	return a
}
