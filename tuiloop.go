package main

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"slices"
	"strings"
	"time"
	"uuid"

	"charm.land/bubbles/v2/cursor"
	"charm.land/bubbles/v2/textarea"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/aerth/mostly/mllm"
	"github.com/aerth/orchard-tui/pkg/tuilite"
	"github.com/aerth/orchard-tui/pkg/uistream"
	"github.com/aerth/orchard/pkg/visions"
	"github.com/atotto/clipboard"
)

// View see [model.Update] [model.Init]
func (m model) View() tea.View {
	return m.viewPage()
}

// this ptr is a copy in [model.View] used by [model.viewPage]
func (m *model) viewPage1() tea.View {
	t1 := time.Now()
	defer func() {
		if d := time.Since(t1); d > time.Millisecond*10 {
			slog.Warn("view is slow", "d", d.String(), "latest", fmt.Sprintf("%T", m.latestUpdate))
		}
	}()
	//m.viewport.SoftWrap = true
	//m.viewport.FillHeight = false
	//slog.Info("viewport", "size", len(viewportView))
	var v tea.View
	v.AltScreen = altScreen
	v.WindowTitle = "Orchard AI"
	v.MouseMode = tea.MouseModeCellMotion
	viewportView := m.viewportView
	if false {
		v.Content = fmt.Sprintf("wow: %d != %d", lipgloss.Height(viewportView), lipgloss.Height(strings.Join(m.messages, "\n")))
		return v
	}
	switch m.page {
	default: // see [model.gotoPage2]
		v.Content = viewportView + "\n Page:" + pages[m.page] + " - Press ctrl+1 to return to chat"
		v.Cursor = nil
	case 0, 1:
		if m.Size.Height == 0 {
			v.Content = viewportView
		} else {
			if len(m.messages) != len(m.convo) {
				panic("oops")
			}
			rr := m.rr // updated in [model.Update] every [tuilite.TickMsg] in [model.regenRR]
			ov := m.slash.overlay(m.textarea.Value())
			v.Content = viewportView + "\n" + rr + "\n" + ov.View() + m.textarea.View()
			c := m.textarea.Cursor()
			if c != nil {
				c.Y += lipgloss.Height(viewportView) + ov.Height()
				if rr != "" {
					c.Y += 1
				}
			}
			v.Cursor = c
		}
	}
	return v
}

// Update calls [RealUpdate] which returns typed 'model'
// see also: [model.View] and [model.Init]
func (m model) Update(msgIn tea.Msg) (tea.Model, tea.Cmd) {
	m, cmd := m.RealUpdate(msgIn) // copies new m
	if x := m.nextCmd; x != nil {
		cmd = tea.Batch(x, cmd)
		m.nextCmd = nil
	}
	return m, cmd
}

