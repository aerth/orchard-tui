package main

import (
	"context"
	"fmt"
	"log/slog"
	"maps"
	"os"
	"runtime/debug"
	"slices"
	"strings"
	"time"
	"uuid"

	"charm.land/bubbles/v2/cursor"
	"charm.land/bubbles/v2/textarea"
	"charm.land/bubbles/v2/viewport"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/aerth/mostly/mllm"
	"github.com/aerth/mostly/ncode"
	"github.com/aerth/mostly/stackerr"
	"github.com/aerth/orchard"
	"github.com/aerth/orchard-tui/pkg/rendering"
	"github.com/aerth/orchard-tui/pkg/tuilite"
	"github.com/aerth/orchard-tui/pkg/uistream"
	"github.com/aerth/orchard/pkg/visions"
)

var _ = programOptions

func newBlank(bg string, pad int) lipgloss.Style {
	return lipgloss.NewStyle().Background(lipgloss.Color(bg)).Padding(0, pad)
}

func renderedRoleMap(emoji, isblink bool) map[string]string {
	var c map[string]string
	if emoji {
		c = emojiRoleMap()
	} else {
		c = textRoleMap()
	}
	var (
		userStyle       = newBlank("4", 0).Render(c["user"])
		assistantStyle  = newBlank("2", 0).Render(c["assistant"])
		toolStyle       = newBlank("3", 0).Render(c["tool"])
		systemStyle     = newBlank("1", 0).Render(c["system"])
		auxStringStyle  = newBlank("1", 0).Render(c["string"])
		auxStyle        = newBlank("1", 0).Render(c["aux"])
		auxErrorStyle   = newBlank("1", 0).Render(c["error"])
		assistantStyle2 = newBlank("2", 0).Reverse(true).Render(c["assistant"])
	)

	rolemap := map[string]string{
		"error":  auxErrorStyle,
		"aux":    auxStyle,
		"string": auxStringStyle, // messages

		//
		"user":       userStyle,
		"assistant":  assistantStyle,
		"assistant2": assistantStyle2,

		"tool":   toolStyle,
		"system": systemStyle,
	}
	return rolemap
}

func textRoleMap() map[string]string {
	return map[string]string{
		"error":     "E",
		"aux":       "!",
		"string":    "s",
		"user":      "h",
		"assistant": "a",
		"tool":      "t",
		"system":    "s",
	}
}

func emojiRoleMap() map[string]string {
	return map[string]string{
		"error":     "❌",
		"aux":       "✨",
		"string":    "💬",
		"user":      "👤",
		"assistant": "🤖",
		"tool":      "🔨",
		"system":    "⚙️",
	}
}

func getRR(convo mllm.ChatMessages, width int, isEmoji bool, isblink bool, reverse bool) string {
	if width == 0 {
		return ""
	}
	totaltokens := 0
	var topusage mllm.Usage
	convosize := len(convo)
	if x := convo.TopRole("assistant").Usage; x != nil {
		topusage = *x
		if topusage.TotalTokens != nil {
			totaltokens = *topusage.TotalTokens
		}
	}
	suf := fmt.Sprintf("[%d][%d tokens]", convosize, totaltokens)
	if len(suf) >= width {
		return ""
	}
	rolemap := renderedRoleMap(isEmoji, isblink)
	recentroles := make([]string, min((width/2)-1-len(suf), len(convo))) // width/2 for emoji
	l := len(recentroles)
	//slog.Info("rr", "width", width, "l", l, "last", isblink)
	tops := convo.TopN(l)
	if len(tops) != l {
		slog.Warn("had to shrink")
		l = len(tops)
		recentroles = recentroles[:l]
	}
	//slog.Info(fmt.Sprint(width, width-len(suf), l, convosize, len(recentroles)))
	var typ string
	for i := range recentroles {
		msg := tops[l-1-i]
		if aux := msg.Aux; aux != nil {
			typ = fmt.Sprintf("%T", aux) // string
			if _, ok := aux.(error); ok {
				typ = "error"
			}
			s, _ := rolemap[typ]
			if s == "" {
				slog.Debug("found", "t", typ)
				s = "?"
			}
			recentroles[i] = s
			continue
		}
		recentroles[i] = rolemap[tops[l-1-i].Role]
		if i == 0 && isblink {
			recentroles[i] = "x"
		}
	}
	n := 0
	if x := len(recentroles) - 1 - width; x > 0 {
		n = x
	}
	if n >= 0 {
		recentroles = recentroles[n:]
		if reverse {
			slices.Reverse(recentroles)
		}
		rr := strings.Join(recentroles, "")
		if reverse {
			rr, suf = suf, rr
		}
		rr = suf + rr + "•"
		rr += "\n"
		return rr
	}
	return ""
}

