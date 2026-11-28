package main

import (
	"context"
	"fmt"
	"log/slog"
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

// View see [model.Update] [model.Init]
func (m model) View() tea.View {
	m.viewport.SoftWrap = true
	viewportView := m.viewport.View()
	//slog.Info("viewport", "size", len(viewportView))
	var v tea.View
	switch m.page {
	default:
		v.Content = viewportView + "\n Page:" + pages[m.page] + " - Press ctrl+1 to return to chat"
	case 0, 1:
		v.Content = viewportView + "\n" + m.textarea.View()
	}
	c := m.textarea.Cursor()
	if c != nil {
		c.Y += lipgloss.Height(viewportView)
	}
	v.Cursor = c
	v.AltScreen = !rendering.IsRaw()
	v.WindowTitle = "Orchard AI"
	v.MouseMode = tea.MouseModeCellMotion
	return v
}

const (
	pl1 = "Send a message. Press Ctrl+Q to quit. Shift+Tab to toggle markdown. Try /help"
	pl2 = "Waiting for agent... Press Ctrl+C to halt this run."
)

func initialModel(ocfg orchard.Config, convo mllm.ChatMessages) tea.Model {
	// prompt input

	//if ta.Length() == 0 && len(convo) == 0 {
	//	ta.InsertString(randomPrompt())
	//}
	newconvo := make(mllm.ChatMessages, len(convo), 10000)
	copy(newconvo, convo)
	messages := make([]string, len(convo), 10000)
	if l := len(messages); l != 0 {
		messages[l-1] = "(loading)"
	}
	x := model{
		textarea:     NewTextarea(),
		viewport:     NewViewport(),
		err:          nil,
		page:         1, // home page
		threadID:     mllm.DefaultThread,
		ocfg:         ocfg,
		convo:        newconvo,
		messages:     messages,
		Stickybottom: true,
		hasDarkBG:    true,
	}
	return x
}

// Init see [model.View]
func (m model) Init() tea.Cmd {
	convo := m.convo
	// add previous convo to view
	if false && len(convo) != 0 {

		topTime := convo.Top().CreatedAt
		_ = topTime
		if top := convo.Top(); top.Role == "user" {
			m.textarea.InsertString(top.Content)
			convo = convo[:len(convo)-1]
		}

		if len(convo) != 0 {
			convo = append(convo, *mllm.Message{Role: "user", Content: fmt.Sprintf("(automated system message) The conversation has resumed after %s since the most recent message.", time.Since(topTime).Truncate(time.Second))}.ToThreadMessage("", m.ocfg.E.ThreadID))
		}
		m.convo = convo
		m.renderConvo(true)
	}
	if m.Stickybottom {
		m.viewport.GotoBottom()
	}
	return tea.Batch(textarea.Blink, tuilite.SendMessage(tuilite.TickMsg{D: time.Second}))
}

// Update see [model.View] and [model.Init]
func (m model) Update(msgIn tea.Msg) (tea.Model, tea.Cmd) {
	t1 := time.Now()
	t2 := time.Now() // set below
	typ := fmt.Sprintf("%T", msgIn)
	defer func() {
		if d := time.Since(t1); d > time.Second/2 {
			slog.Warn("slow render", "d", d.String(), "typ", typ, "d2", time.Since(t2).String())
		}
	}()

	switch msg := msgIn.(type) {
	case tea.MouseWheelMsg:
		slog.Info("sent mouse wheel direct", "m", msg)
		var cmd tea.Cmd
		m.viewport, cmd = m.viewport.Update(msg)
		return m, cmd
	}
	t2 = time.Now()
	switch msg := msgIn.(type) {
	default:
		if !strings.HasPrefix(typ, "tea.") && !strings.HasPrefix(typ, "cursor.") && !strings.HasPrefix(typ, "uv.") {
			slog.Error("received unhandled event", "ev", msg, "typ", typ)
		} else {
			slog.Debug("received unhandled event", "ev", msg, "typ", typ)
		}
	case tea.KeyboardEnhancementsMsg:
		// skip log
		return m, nil
	case tuilite.TickMsg:
		if m.Size.Dirty {
			m.resizer(m.Size.WindowSizeMsg, true)
			m.Size.At = time.Now()
			m.Size.Dirty = false
			slog.Info("found resize")
		}
		return m, tea.Batch(func() tea.Msg {
			time.Sleep(msg.D)
			msg.N++
			msg.T = time.Now()
			return msg
		})
	case tea.BackgroundColorMsg:
		m.hasDarkBG = msg.IsDark()
		rendering.SetMdRend(m.hasDarkBG, m.Size.Width)
		slog.Info("background color discovered", "color", msg.String())
		return m, nil
	case tea.EnvMsg, tea.ModeReportMsg, cursor.BlinkMsg:
		// Textarea should also process cursor blinks.
		var cmd tea.Cmd
		m.textarea, cmd = m.textarea.Update(msg)
		return m, cmd
	case UnBlur:
		m.textarea.Focus()
		m.textarea.Placeholder = pl1
		m.Update(struct{}{})
		return m, nil
	case SystemMessageUpdate:
		m.mostRecentSystemPrompt = string(msg)
		return m, nil
	case CompressedConvo:
		newconvo := msg.M
		slog.Info("received a compressed convo", "size", len(newconvo), "top", mllm.ChatMessages(newconvo).Top())
		if m.ocfg.DB != nil {
			ctx := context.TODO()
			n, err := m.ocfg.DB.Where("thread = ?", m.threadID).Delete(ctx)
			if err != nil {
				m = m.WithError(err)
			}
			slog.Info("deleted from db", "n", n, "thr", m.threadID)
			m.WithTextMessage(string(debug.Stack()))
			for i := range newconvo {
				if err := m.ocfg.DB.Create(ctx, &newconvo[i]); err != nil {
					m = m.WithError(err)
				}
			}
		}
		m.WithTextMessage("The conversation has been compressed.")
		m.startAt = len(m.convo)
		m.convo = append(m.convo, mllm.ChatMessages(newconvo)...)
		r := rendering.RenderConvoSlice(mllm.ChatMessages(newconvo), rendering.FormatMessage)
		m.messages = append(m.messages, r...)
		m.WithTextMessage("Compressed.")
		m.renderConvo(false)
		return m, nil
	case struct{}:
		m.renderConvo(true)
	case os.Signal:
		slog.Info("signal received:", "sig", msg)
		global.cancelGen(fmt.Errorf("received signal: %s", msg.String()))
		return m, nil
	case mllm.ChatResponse: // for debug page
		m.mostRecentResponse = msg
		return m, nil
	case mllm.ChatRequest: // for debug page
		m.mostRecentRequest = msg
		return m, nil
	case string:
		return m.WithTextMessage(msg), nil
	case error:
		return m.WithError(msg), nil
	case tea.PasteStartMsg:
		return m, nil
	case tea.PasteMsg:
		m.textarea.InsertString(msg.Content)
		var cmd tea.Cmd
		m.textarea, cmd = m.textarea.Update(struct{}{})
		return m, cmd
	case tea.PasteEndMsg:
		return m, nil
	case uistream.NewAppendMessage: // toolouts, or blank assistant
		slog.Info("got append message", "role", msg.Role, "aux", msg.Aux != nil)
		m.convo = append(m.convo, mllm.ChatMessage(msg))
		m.messages = append(m.messages, "")
		m.renderConvo(false)
		return m, nil
	case uistream.Frag: // incoming assistant stream, fast
		//l := len(m.convo)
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
	case tea.WindowSizeMsg:
		old := m.Size.WindowSizeMsg
		first := old.Width == 0 && old.Height == 0
		m.Size.Dirty = true
		d := time.Since(m.Size.At)
		if first || d > time.Second/2 {
			m.resizer(msg, true)
			m.Size.At = time.Now()
			m.Size.Dirty = false
		} else {
			m.resizer(msg, false)
			rendering.UpdateWidth(m.hasDarkBG, msg.Width)
		}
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
			return m, nil
		case "ctrl+2":
			m.page = 2
			m.syncpage()
			return m, nil
		case "ctrl+3":
			m.page = 3
			m.syncpage()
		case "ctrl+4":
			m.page = 4
			m.syncpage()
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
			var cmd tea.Cmd
			m.textarea, cmd = m.textarea.Update(msg)
			m.viewport.SetHeight(m.Size.Height - m.textarea.Height())
			return m, cmd
		case "shift+tab":
			rendering.ToggleMdRend(m.hasDarkBG, m.viewport.Width())
			m.syncpage()
			return m, nil
		case "down", "pgdown", "end":
			if m.textarea.LineCount() > 1 && key != "pgdown" && m.textarea.Line()+1 == m.textarea.LineCount() {
				var cmd tea.Cmd
				m.textarea, cmd = m.textarea.Update(msg)
				return m, cmd
			}
			m.viewport, _ = m.viewport.Update(msg)
			m.Stickybottom = m.Stickybottom || m.viewport.AtBottom() || key == "end"
			if m.Stickybottom {
				m.viewport.GotoBottom()
			}
			return m, nil
		case "up", "pgup", "home":
			if key != "pgup" && (m.textarea.Column() > 0) {
				var cmd tea.Cmd
				m.textarea, cmd = m.textarea.Update(msg)
				return m, cmd

			}
			m.viewport, _ = m.viewport.Update(msg)
			if key == "home" {
				m.viewport.GotoTop()
			}
			m.Stickybottom = false
			return m, nil

		case "enter":
			slog.Info("enter", "size_convo", len(m.convo), "top", m.convo.Top().Aux)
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
			m.textarea.Reset()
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
			m.convo = append(m.convo, *usermsg)
			m.messages = append(m.messages, "")
			m.renderConvo(false)
			m.textarea.Placeholder = pl2
			m.textarea.Blur()
			m.viewport.SetHeight(m.Size.Height - m.textarea.Height())
			go startGen(context.TODO(), m.ocfg,
				slices.DeleteFunc(
					slices.Clone(m.convo[m.startAt:]), RemoveEmpty),
				&uistream.PendingStreamTUI{
					From:   m.ocfg.E.From,
					Thread: m.threadID,
				})
			return m, nil
		default:
			/*	if s := msg.String(); strings.Count(s, "+") != 0 {
				slog.Info("weird button", "m", msg.String())
			}*/
			// Send all other keypresses to the textarea.
			var cmd tea.Cmd
			h := m.textarea.Height()
			m.textarea, cmd = m.textarea.Update(msg)
			if h2 := m.textarea.Height(); h2 != h {
				m.viewport.SetHeight(m.Size.Height - h2)
			}
			return m, cmd
		}
	}
	return m, nil
}