// RealUpdate (pointer method) returns typed 'model'
//
// (essentially a compile-time check to prevent returning model pointer)
func (m *model) RealUpdate(msgIn tea.Msg) (model, tea.Cmd) {
	m.latestUpdate = msgIn
	t1 := time.Now()
	t2 := time.Now() // set below
	typ := fmt.Sprintf("%T", msgIn)
	defer func() {
		if d := time.Since(t1); d > time.Second/2 {
			slog.Warn("slow render", "d", d.String(), "typ", typ, "d2", time.Since(t2).String())
		}
	}()

	if isdebugging && typ != "tuilite.TickMsg" && typ != "tea.PasteMsg" {
		slog.Info("ui event", "ev", msgIn, "typ", typ)
	}
	if k, ok := msgIn.(tea.KeyPressMsg); ok && k.String() == "ctrl+q" {
		return *m, tea.Quit
	}
	if m.page == 5 {
		return m.updatePage(msgIn)
	}
	switch {
	case strings.HasPrefix(typ, "cursor.blink"): // HACK: why is this unexported
		// Cursor-blink messages from the textarea only repaint the
		// status line (which blinks while a stream is active). They
		// must NOT touch isblinking or force a viewport repaint, or
		// terminal text selection breaks.
		return *m, m.regenRR
	}
	switch msg := msgIn.(type) {
	case tea.KeyPressMsg: // keybinds
		key := msg.String()
		if len(key) == 1 || key == "backspace" {
			h1 := m.textarea.Height()
			var cmd tea.Cmd
			m.textarea, cmd = m.textarea.Update(msg)
			if m.textarea.Height() != h1 {
				m.Size.Dirty = true // faster than resizing in this frame
			}
			return *m, cmd
		}
	case tea.FocusMsg:
		slog.Info("focused")
		return *m, nil
	case tea.BlurMsg:
		slog.Info("blurred")
		return *m, nil
	case NewRR:
		m.rr = string(msg)
		return *m, nil
	case tea.MouseWheelMsg: // scroll mouse
		if msg.String() != "wheeldown" {
			m.Stickybottom = false
			//	} else {
		} else {
			m.Stickybottom = m.Stickybottom || m.viewport.AtBottom()
		}
		_, cmd := m.UpdateViewport(msg, msg.String())
		if msg.String() == "wheeldown" {
			m.Stickybottom = m.Stickybottom || m.viewport.AtBottom()
		}
		if m.Stickybottom {
			m.viewport.GotoBottom()
		}
		//	slog.Info("mouse", "m", msg.Button, "k", msg.String(), "sticky", m.Stickybottom, "atbot", m.viewport.AtBottom())
		return *m, cmd
	case tea.MouseClickMsg: // click to fold/unfold messages
		return m.toggleFoldAt(msg.X, msg.Y)
	case struct{}: // re-render full
		slog.Warn("rerender request from elsewhere")
		m.renderConvo(true, "rerender full request")
		return m.UpdateBoth()
	}
	t2 = time.Now()
	switch msg := msgIn.(type) {
	default:
		if false {
			if !strings.HasPrefix(typ, "tea.") && !strings.HasPrefix(typ, "cursor.") && !strings.HasPrefix(typ, "uv.") {
				slog.Error("received unhandled event", "ev", msg, "typ", typ)
			} else {
				slog.Debug("received unhandled event", "ev", msg, "typ", typ)
			}
		}
		return m.UpdateViewport(msg, "")
	case tea.KeyboardEnhancementsMsg:
		// skip log
		return *m, nil
	case tuilite.TickMsg:
		if !m.textarea.Focused() {
			m.isblinking = !m.isblinking // for [model.View] to blink things
		} else {
			m.isblinking = false
		}
		if m.Size.Dirty && m.Size.Height != 0 {
			m.resizer(true)
			m.Size.At = time.Now()
			m.Size.Dirty = false
			//		slog.Info("found resize")
		}
		m.recentroles = m.convo[m.startAt:].Roles()
		// Only schedule another tick when something can actually
		// change: a pending resize or an active stream. Idle ticks
		// rewrite the screen (mkview) and fight the terminal's
		// native text selection.
		cmds := []tea.Cmd{m.regenRR}
		if m.Size.Dirty || global.isRunning.Load() > 0 {
			cmds = append(cmds, msg.Do)
		}
		return *m, tea.Batch(cmds...)
	case tea.CursorColorMsg:
		st := m.textarea.Styles()
		st.Cursor.Color = msg.Color
		m.textarea.SetStyles(st)
		return *m, nil
	case tea.ForegroundColorMsg:
		return *m, nil // TODO: color
	case tea.BackgroundColorMsg:
		m.hasDarkBG = msg.IsDark()
		if m.Size.Width != 0 {
			m.renderer.SetDarkBG(m.hasDarkBG)
		}
		slog.Info("background color discovered", "color", msg.String(), "dark", m.hasDarkBG)
		switch m.hasDarkBG {
		case false:
			m.textarea.SetStyles(DefaultLightStyles())
		default:
			m.textarea.SetStyles(DefaultDarkStyles())
		}
		if global.isRunning.Load() == 0 {
			m.textarea.Focus()
		} else {
			slog.Warn("it exists")
		}
		return m.UpdateBoth()
	case cursor.BlinkMsg:
		return m.UpdateTextarea(msg)
	case tea.EnvMsg, tea.ModeReportMsg:
		// Textarea should also process cursor blinks.
		return m.UpdateTextarea(msg)
	case UnBlur:
		m.textarea.Focus()
		m.textarea.Placeholder = pl1
		m.isblinking = false
		return m.UpdateTextarea(msg)
	case SystemMessageUpdate:
		m.mostRecentSystemPrompt = string(msg)
		return *m, nil
	case CompressedConvo:
		newconvo := msg.M.WithoutAux() // remove aux too
		slog.Warn("received a compressed convo", "current_size", len(m.convo), "size", len(newconvo), "top", mllm.ChatMessages(newconvo).Top())

		m.startAt = 0
		m.convo = newconvo
		m.messages = make([]string, len(newconvo), 10000)
		m.latestRenderedIndex = 0
		m.WithTextMessage("Compressed.")
		m.renderConvo(true, "update compressed convo")
		wd, err := os.Getwd()
		if err != nil {
			wd = "???"
		}
		return *m, newInitMessage(m.ocfg.E, wd, m.ocfg.Think, len(m.convo))
	case os.Signal:
		slog.Info("signal received:", "sig", msg)
		global.cancelGen(fmt.Errorf("received signal: %s", msg.String()))
		return *m, nil
	case mllm.ChatResponse: // for debug page
		m.mostRecentResponse = &msg
		return *m, nil
	case mllm.ChatRequest: // for debug page
		m.mostRecentRequest = &msg
		return *m, nil
	case warning:
		return m.WithTextMessage(string(msg)), nil
	case editorMsg:
		m.textarea.SetValue(string(msg))
		nm, c := m.UpdateBoth()
		return nm, c
	case editorFinishedMsg:
		if msg.err != nil {
			return m.WithError(msg.err), nil
		}
		m.textarea.SetValue(msg.contents)
		nm, c := m.UpdateBoth()
		return nm, c
	case string:
		return m.WithTextMessage(msg), nil
	case error:
		if msg == nil {
			return *m, nil
		}
		errmsg := msg.Error()
		isImageError := strings.Contains(errmsg, "image") && strings.Contains(errmsg, "not supported")
		isImageError = isImageError || strings.Contains(errmsg, "multimodal")
		if isImageError {
			for i := range m.convo {
				m.convo[i].Images = nil
			}
		}
		// Detect context-size-exceeded errors and offer a hint.
		if strings.Contains(errmsg, "context size") || strings.Contains(errmsg, "exceed_context_size_error") {
			convoNoAux := m.convo.WithoutAux()
			convoSize := len(convoNoAux)
			halfSize := convoSize / 2
			if halfSize > 0 {
				errmsg = fmt.Sprintf("%s\n\nTry: /truncate %d (current convo: %d messages)", errmsg, halfSize, convoSize)
				msg = fmt.Errorf("%s", errmsg)
			}
		}
		return m.WithError(msg), nil
	case tea.PasteStartMsg:
		return *m, nil
	case tea.PasteMsg:
		if len(msg.Content) > 10000 {
			return m.WithError(fmt.Errorf("paste too large: %d", len(msg.Content))), nil
		}
		m.textarea.InsertString(msg.Content)
		return *m, nil
	case tea.PasteEndMsg:
		return m.UpdateTextarea(struct{}{})
	case uistream.NewAppendMessage: // toolouts, or blank assistant
		slog.Info("got append message", "role", msg.Role, "aux", msg.Aux != nil)
		m.appendConvoMessage(mllm.ChatMessage(msg), "")
		m.renderConvo(false, "append msg")
		return m.UpdateBoth()
	case uistream.Frag: // incoming assistant stream, fast
		//l := len(m.convo)
		m.isblinking = !m.isblinking // for [model.View]
		if msg.Done {
			m.isblinking = false
			m.textarea.Focus()
		}
		if msg.ID == uuid.Nil() {
			slog.Warn("nil message id found", "frag", msg)
		}
		at := m.convo.IndexOf(msg.ID)
		if at < 0 {
			slog.Error("frag convo", "convo", len(m.convo), "at", at, "want", msg.ID, "top", m.convo.Top().MessageID)
			return *m, nil
		}
		if msg.M.Usage != nil {
			slog.Info("found a usage in ui frag", "u", msg.M.Usage, "was_nil", m.convo[at].Usage != nil)
			m.convo[at].Usage = msg.M.Usage
		}
		if msg.M.Timings != nil {
			m.convo[at].Timings = msg.M.Timings
		}
		m.convo[at].CreatedAt = time.Now()

		if m.convo[at].IsBlank() || !msg.M.IsBlank() {
			m.convo[at] = msg.M //m.convo[at].Add(msg.M)
		}
		m.renderConvo(false, "ui frag")
		return m.UpdateBoth()
	case tea.WindowSizeMsg:
		m.Size.WindowSizeMsg = msg
		old := m.Size.WindowSizeMsg
		first := old.Width == 0 && old.Height == 0
		d := time.Since(m.Size.At)
		if first || d > time.Second/2 {
			m.Size.At = time.Now()
		}
		m.Size.Dirty = true
		// Kick the tick chain so a pending resize is handled even while
		// idle; the chain stops rescheduling once Size.Dirty is cleared.
		tick := tuilite.TickMsg{D: time.Millisecond * 600}
		return *m, tea.Batch(tick.Do, m.regenRR)
	case tea.MouseMotionMsg:
		// TODO: wtf
		return *m, nil
	case tea.KeyPressMsg: // keybinds
		key := msg.String()
		switch key {
		case "ctrl+right":
			m.page = min(m.page+1, 5)
			m.syncpage()
			return m.UpdateBoth()
		case "ctrl+left":
			m.page = max(0, m.page-1)
			if m.page < 1 {
				m.page = 4 // TODO: should be 5 when page 5 is completed
			}
			m.syncpage()
			return m.UpdateBoth()
		case "ctrl+1":
			m.page = 1
			m.syncpage()
			return m.UpdateBoth()
		case "ctrl+2":
			m.page = 2
			m.syncpage()
			return m.UpdateBoth()
		case "ctrl+3":
			m.page = 3
			m.syncpage()
			return m.UpdateBoth()
		case "ctrl+4":
			m.page = 4
			m.syncpage()
			return m.UpdateBoth()
		case "ctrl+5":
			m.page = 5
			m.syncpage()
			return m.UpdateBoth()
		case "ctrl+x":
			m.textarea.Reset()
			return m.UpdateBoth()
		case "ctrl+v":
			clip, err := clipboard.ReadAll()
			if err != nil {
				return m.WithError(Errorf("%w", err)), nil
			}
			isImage := false
			x := http.DetectContentType([]byte(clip))
			isImage = strings.HasPrefix(x, "image/")
			if isImage {
				_ = m.pendingAttachImages
				m.pendingAttachImageBytes = append(m.pendingAttachImageBytes, []byte(clip))
				slog.Info("attached image", "size", len(clip))
				// refresh the "[N image]" counter in the status line
				return *m, m.regenRR
			}
			m.textarea.InsertString(clip)
			return *m, nil
		case "ctrl+c", "esc":
			isrun := global.isRunning.Load() > 0
			// cancel gen first
			global.cancelGen(fmt.Errorf("user pressed ctrl+c to cancel"))
			hadImages := len(m.pendingAttachImages)+len(m.pendingAttachImageBytes) != 0
			m.pendingAttachImages = nil
			m.pendingAttachImageBytes = nil
			focused := m.textarea.Focused()
			m.textarea.Focus()
			if !isrun && (!focused || hadImages) { // no new message line needed
				return *m, nil
			}
			if !isrun {
				return m.WithTextMessage("There are no activity to cancel. Press Ctrl+Q to quit"), nil
			}
			// handle repeated ctrl+c to quit
			return m.WithTextMessage("Run cancelled. Press Ctrl+Q to quit"), nil
		case "ctrl+z":
			return *m, tea.Suspend
		case "ctrl+tab":
			if m.SidebarWidth == 0 {
				m.SidebarWidth = 20
			} else {
				m.SidebarWidth = 0
			}
			m.resizer(false)
			return *m, nil

		case "ctrl+q":
			global.cancelGen(fmt.Errorf("user pressed ctrl+q to quit the interface"))
			// fmt.Println(m.textarea.Value()) // if [tea.View.AltScreen] is on
			return *m, tea.Quit
		case "shift+enter":
			m.textarea.InsertRune('\n')
			return m.UpdateBoth()
		case "shift+tab":
			m.renderer.ToggleMarkdown()
			m.syncpage()
			return m.UpdateBoth()
		case "tab":
			if c := m.slash.cycle(); c != "" {
				m.textarea.SetValue("/" + c)
			}
			return m.UpdateBoth()
		case "down", "pgdown", "up", "pgup":
			if key == "up" || key == "pgup" {
				m.Stickybottom = false
			}
			//		slog.Info("sent key to vp", "ke", key, "ypos", m.viewport.YPosition, "scroll", m.viewport.ScrollPercent())
			return m.UpdateViewport(msg, key)
		case "end":
			if m.textarea.ScrollPercent() < 1 {
				m.textarea.CursorEnd()
				return *m, nil
			}
			m.viewport.GotoBottom()
			m.Stickybottom = true
			return m.UpdateViewport(msg, key)
		case "home":
			if m.textarea.Column() > 0 {
				return m.UpdateTextarea(msg)
			}
			m.Stickybottom = false
			m.viewport.GotoTop()
			return m.UpdateViewport(struct{}{}, key)

		case "enter":
			//		slog.Info("enter", "size_convo", len(m.convo), "top", m.convo.Top().Aux)
			if !m.textarea.Focused() { // home page
				m.textarea.Focus()
				m.textarea.Placeholder = pl1
				slog.Info("wasnt focused")
				return *m, nil
			}
			val := m.textarea.Value()
			if strings.TrimSpace(val) == "" {
				return *m, nil
			}
			if isCommandWord(val) {
				m.textarea.Reset()
				return m.SlashCommandHandler(val)
			}
			// Not a command: send it as a normal message. Keep the draft in
			// the textarea in case something goes wrong below, so the
			// user's message is not lost.
			draft := val
			usermsg := mllm.Message{Role: "user", Content: val}.
				ToThreadMessage(m.userName, m.threadID)
			if err := visions.AttachImages(&usermsg.Message); err != nil {
				m.textarea.SetValue(draft) // restore so the message is not lost
				return m.WithError(err), nil
			}
			if len(m.pendingAttachImages) != 0 {
				if err := visions.AttachImagesPaths(m.pendingAttachImages, &usermsg.Message); err != nil {
					m.textarea.SetValue(draft) // restore so the message is not lost
					return m.WithError(err), nil
				}
				m.pendingAttachImages = nil
			}
			if len(m.pendingAttachImageBytes) != 0 {
				usermsg.Images = append(usermsg.Images, m.pendingAttachImageBytes...)
				m.pendingAttachImageBytes = nil
			}
			m.appendConvoMessage(*usermsg, "")
			m.renderConvo(false, "start gen")
			m.textarea.Placeholder = pl2
			m.textarea.Reset() // only reached if the message was accepted
			// m.textarea.Blur()
			go startGen(context.TODO(), *m.ocfg,
				slices.DeleteFunc(
					slices.Clone(m.convo[m.startAt:]), RemoveEmpty),
				&uistream.PendingStreamTUI{
					From:   m.ocfg.E.From,
					Thread: m.threadID,
				})
			nm, c := m.UpdateBoth()
			return nm, tea.Batch(c, m.regenRR) // clear the "[N image]" counter
		default:
			return m.UpdateTextarea(msg)
		}
	}
}

func DefaultDarkStyles() textarea.Styles {
	x := textarea.DefaultDarkStyles()
	x.Focused.CursorLine = x.Focused.Text
	return x
}

func DefaultLightStyles() textarea.Styles {
	x := textarea.DefaultLightStyles()
	x.Focused.CursorLine = x.Focused.Text
	return x
}