// default true
var altScreen = os.Getenv("ORCHARD_NO_ALTSCREEN") == ""

// View see [model.Update] [model.Init]
func (m model) View() tea.View {
	t1 := time.Now()
	defer func() {
		if d := time.Since(t1); d > time.Millisecond*10 {
			slog.Warn("view is slow", "d", d.String())
		}
	}()
	//m.viewport.SoftWrap = true
	//m.viewport.FillHeight = false
	//slog.Info("viewport", "size", len(viewportView))
	var v tea.View
	v.AltScreen = altScreen //!rendering.IsRaw()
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
		if len(m.messages) != len(m.convo) {
			panic("oops")
		}
		rr := m.rr
		v.Content = viewportView + "\n" + rr + m.textarea.View()
		c := m.textarea.Cursor()
		if c != nil {
			c.Y += lipgloss.Height(viewportView)
			if rr != "" {
				c.Y += 1
			}
		}
		v.Cursor = c
	}
	return v
}

const (
	pl1 = "Send a message. Ctrl+Q to quit. Shift+Tab to toggle markdown. Try /help"
	pl2 = "Waiting for agent... Press Ctrl+C to halt this run."
)

func initialModel(ocfg orchard.Config, convo mllm.ChatMessages) tea.Model {
	// prompt input

	//if ta.Length() == 0 && len(convo) == 0 {
	//	ta.InsertString(randomPrompt())
	//}
	newconvo := make(mllm.ChatMessages, len(convo), 10000)
	messages := make([]string, len(convo), 10000)
	copy(newconvo, convo) // copy to new bigger-cap slice
	if l := len(messages); l != 0 {
		messages[l-1] = "(loading)"
	}
	x := model{
		textarea:     NewTextarea(),
		viewport:     NewViewport(),
		err:          nil,
		page:         1, // home page
		threadID:     mllm.Defaults.Thread,
		ocfg:         &ocfg,
		convo:        newconvo,
		messages:     messages,
		Stickybottom: true,
		hasDarkBG:    true,
		Size:         Size{Width: 80, Height: 25},
	}
	x.initialize()
	return x
}

func (m *model) appendConvoMessage(cm mllm.ChatMessage, rendered string) {
	m.convo = append(m.convo, cm)
	if rendered == "" {
		rendered = "[empty]"
	}
	m.messages = append(m.messages, rendered)
	if len(m.convo) != len(m.messages) {
		panic(fmt.Sprintf("oops: C%d != M%d", len(m.convo), len(m.messages)))
	}
	//if m.Stickybottom {
	//	m.viewport.GotoBottom()
	//}
}

var (
	startup1        bool = os.Getenv("ORCHARD_NO_POPTOP") == ""      // useful
	startup2        bool = os.Getenv("ORCHARD_NO_RESUME") == ""      // useful
	useRandomPrompt      = os.Getenv("ORCHARD_RANDOM_PROMPT") == "1" // does not reload
)

func reloadEnv() {
	startup1 = os.Getenv("ORCHARD_NO_POPTOP") == ""
	startup2 = os.Getenv("ORCHARD_NO_RESUME") == ""
	altScreen = os.Getenv("ORCHARD_NO_ALTSCREEN") == ""
}