func (m *model) resizer(msg tea.WindowSizeMsg, full bool) {
	slog.Debug("resizing", "full", full, "size", msg, "old", m.Size.WindowSizeMsg)
	t1 := time.Now()
	defer func() {
		if d := time.Since(t1); d > time.Millisecond*600 {
			slog.Warn("slow resize", "d", d.String())
		}
	}()
	m.Size.WindowSizeMsg = msg
	m.Size.At = time.Now()
	m.viewport.SetWidth(msg.Width)
	m.textarea.SetWidth(msg.Width)
	m.viewport.SetHeight(m.Size.Height - m.textarea.Height())
	if d := time.Since(t1); d > time.Millisecond*600 {
		slog.Warn("slow resize before UpdateWidth", "d", d.String()) // nope
	}
	t2 := time.Now()
	rendering.UpdateWidth(m.hasDarkBG, msg.Width)

	if d := time.Since(t1); d > time.Millisecond*600 {
		slog.Warn("slow resize before render", "d", d.String(), "d2", time.Since(t2).String()) // this one
	}
	m.renderConvo(full)
	if m.Stickybottom && m.page == 1 {
		m.viewport.GotoBottom()
	}
}

// used in [initialModel]
func NewViewport() viewport.Model {
	vp := viewport.New(viewport.WithWidth(80), viewport.WithHeight(10))
	vp.MouseWheelEnabled = true
	vp.MouseWheelDelta = 10
	vp.KeyMap.Left.SetEnabled(false)
	vp.KeyMap.Right.SetEnabled(false)
	if mllm.DefaultThread == uuid.Nil() {
		slog.Error("nil thread ID is not yet supported, pick different one") // TODO: nil threadID causes issues somewhere for now
		return vp
	} else {
		slog.Info("welcome thread", "id", mllm.DefaultThread)
	}
	return vp
}

