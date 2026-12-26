package main

import (
	"fmt"
	"os"
	"os/exec"
	"strings"

	tea "charm.land/bubbletea/v2"
)

// editorMsg is delivered when $EDITOR exits; [model.Update] places its
// contents into the textarea.
type editorMsg string

// editorFinishedMsg carries the editor result or error.
type editorFinishedMsg struct {
	contents string
	err      error
}

func (m *model) UpdateEditor() (model, tea.Cmd) {
	editor := os.Getenv("EDITOR")
	if editor == "" {
		editor = "vi"
	}
	// Seed the temp file with the current draft.
	draft := m.textarea.Value()
	f, err := os.CreateTemp("", "orchard-editor-*.md")
	if err != nil {
		return m.WithError(err), nil
	}
	name := f.Name()
	if _, err := f.WriteString(draft); err != nil {
		_ = f.Close()
		_ = os.Remove(name)
		return m.WithError(err), nil
	}
	if err := f.Close(); err != nil {
		_ = os.Remove(name)
		return m.WithError(err), nil
	}
	cmd := exec.Command(editor, name)
	cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, os.Stdout, os.Stderr
	// Use tea.ExecProcess to suspend TUI, run editor, then resume.
	return *m, tea.ExecProcess(cmd, func(err error) tea.Msg {
		contents, readErr := os.ReadFile(name)
		_ = os.Remove(name)
		if err != nil {
			return editorFinishedMsg{err: fmt.Errorf("%s exited: %w", editor, err)}
		}
		if readErr != nil {
			return editorFinishedMsg{err: readErr}
		}
		return editorFinishedMsg{contents: strings.TrimSuffix(string(contents), "\n")}
	})
}