func (m *model) initialize() {
	if len(m.messages) != len(m.convo) {
		panic("messages and convo size must be synchronized")
	}
	topTime := m.convo.Top().CreatedAt // if convo, accurate top time regardless of pop
	if len(m.convo) != 0 && startup1 {
		// minus
		if top := m.convo.Top(); top.Role == "user" {
			m.textarea.InsertString(top.Content)
			m.convo = m.convo[:len(m.convo)-1]          // shrink
			m.messages = m.messages[:len(m.messages)-1] // shrink
		}
	}
	if len(m.convo) != 0 && startup2 {
		// add
		m.appendConvoMessage(*mllm.Message{
			Role:    "user",
			Content: fmt.Sprintf("(automated system message) The conversation has resumed after %s since the most recent message.", time.Since(topTime).Truncate(time.Second)),
		}.ToThreadMessage("", m.ocfg.E.ThreadID), "")
		m.renderConvo(false)
	}
	if len(m.convo) != 0 {
		if top := m.convo.TopRole("assistant"); top.Usage.TotalTokens != nil {
			m.mostRecentResponse = &mllm.ChatResponse{}
			m.mostRecentResponse.Usage = top.Usage
		}
	}
	m.viewport.GotoBottom()
	if useRandomPrompt && m.textarea.Length() == 0 {
		m.textarea.InsertString(randomPrompt())
	}
}

// Init see [model.View]
func (m model) Init() tea.Cmd {
	wd, _ := os.Getwd()
	return tea.Batch(textarea.Blink,
		tea.RequestBackgroundColor,
		tuilite.SendMessage(tuilite.TickMsg{D: time.Second}),
		newInitMessage(m.ocfg.E, wd, m.ocfg.Think),
	)
}

func newInitMessage(e mllm.E, wd string, think any) tea.Cmd {
	x := think
	str := fmt.Sprintf("%v", x)
	if x == nil {
		str = "(default)"
	}
	return tuilite.SendMessage(fmt.Sprintf(
		"Welcome:\n  Model: %s\n  Provider: %s\n  Think: %q\n  Working Dir: %s",
		e.Model, e.Host.Host, str, wd))
}

