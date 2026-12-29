package main

import (
	"strings"

	"charm.land/lipgloss/v2"
	"github.com/aerth/orchard-tui/pkg/overlay"
)

// dimmed styles completion popup lines in a muted color so the list is
// readable without drawing attention away from the conversation.
var dimmed = lipgloss.NewStyle().Foreground(lipgloss.Color("8")) // bright black (gray)

// slashCompletion holds live slash-command completion state for the model.
// candidates is recomputed on every keystroke (see updateSlashOverlay);
// idx tracks the highlighted entry for tab cycling.
type slashCompletion struct {
	candidates []string
	idx        int
	typed      string // textarea value when candidates were computed
	last       string // typed value at last tab press; differs means fresh input
}

// overlay returns an [overlay.Overlay] listing candidates, with the
// highlighted entry marked. Empty when there are no candidates or when
// only one candidate that exactly equals the typed prefix.
func (sc slashCompletion) overlay(typed string) overlay.Overlay {
	if len(sc.candidates) == 0 || (len(sc.candidates) == 1 && sc.candidates[0] == strings.TrimPrefix(typed, "/")) {
		return overlay.Overlay{}
	}
	var lines []string
	for i, c := range sc.candidates {
		mark := "  "
		if i == sc.idx {
			mark = "▸ " // selected entry
		}
		line := mark + "/" + c
		if d := slashCommandDesc(c); d != "" {
			// align descriptions two spaces past the widest command name
			width := 0
			for _, cc := range sc.candidates {
				if len(cc) > width {
					width = len(cc)
				}
			}
			line += strings.Repeat(" ", width-len(c)+2) + dimmed.Render(d)
		}
		lines = append(lines, dimmed.Render(line))
	}
	return overlay.Overlay{Lines: lines}
}

// cycle returns the next completion for the typed prefix. The first tab
// completes to the first candidate strictly longer than what was typed
// ("/writ" -> "write"); further tabs cycle through all candidates.
func (sc *slashCompletion) cycle() string {
	if len(sc.candidates) == 0 {
		return ""
	}
	typed := strings.TrimPrefix(sc.typed, "/")
	if sc.last != typed {
		// fresh keystroke: complete to first candidate strictly longer
		// than what was typed, else first match
		sc.typed = typed
		sc.last = typed
		for i, c := range sc.candidates {
			if strings.HasPrefix(c, typed) && len(c) > len(typed) {
				sc.idx = i
				return c
			}
		}
		sc.idx = 0
		return sc.candidates[0]
	}
	// repeated tab: cycle through all candidates
	sc.idx = (sc.idx + 1) % len(sc.candidates)
	return sc.candidates[sc.idx]
}

// update recomputes candidates from the current textarea value. It is
// called on every keystroke so the popup filters live.
func (m *model) updateSlashOverlay() {
	val := m.textarea.Value()
	if !strings.HasPrefix(val, "/") || strings.ContainsAny(val, " \n") {
		m.slash = slashCompletion{}
		return
	}
	prefix := strings.TrimPrefix(val, "/")
	m.slash = slashCompletion{candidates: slashCandidates(prefix), typed: val}
}
