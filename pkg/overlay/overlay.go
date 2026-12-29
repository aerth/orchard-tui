// Package overlay provides a small primitive for rendering transient hint
// boxes (slash-command completion, future path/mention hints) between the
// chat viewport and the textarea. The model owns all logic; Overlay only
// renders.
package overlay

import "strings"

// Overlay is a transient hint box. Inactive overlays render nothing and
// have Height 0, so callers can concatenate unconditionally.
type Overlay struct {
	Lines []string // rendered lines, already styled
}

// View returns the rendered overlay box, or "" when inactive.
func (o Overlay) View() string {
	if !o.Active() {
		return ""
	}
	var b strings.Builder
	for i, l := range o.Lines {
		if i > 0 {
			b.WriteByte('\n')
		}
		b.WriteString(l)
	}
	return b.String()
}

// Height returns the number of terminal rows the overlay occupies, 0 when
// inactive. Callers use this to shrink the viewport in resizer and to
// offset the textarea cursor in the view.
func (o Overlay) Height() int {
	if !o.Active() {
		return 0
	}
	return len(o.Lines)
}

// Active reports whether the overlay has any lines to show.
func (o Overlay) Active() bool { return len(o.Lines) > 0 }