// Update see [model.View] and [model.Init]
func (m model) Update(msgIn tea.Msg) (tea.Model, tea.Cmd) {
	m.latestUpdate = msgIn
	t1 := time.Now()
	t2 := time.Now() // set below
	typ := fmt.Sprintf("%T", msgIn)
	defer func() {
		if d := time.Since(t1); d > time.Second/2 {
			slog.Warn("slow render", "d", d.String(), "typ", typ, "d2", time.Since(t2).String())
		}
	}()

	m.isblinking = false
	switch msg := msgIn.(type) {

	case tea.KeyPressMsg: // keybinds
		key := msg.String()
		if len(key) == 1 || key == "backspace" {
			h := m.textarea.Height()
			var cmd tea.Cmd
			m.textarea, cmd = m.textarea.Update(msg)
			h2 := m.textarea.Height()
			if h2 != h {
				m.resizer(false)
			}
			return m, cmd
		}
	case tea.MouseWheelMsg: // scroll mouse
		if msg.String() != "wheeldown" {
			m.Stickybottom = false
			//	} else {
		} else {
			m.Stickybottom = m.Stickybottom || m.viewport.AtBottom()
		}
		m2, cmd := m.UpdateViewport(msg, msg.String())
		m = m2.(model)
		if msg.String() == "wheeldown" {
			m.Stickybottom = m.Stickybottom || m.viewport.AtBottom()
		}
		if m.Stickybottom {
			m.viewport.GotoBottom()
		}
		//	slog.Info("mouse", "m", msg.Button, "k", msg.String(), "sticky", m.Stickybottom, "atbot", m.viewport.AtBottom())
		return m2, cmd
	case struct{}: // re-render full
		slog.Warn("rerender request from elsewhere")
		m.renderConvo(true)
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
		return m, nil
	case tuilite.TickMsg:

		m.regenRR()
		if !m.textarea.Focused() {
			m.isblinking = !m.isblinking // for [model.View]
		} else {
			m.isblinking = false
		}
		if m.Size.Dirty {
			m.resizer(true)
			m.Size.At = time.Now()
			m.Size.Dirty = false
			slog.Info("found resize")
		}
		m.recentroles = m.convo[m.startAt:].Roles()
		return m, tea.Batch(func() tea.Msg {
			time.Sleep(msg.D)
			msg.N++
			msg.T = time.Now()
			return msg
		})
	case tea.BackgroundColorMsg:
		m.hasDarkBG = msg.IsDark()
		if m.Size.Width != 0 {
			rendering.SetMdRend(m.hasDarkBG, m.Size.Width)
		}
		slog.Info("background color discovered", "color", msg.String(), "dark", m.hasDarkBG)
		return m, nil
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
		return m, nil
	case CompressedConvo:
		newconvo := msg.M
		slog.Warn("received a compressed convo", "size", len(newconvo), "top", mllm.ChatMessages(newconvo).Top())
		if m.ocfg.DB != nil {
			ctx := context.TODO()
			n, err := m.ocfg.DB.Where("thread = ?", m.threadID).Delete(ctx)
			if err != nil {
				m = m.WithError(err)
			}
			slog.Info("deleted from db", "n", n, "thr", m.threadID)
			m.WithTextMessage(string(debug.Stack()))
			// TODO: compression should already db
			//		for i := range newconvo {
			//			if err := m.ocfg.DB.Create(ctx, &newconvo[i]); err != nil {
			//				m = m.WithError(err)
			//			}
			//		}
		}
		m.WithTextMessage("The conversation has been compressed.")
		m.startAt = len(m.convo)
		m.convo = append(m.convo, mllm.ChatMessages(newconvo)...)         // compression
		m.messages = append(m.messages, make([]string, len(newconvo))...) // compression
		rendering.RenderSlicePair(m.startAt, m.convo[m.startAt:], m.messages[m.startAt:], rendering.FormatMessage)
		m.WithTextMessage("Compressed.")
		m.renderConvo(false)
		return m, nil
	case os.Signal:
		slog.Info("signal received:", "sig", msg)
		global.cancelGen(fmt.Errorf("received signal: %s", msg.String()))
		return m, nil
	case mllm.ChatResponse: // for debug page
		m.mostRecentResponse = &msg
		return m, nil
	case mllm.ChatRequest: // for debug page
		m.mostRecentRequest = &msg
		return m, nil
	case string:
		return m.WithTextMessage(msg), nil
	case error:
		return m.WithError(msg), nil
	case tea.PasteStartMsg:
		return m, nil
	case tea.PasteMsg:
		m.textarea.InsertString(msg.Content)
		return m, nil
	case tea.PasteEndMsg:
		return m.UpdateTextarea(struct{}{})
	case uistream.NewAppendMessage: // toolouts, or blank assistant
		slog.Info("got append message", "role", msg.Role, "aux", msg.Aux != nil)
		m.appendConvoMessage(mllm.ChatMessage(msg), "")
		m.renderConvo(false)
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
			return m, nil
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
		m.renderConvo(false)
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
		return m, nil
	case tea.MouseMotionMsg:
		// TODO: wtf
		return m, nil
	case tea.KeyPressMsg: // keybinds
		key := msg.String()
		switch key {
		case "ctrl+1": // TODO: other keybinds/ways to get to different pages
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
		case "ctrl+x":
			m.textarea.Reset()
			return m.UpdateBoth()
		case "ctrl+c", "esc":
			// cancel gen first
			global.cancelGen(fmt.Errorf("user pressed ctrl+c to cancel"))
			// handle repeated ctrl+c to quit
			select {
			case cancelchan <- os.Interrupt: // send the keypress to channel as a signal
			default:
				return m, tea.Quit
			}
			return m.WithTextMessage("Cancelled (press a few more times to quit)"), nil
		case "ctrl+q":
			global.cancelGen(fmt.Errorf("user pressed ctrl+q to quit the interface"))
			// fmt.Println(m.textarea.Value()) // if [tea.View.AltScreen] is on
			return m, tea.Quit
		case "shift+enter":
			m.textarea.InsertRune('\n')
			return m.UpdateBoth()
		case "shift+tab":
			rendering.ToggleMdRend(m.hasDarkBG, m.Size.Width)
			m.syncpage()
			return m.UpdateBoth()
		case "down", "pgdown", "up", "pgup":
			//		slog.Info("sent key to vp", "ke", key, "ypos", m.viewport.YPosition, "scroll", m.viewport.ScrollPercent())
			return m.UpdateViewport(msg, key)
		case "end":
			m.viewport.GotoBottom()
			m.Stickybottom = true
			return m, nil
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
				return m, nil
			}
			val := m.textarea.Value()
			if strings.TrimSpace(val) == "" {
				slog.Debug("was empty input")
				return m, nil
			}
			if val[0] == '/' || val[0] == '!' || isCommandWord(val) {
				m.textarea.Reset()
				return m.SlashCommandHandler(val)
			}
			usermsg := mllm.Message{Role: "user", Content: val}.
				ToThreadMessage(m.userName, m.threadID)
			if err := visions.AttachImages(val, &usermsg.Message); err != nil {
				return m.WithError(err), nil
			}
			if len(m.pendingAttachImages) != 0 {
				if err := visions.AttachImagesPaths(m.pendingAttachImages, &usermsg.Message); err != nil {
					return m.WithError(err), nil
				}
				m.pendingAttachImages = nil
			}
			m.appendConvoMessage(*usermsg, "")
			m.renderConvo(false)
			m.textarea.Placeholder = pl2
			m.textarea.Reset() // TODO: reset after confirmed to have started
			m.textarea.Blur()
			go startGen(context.TODO(), *m.ocfg,
				slices.DeleteFunc(
					slices.Clone(m.convo[m.startAt:]), RemoveEmpty),
				&uistream.PendingStreamTUI{
					From:   m.ocfg.E.From,
					Thread: m.threadID,
				})
			return m.UpdateBoth()
		default:
			return m.UpdateTextarea(msg)

			/*
				var cmd tea.Cmd
				h := m.textarea.Height()
				m.textarea, cmd = m.textarea.Update(msg)
				if h2 := m.textarea.Height(); h2 != h {
					newVP := m.Size.Height - 1 - h2
					if newVP >= 0 {
						m.viewport.SetHeight(m.Size.Height - 1 - h2)
					} else {
						slog.Error("input area big", "height", h, "h2", h2, "vp", newVP)
					}
				}*/
		}
	}
}

