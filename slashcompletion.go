package main

import (
	"strings"

	"github.com/aerth/orchard-tui/pkg/overlay"
)

// slashCompletion holds live slash-command completion state for the model.
// candidates is recomputed on every keystroke (see updateSlashOverlay);
// idx tracks the highlighted entry for tab cycling.
type slashCompletion struct {
	candidates []string
	idx        int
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
		line := "/" + c
		if i == sc.idx {
			line = "▸ " + line // highlight selected
		} else {
			line = "  " + line
		}
		lines = append(lines, line)
	}
	return overlay.Overlay{Lines: lines}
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
	m.slash = slashCompletion{candidates: slashCandidates(prefix)}
}