func NewTextarea() textarea.Model {
	ta := textarea.New()
	ta.Placeholder = pl1
	ta.SetVirtualCursor(false)
	ta.Focus() // activate input textarea
	ta.Prompt = "┃ "
	ta.CharLimit = 28000 // TODO: how much
	ta.MinHeight = 4
	ta.DynamicHeight = true

	// Remove cursor line styling
	// s := ta.Styles()
	// s.Focused.CursorLine = lipgloss.NewStyle()
	// ta.SetStyles(s)

	ta.ShowLineNumbers = true
	ta.KeyMap.InsertNewline.SetEnabled(false)

	return ta
}

type model struct {
	viewport viewport.Model    // customize in NewViewport()
	textarea textarea.Model    // customized in NewTextarea()
	messages []string          // TODO: rename to rendered
	convo    mllm.ChatMessages // convo is list of chat-or-ui messages

	startAt int // for keeping old messages visible in ui but not using in requests

	page int

	err      error
	ocfg     orchard.Config
	threadID uuid.UUID
	userName string // bob

	Stickybottom bool

	// state

	pendingAttachImages    []string
	mostRecentRequest      mllm.ChatRequest
	mostRecentResponse     mllm.ChatResponse
	mostRecentSystemPrompt string
	hasDarkBG              bool

	Size struct {
		tea.WindowSizeMsg
		At    time.Time
		Dirty bool
	}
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
	m.convo = append(m.convo, *latest)
	m.messages = append(m.messages, "")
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
	var t3 time.Time
	if m.page != 1 {
		// skip render convo if not on convo page :)
		return
	}
	defer func() {
		if t3.IsZero() {
			return
		}
		slog.Info("time3", "t3", time.Since(t3).String())
	}()
	if d := len(m.convo) - len(m.messages); d != 0 {
		full = true
		slog.Warn("not equ", "c", len(m.convo), "m", len(m.messages), "stack", stackerr.GetFuncCallerInfo().String())
		a := make([]string, d)
		m.messages = append(m.messages, a...)
	}
	if len(m.convo) != len(m.messages) {
		panic("not same")
	}
	if len(m.convo) == 0 {
		m.messages = nil
		m.viewport.SetContent(lipgloss.NewStyle().Width(m.viewport.Width()).Render(strings.Join(m.messages, "\n")))
		return
	}
	if full {
		// replace fully
		rendering.RenderSlicePair(m.convo, m.messages, nil)
	} else {
		l := len(m.convo)
		rendering.RenderSlicePair(m.convo[l-1:], m.messages[l-1:], nil)
	}
	t3 = time.Now()
	// post render
	if !rendering.IsRaw() {
		m.viewport.SetContent(
			lipgloss.NewStyle().Width(m.viewport.Width()).
				Render(m.messages...))
	} else {
		m.viewport.SetContent(
			strings.Join(m.messages, "\n"))
	}
	if full {
		m.Size.Dirty = false
	}
	if m.Stickybottom {
		m.viewport.GotoBottom()
	}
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
	m.viewport.Update(struct{}{})
}