func (m *model) regenRR() {
	rr := getRR(m.convo, m.Size.Width, true, m.isblinking, true)
	if rr != "" {
		rr, _, _ = strings.Cut(rr, "\n") // single line
		rr += "\n"
	}
	if !m.textarea.Focused() {
		m.isblinking = !m.isblinking
	}
	m.rr = rr
}

// see [model.View]
func (m *model) UpdateViewport(msg any, key string) (tea.Model, tea.Cmd) {
	switch key {
	case "up", "down", "pgup", "pgdown", "end", "home", "mouseup", "mousedown", "wheelup", "wheeldown":
		m.viewport, _ = m.viewport.Update(msg)
		m.mkview()
		return *m, nil
	}
	switch msg.(type) {
	case struct{}:
		m.viewport, _ = m.viewport.Update(msg)
		m.mkview()
		return *m, nil
	}
	typ, _, _ := strings.Cut(fmt.Sprintf("%T", msg), ".")
	switch typ {
	case "tea", "cursor": // mouse cursor events
		m.viewport, _ = m.viewport.Update(msg)
		m.mkview()
		return *m, nil
	}
	slog.Error("should not have sent", "typ", fmt.Sprintf("%T", msg), "x", key)
	return *m, nil
}

func (m *model) UpdateBoth() (tea.Model, tea.Cmd) {
	msg := struct{}{}
	var cmd tea.Cmd
	_, cmd = m.UpdateTextarea(msg)
	_, _ = m.UpdateViewport(msg, "") // cmd is always nil
	return m, cmd
}

