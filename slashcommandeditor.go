package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	tea "charm.land/bubbletea/v2"
)

// editorCmd is the tea.Cmd returned by the /editor slash command. It blocks
// on the spawned $EDITOR process; when it exits, the temp file contents are
// read back and the caller decides how to place them in the textarea.
func editorCmd(m *model, editor string) tea.Cmd {
	return func() tea.Msg {
		// Seed the temp file with the current textarea draft so the user
		// edits what they already typed instead of starting empty.
		draft := m.textarea.Value()
		f, err := os.CreateTemp("", "orchard-editor-*.md")
		if err != nil {
			return m.WithError(err)
		}
		name := f.Name()
		if _, err := f.WriteString(draft); err != nil {
			_ = f.Close()
			_ = os.Remove(name)
			return m.WithError(err)
		}
		if err := f.Close(); err != nil {
			_ = os.Remove(name)
			return m.WithError(err)
		}
		cmd := exec.Command(editor, name)
		cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, os.Stdout, os.Stderr
		runErr := cmd.Run()
		contents, readErr := os.ReadFile(name)
		_ = os.Remove(name)
		if runErr != nil {
			return m.WithError(fmt.Errorf("%s exited: %w", editor, runErr))
		}
		if readErr != nil {
			return m.WithError(readErr)
		}
		return editorMsg(strings.TrimSuffix(string(contents), "\n"))
	}
}

// editorMsg is delivered when $EDITOR exits; [model.Update] places its
// contents into the textarea.
type editorMsg string

func (m *model) UpdateEditor() (model, tea.Cmd) {
	editor := os.Getenv("EDITOR")
	if editor == "" {
		if h, err := os.UserHomeDir(); err == nil {
			editor = filepath.Join(h, ".config", "orchard-tui", "editor.txt")
		}
	}
	if editor == "" {
		return m.WithError(fmt.Errorf("$EDITOR is not set")), nil
	}
	return *m, editorCmd(m, editor)
}