func (m *model) gotoPage2() {
	js := string(ncode.JSONIndent(m.mostRecentRequest))
	md := "```json\n" + js + "\n```\n"
	md += fmt.Sprintf("\n(%d messages)\n", len(m.mostRecentRequest.Messages))
	if m.mostRecentResponse.Usage != nil {
		md += fmt.Sprintf("\n(%d tokens)\n", *m.mostRecentResponse.Usage.TotalTokens)
	}
	r, err := rendering.Render(md, tuilite.StyleB)
	if err != nil {
		slog.Error("rend", "err", err)
	} else {
		md = r
	}
	m.viewport.SetContent(md)
	if m.Stickybottom {
		m.viewport.GotoBottom()
	}
}

func (m *model) gotoPage3() {
	js := string(ncode.JSONIndent(m.mostRecentResponse))
	md := "```json\n" + js + "\n```\n"
	md += fmt.Sprintf("\n(%d chars)\n", len(m.mostRecentResponse.Message.Content))
	if m.mostRecentResponse.Usage != nil {
		md += fmt.Sprintf("\n(%d tokens)\n", *m.mostRecentResponse.Usage.TotalTokens)
	}

	r, err := rendering.Render(md, tuilite.StyleB)
	if err != nil {
		slog.Error("rend", "err", err)
	} else {
		md = r
	}
	m.viewport.SetContent(md)
	if m.Stickybottom {
		m.viewport.GotoBottom()
	}
}

func (m *model) gotoPage4() {
	m.viewport.SetContent(m.mostRecentSystemPrompt)
	if m.Stickybottom {
		m.viewport.GotoBottom()
	}
}