func (m *model) UpdateTextarea(msg any) (tea.Model, tea.Cmd) {
	if false {
		typ := fmt.Sprintf("%T", msg)
		if _, ok := msg.(cursor.BlinkMsg); !ok {
			slog.Debug("updating textarea", "typ", typ,
				"caller3", stackerr.GetFuncCallerInfo().String(),
				"caller4", stackerr.GetFuncCallerInfo(1).String(),
			)
		}
	}
	if false {
		var cmd tea.Cmd
		m.textarea, cmd = m.textarea.Update(msg)
		return *m, cmd
	}
	var cmd tea.Cmd
	h1 := m.textarea.Height()
	m.textarea, cmd = m.textarea.Update(msg)
	_, isrefresh := msg.(struct{})
	if m.textarea.Height() != h1 || isrefresh {
		m.resizer(false)
	}
	return *m, tea.Batch(cmd)
}

func (m *model) resizer(full bool) {
	slog.Debug("resizing", "full", full, "size", m.Size)
	t1 := time.Now()
	m.viewport.SetWidth(m.Size.Width - m.SidebarWidth)
	m.textarea.SetWidth(m.Size.Width - m.SidebarWidth)
	ta := m.textarea.Height()
	slog.Info("resizer", "win", m.Size.Height, "ta", ta, "vp", m.Size.Height-1-ta, "msize", m.Size)
	m.viewport.SetHeight(m.Size.Height - 1 - ta - 0)
	if d := time.Since(t1); d > time.Millisecond*600 {
		slog.Warn("slow resize before UpdateWidth", "d", d.String()) // nope
	}
	t2 := time.Now()
	//rendering.UpdateWidth(m.hasDarkBG, msg.Width-10)
	rendering.UpdateWidth(m.hasDarkBG, m.Size.Width-RightPad)
	if d := time.Since(t1); d > time.Millisecond*600 {
		slog.Warn("slow resize before render", "d", d.String(), "d2", time.Since(t2).String()) // this one
	}
	m.renderConvo(full)
}

var (
	RightPad    = 0
	isdebugging = false
)

// NewViewport used in [initialModel]
func NewViewport() viewport.Model {
	vp := viewport.New(viewport.WithWidth(80), viewport.WithHeight(25))
	vp.MouseWheelEnabled = true
	vp.MouseWheelDelta = 10
	vp.FillHeight = true
	vp.SoftWrap = true
	vp.SetHorizontalStep(-1)
	vp.Style.Height(0)
	vp.KeyMap.Left.SetEnabled(false)
	vp.KeyMap.Right.SetEnabled(false)
	if isdebugging { // keep for debugging
		vp.LeftGutterFunc = func(gc viewport.GutterContext) string {
			c := map[bool]rune{
				true:  '+',
				false: ' ',
			}
			return fmt.Sprintf("%03d/%03d%c", gc.Index+1, gc.TotalLines, c[gc.Soft])
		}
	}
	if mllm.Defaults.Thread == uuid.Nil() {
		slog.Error("nil thread ID is not yet supported, pick different one") // TODO: nil threadID causes issues somewhere for now
		return vp
	} else {
		slog.Info("welcome thread", "id", mllm.Defaults.Thread)
	}
	return vp
}

func NewTextarea() textarea.Model {
	ta := textarea.New()
	ta.Placeholder = pl1
	ta.SetVirtualCursor(true)
	st := ta.Styles()
	st.Focused.CursorLine = lipgloss.NewStyle()
	st.Cursor.Color = lipgloss.Color("8")
	st.Focused.Text = lipgloss.NewStyle().Background(lipgloss.Color("0")).
		Foreground(lipgloss.Color("8"))
	st.Focused.Placeholder = st.Focused.Text
	ta.Focus() // activate input textarea
	//ta.Prompt = "┃ "
	ta.CharLimit = 0
	ta.MinHeight = 1
	ta.DynamicHeight = true

	// Remove cursor line styling
	// s := ta.Styles()
	// s.Focused.CursorLine = lipgloss.NewStyle()
	// ta.SetStyles(s)

	ta.ShowLineNumbers = false
	ta.KeyMap.InsertNewline.SetEnabled(false)
	ta.Focus()

	return ta
}

type model struct {
	viewportView        string
	viewport            viewport.Model    // customize in [NewViewport]()
	textarea            textarea.Model    // customized in [NewTextarea]()
	messages            []string          // TODO: rename to rendered
	convo               mllm.ChatMessages // convo is list of chat-or-ui messages
	latestRenderedIndex int

	startAt int // for keeping old messages visible in ui but not using in requests

	page int

	err      error
	ocfg     *orchard.Config
	threadID uuid.UUID
	userName string // bob

	Stickybottom bool

	rr string // one line
	// state

	pendingAttachImages    []string
	mostRecentRequest      *mllm.ChatRequest
	mostRecentResponse     *mllm.ChatResponse
	mostRecentSystemPrompt string
	hasDarkBG              bool
	recentroles            []string
	isblinking             bool
	latestUpdate           any

	Size         Size
	SidebarWidth int
}

var Errorf = stackerr.Errorf

func (m *model) Reconfig(fn func(e *mllm.E, ocfg *orchard.Config) (string, error)) tea.Model {
	msg, err := fn(&m.ocfg.E, m.ocfg)
	if msg != "" && err != nil {
		return m.WithError(Errorf("%s %w", msg, err))
	}
	if err != nil {
		return m.WithError(Errorf("%w", err))
	}
	hdr := slices.Collect(maps.Keys(m.ocfg.E.Headers))
	if msg != "" {
		msg += "\n"
	}
	after := ""
	if len(hdr) != 0 {
		after = "\nHeaders are configured: " + strings.Join(hdr, ",")
	}
	return m.WithTextMessage(msg + "Current config:\n\n" + ncode.JSONString(m.ocfg) + after)
}

type Size struct {
	tea.WindowSizeMsg
	At    time.Time
	Dirty bool
}

var pages = []string{
	// 0: "home",
	1: "chat",
	2: "recent request",
	3: "recent response",
	4: "recent sticky system prompt",
}

func (m *model) WithError(v error) model {
	return m.withAnyAux(v)
}

func (m *model) printf(f string, v ...any) model {
	return m.withAnyAux(fmt.Sprintf(f, v...))
}

func (m *model) WithTextMessage(v string) model {
	return m.withAnyAux(v)
}

func (m *model) withAnyAux(v any) model {
	latest := mllm.Message{}.ToThreadMessage("", m.threadID)
	latest.Aux = v
	m.appendConvoMessage(*latest, fmt.Sprint(v))
	m.renderConvo(false)
	return *m
}

func RemoveEmpty(v mllm.ChatMessage) bool {
	return v.IsEmpty()
}

//func (m *model) printstack() {
//	m.WithTextMessage(string(debug.Stack()))
//}

func (m *model) renderConvo(full bool) {
	defer m.mkview()
	t1 := time.Now()

	defer func() {
		if d := time.Since(t1); d > time.Millisecond*600 {
			slog.Warn("slow renderConvo", "full", full, "d", d.String())
		}
	}()
	var t3 time.Time
	if m.page > 1 {
		// skip render convo if not on convo page :)
		return
	}
	defer func() {
		if t3.IsZero() {
			return
		}
		d := time.Since(t3)
		if d > time.Millisecond*300 {
			slog.Warn("time3", "t3", d.String())
		}
	}()
	if d := len(m.convo) - len(m.messages); d != 0 {
		slog.Warn("not equ", "c", len(m.convo), "m", len(m.messages), "stack", stackerr.GetFuncCallerInfo().String())
		if d < 0 {
			panic(fmt.Sprintf("oops: C%d != M%d", len(m.convo), len(m.messages)))
		}
		full = true
		a := make([]string, d) // empties
		m.messages = append(m.messages, a...)
	}
	if len(m.convo) != len(m.messages) {
		panic(fmt.Sprintf("oops: C%d != M%d", len(m.convo), len(m.messages)))
	}
	if len(m.convo) == 0 {
		m.viewport.SetContent("[empty conversation]")
		m.viewport.GotoBottom()
		return
	}
	if full {
		// replace fully
		rendering.RenderSlicePair(0, m.convo, m.messages, rendering.FormatMessage)
	} else {
		l := len(m.convo)
		if m.latestRenderedIndex >= l {
			m.latestRenderedIndex = l - 1
		}
		rendering.RenderSlicePair(m.latestRenderedIndex, m.convo[m.latestRenderedIndex:],
			m.messages[m.latestRenderedIndex:], rendering.FormatMessage)
		m.latestRenderedIndex = l - 1
	}
	t3 = time.Now()
	// post render
	//if m.Size.Height != 0 {
	//	m.viewport.SetHeight(m.Size.Height - 1 - m.textarea.Height())
	//	m.viewport.SetWidth(m.Size.Width)
	//	//		m.Size.Dirty = false
	//}
	m.viewport.SetContent(strings.Join(m.messages, "\n"))
	if full || m.Stickybottom {
		m.viewport.GotoBottom()
	}
}

func (m *model) mkview() {
	m.viewportView = m.viewport.View() // SLOW 28ms?
}

// gotoPage1 full re-render
func (m *model) gotoPage1() {
	m.renderConvo(true)
	if m.Stickybottom {
		m.viewport.GotoBottom()
	}
}

// syncpage full re-render
func (m *model) syncpage() {
	if m.page == 0 {
		m.page = 1
	}
	switch m.page {
	case 1:
		m.textarea.Focus()
		m.gotoPage1()
	case 2:
		m.textarea.Blur()
		m.gotoPage2()
	case 3:
		m.textarea.Blur()
		m.gotoPage3()
	case 4:
		m.textarea.Blur()
		m.gotoPage4()
	}
}

func (m *model) gotoPage2() {
	js := string(ncode.JSONIndent(m.mostRecentRequest))
	// req
	mostRecentRequestJS := "```json\n" + js + "\n```\n"
	if m.mostRecentRequest != nil {
		mostRecentRequestJS += fmt.Sprintf("\n(%d messages)\n", len(m.mostRecentRequest.Messages))
	}

	// grab tokens from resp
	if m.mostRecentResponse != nil && m.mostRecentResponse.Usage != nil {
		mostRecentRequestJS += fmt.Sprintf("\n(%d tokens)\n", *m.mostRecentResponse.Usage.TotalTokens)
	}
	r, err := rendering.Render(mostRecentRequestJS, tuilite.StyleB)
	if err != nil {
		slog.Error("rend", "err", err)
	} else {
		mostRecentRequestJS = r
	}
	m.viewport.SetContent(mostRecentRequestJS)
}

func (m *model) gotoPage3() {
	js := string(ncode.JSONIndent(m.mostRecentResponse))
	mostRecentResponseJS := "```json\n" + js + "\n```\n"
	if m.mostRecentResponse != nil {
		mostRecentResponseJS += fmt.Sprintf("\n(%d chars)\n", len(m.mostRecentResponse.Message.Content))
		if m.mostRecentResponse.Usage != nil {
			mostRecentResponseJS += fmt.Sprintf("\n(%d tokens)\n", *m.mostRecentResponse.Usage.TotalTokens)
		}
	}

	r, err := rendering.Render(mostRecentResponseJS, tuilite.StyleB)
	if err != nil {
		slog.Error("rend", "err", err)
	} else {
		mostRecentResponseJS = r
	}
	m.viewport.SetContent(mostRecentResponseJS)
}

func (m *model) gotoPage4() {
	m.viewport.SetContent(m.mostRecentSystemPrompt)
}
