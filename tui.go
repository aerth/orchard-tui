package main

import (
	"fmt"
	"hash/fnv"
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
	"github.com/aerth/orchard-tui/pkg/chatmodel"
	"github.com/aerth/orchard-tui/pkg/mutato"
	"github.com/aerth/orchard-tui/pkg/renderingv2"
	"github.com/aerth/orchard-tui/pkg/tuilite"
)

func initialModel(ocfg orchard.Config, convo mllm.ChatMessages) model {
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
		Stickybottom: false,
		hasDarkBG:    global.hasDarkBG,
		renderer:     renderingv2.NewRenderer(global.hasDarkBG, 80),
		fold:         map[string]bool{},
		mutators:     mutato.New(),
		//	Size:         Size{Width: 80, Height: 25},
	}
	if global.plainStart {
		x.renderer.ToggleMarkdown()
	}
	x.initialize()
	var _ tea.Model = x
	return x
}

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

func getRR(convo mllm.ChatMessages, width int, isEmoji bool, isblink bool, reverse bool, nimage int) string {
	if width == 0 {
		return ""
	}
	totaltokens := 0
	convosize := len(convo)
	if i := convo.RIndexFunc(func(cm mllm.ChatMessage) bool { return cm.Usage != nil }); i > 0 {
		x := convo[i].Usage
		if x.TotalTokens != nil {
			totaltokens = *x.TotalTokens
		}
	}
	suf := fmt.Sprintf("[%d][%d tokens]", convosize, totaltokens)
	if nimage != 0 {
		suf += fmt.Sprintf(" [%d image]", nimage)
	}
	if len(suf) >= width {
		return ""
	}
	rolemap := renderedRoleMap(isEmoji, isblink)
	l := (width / 2) - 1 - len(suf)
	if l < 0 {
		// no room
		return ""
	}
	recentroles := make([]string, min(l, len(convo))) // width/2 for emoji
	l = len(recentroles)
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

const (
	pl1 = ">  Send a message. Ctrl+Q to quit. Shift+Tab to toggle markdown. Try /help"
	pl2 = ">  Waiting for agent... Press Ctrl+C to halt this run."
)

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
	startupDoPoptop    bool        // useful but...
	startupDoResumeMsg bool = true // useful ctx for agent to know yesterday was yesterday, default on

	useRandomPrompt bool = os.Getenv("ORCHARD_RANDOM_PROMPT") == "1" // useful for lazy testers. does not reload in [reloadEnv]
	altScreen       bool
	_               = useRandomPrompt
)

func init() {
	reloadEnv() // to deduplicate
}

func reloadEnv() {
	startupDoPoptop = os.Getenv("ORCHARD_POPTOP") == "1"
	startupDoResumeMsg = os.Getenv("ORCHARD_NO_RESUME") == ""
	altScreen = os.Getenv("ORCHARD_ALTSCREEN") == "1"
}

func (m *model) initialize() {
	if len(m.messages) != len(m.convo) {
		panic("messages and convo size must be synchronized")
	}
	topTime := m.convo.Top().CreatedAt // if convo, accurate top time regardless of pop
	if len(m.convo) != 0 && startupDoPoptop {
		// minus
		if top := m.convo.Top(); top.Role == "user" {
			m.textarea.InsertString(top.Content)
			m.convo = m.convo[:len(m.convo)-1]          // shrink
			m.messages = m.messages[:len(m.messages)-1] // shrink
		}
	}
	if len(m.convo) != 0 && startupDoResumeMsg {
		// add
		m.appendConvoMessage(*mllm.Message{
			Role:    "user",
			Content: fmt.Sprintf("(automated system message) The conversation has resumed after %s since the most recent message.", time.Since(topTime).Truncate(time.Second)),
		}.ToThreadMessage("", m.ocfg.E.ThreadID), "")
		m.renderConvo(false, "initialize")
	}
	if len(m.convo) != 0 {
		if top := m.convo.TopRole("assistant"); top.Usage != nil {
			m.mostRecentUsage = top.Stats
		}
	}
	m.viewport.GotoBottom()
	//if useRandomPrompt && m.textarea.Length() == 0 {
	//	m.textarea.InsertString(randomPrompt())
	//}
}

// Init see [model.View]
func (m model) Init() tea.Cmd {
	wd, _ := os.Getwd()
	return tea.Batch(textarea.Blink,
		tea.RequestBackgroundColor,
		tea.RequestCursorColor,
		tea.RequestForegroundColor,
		//	tea.RequestWindowSize, // auto
		tea.RequestTerminalVersion,
		tuilite.SendMessage(tuilite.TickMsg{D: time.Millisecond * 600}),
		newInitMessage(m.ocfg.E, wd, m.ocfg.Think, len(m.convo)),
	)
}

func newInitMessage(e mllm.E, wd string, think any, nconvo int) tea.Cmd {
	x := think
	str := fmt.Sprintf("%v", x)
	if x == nil {
		str = "(default)"
	}
	return tuilite.SendMessage(fmt.Sprintf(
		"Welcome:\n  Model: %s\n  Provider: %s\n  Think: %s\n  Working Dir: %s\n  Thread: %s\n  Convo: %d messages\n  Orchard TUI: %s",
		e.Model, e.Host.Host, str, wd, e.ThreadID, nconvo, version))
}

func (m model) regenRR() tea.Msg {
	nimage := len(m.pendingAttachImages) + len(m.pendingAttachImageBytes)
	rr := getRR(m.convo, m.Size.Width, true, m.isblinking, true, nimage)
	if rr != "" {
		rr, _, _ = strings.Cut(rr, "\n") // single line
	}
	rr += "\n"
	return NewRR(rr)
}

type NewRR string

// see [model.View]
func (m *model) UpdateViewport(msg any, key string) (model, tea.Cmd) {
	switch key {
	case "up", "down", "pgup", "pgdown", "mouseup", "mousedown", "wheelup", "wheeldown":
		m.viewport, _ = m.viewport.Update(msg)
		m.updateVisualYOffset()
		m.mkview()
		return *m, nil
	}
	switch msg.(type) {
	case struct{}:
		m.viewport, _ = m.viewport.Update(msg)
		m.updateVisualYOffset()
		m.mkview()
		return *m, nil
	}
	typ, _, _ := strings.Cut(fmt.Sprintf("%T", msg), ".")
	switch typ {
	case "tea", "cursor": // mouse cursor events
		m.viewport, _ = m.viewport.Update(msg)
		m.updateVisualYOffset()
		m.mkview()
		return *m, nil
	}
	slog.Error("should not have sent viewport update", "typ", fmt.Sprintf("%T", msg), "x", key)
	return *m, nil
}

func (m *model) UpdateBoth() (model, tea.Cmd) {
	msg := struct{}{}
	var cmd tea.Cmd
	_, cmd = m.UpdateTextarea(msg)
	_, _ = m.UpdateViewport(msg, "") // cmd is always nil
	return *m, cmd
}

func (m *model) UpdateTextarea(msg any) (model, tea.Cmd) {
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
	if m.textarea.Height() != h1 {
		m.Size.Dirty = true // faster than resizing in this frame
	}
	m.updateSlashOverlay() // live slash-command completion popup
	return *m, tea.Batch(cmd)
}

func (m *model) resizer(full bool) {
	//slog.Debug("resizing", "full", full, "size", m.Size)
	t1 := time.Now()
	m.viewport.SetWidth(m.Size.Width - m.SidebarWidth)
	m.textarea.SetWidth(m.Size.Width - m.SidebarWidth)
	ta := m.textarea.Height()
	ovh := m.slash.overlay(m.textarea.Value()).Height() // completion popup rows
	//slog.Info("resizer", "win", m.Size.Height, "ta", ta, "vp", m.Size.Height-1-ta, "msize", m.Size)
	m.viewport.SetHeight(m.Size.Height - 1 - ta - ovh)
	if d := time.Since(t1); d > time.Millisecond*600 {
		slog.Warn("slow resize before UpdateWidth", "d", d.String()) // nope
	}
	t2 := time.Now()
	//rendering.UpdateWidth(m.hasDarkBG, msg.Width-10)
	m.renderer.SetDarkBG(m.hasDarkBG)
	if d := time.Since(t1); d > time.Millisecond*600 {
		slog.Warn("slow resize before render", "d", d.String(), "d2", time.Since(t2).String()) // this one
	}
	m.renderConvo(full, "resizer")
}

var (
	RightPad            = 0
	isdebugging         = os.Getenv("ORCHARD_TUI_DEBUG") != ""
	isdebuggingViewport = os.Getenv("ORCHARD_TUI_DEBUG_VIEWPORT") != ""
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
	if isdebuggingViewport { // keep for debugging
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
	//st := ta.Styles()
	//st.Focused.CursorLine = lipgloss.NewStyle()
	//	st.Cursor.Color = lipgloss.Color("8")
	//	st.Focused.Text = lipgloss.NewStyle().Foreground(lipgloss.Color("8"))
	//	st.Focused.Placeholder = st.Focused.Text
	ta.Blur()
	ta.Prompt = "> "
	ta.CharLimit = 0
	ta.MinHeight = 1
	ta.DynamicHeight = true

	// Remove cursor line styling
	// s := ta.Styles()
	// s.Focused.CursorLine = lipgloss.NewStyle()
	// ta.SetStyles(s)

	ta.ShowLineNumbers = false
	ta.KeyMap.InsertNewline.SetEnabled(false)

	return ta
}

type model struct {
	viewportView string
	viewport     viewport.Model    // customize in [NewViewport]()
	textarea     textarea.Model    // customized in [NewTextarea]()
	messages     []string          // TODO: rename to rendered
	convo        mllm.ChatMessages // convo is list of chat-or-ui messages
	// lineMap maps viewport visual line index to convo index, for mouse-click folding.
	// Populated in renderConvo; nil when fold is unavailable.
	lineMap             []int
	yOffsetVisual       int // tracks visual (soft-wrapped) Y offset for fold clicks
	latestRenderedIndex int
	// foldTargetIndex is the convo index to scroll to after a fold toggle
	// (-1 = none pending). Set in toggleFoldAt, consumed in renderConvo.
	foldTargetIndex int
	// renderCache caches rendered message strings keyed by message ID.
	// A key includes a hash of the message content, fold state, and config
	// so cache entries invalidate automatically when anything changes.
	renderCache map[string]string
	// renderCacheKeys stores the keys used for each message index,
	// enabling cache invalidation when messages change.
	renderCacheKeys []string

	startAt int // for keeping old messages visible in ui but not using in requests

	// mutators is the Mutation Hook chain (pkg/mutato). Currently only
	// exercised by /truncate, which is the deliberate cache-bust point.
	mutators *mutato.Manager

	page  int
	page5 tea.Model

	err      error
	ocfg     *orchard.Config
	threadID uuid.UUID
	userName string // bob

	Stickybottom bool

	rr string // one line
	// state

	nextCmd tea.Cmd

	pendingAttachImageBytes [][]byte // TODO: use this instead of paths
	pendingAttachImages     []string // TODO: read file immediately, use Bytes instead
	mostRecentRequest       *mllm.ChatRequest
	mostRecentResponse      *mllm.ChatResponse
	mostRecentSystemPrompt  string
	mostRecentUsage         mllm.Stats // has Usage and Timings pointers
	hasDarkBG               bool
	renderer                *renderingv2.Renderer
	fold                    map[string]bool
	slash                   slashCompletion // live tab-completion state for /commands
	recentroles             []string
	isblinking              bool
	latestUpdate            any

	Size         Size
	SidebarWidth int
}

var Errorf = stackerr.Errorf

func (m *model) Reconfig(fn func(e *mllm.E, ocfg *orchard.Config) (string, error)) model {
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

var pages = [1024]string{
	// 0: "home",
	1: "chat",
	2: "recent request",
	3: "recent response",
	4: "recent sticky system prompt",
	5: "message ids", // [model.gotoPage5]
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
	m.renderConvo(false, "added aux message")
	return *m
}

func RemoveEmpty(v mllm.ChatMessage) bool {
	return v.IsEmpty()
}

//func (m *model) printstack() {
//	m.WithTextMessage(string(debug.Stack()))
//}

func (m *model) renderAll() {
	if m.renderCache == nil {
		m.renderCache = make(map[string]string)
		m.renderCacheKeys = make([]string, len(m.convo))
	}
	// Rebuild cache keys if conversation length changed
	if len(m.renderCacheKeys) != len(m.convo) {
		m.renderCacheKeys = make([]string, len(m.convo))
		m.renderCache = make(map[string]string)
	}
	cfg := m.renderer.Config()
	for i := range m.convo {
		rm := renderingv2.Convert(m.convo[i])
		rm.Folded = m.fold[m.convo[i].MessageID.String()]
		// Build cache key from message content hash + fold state + config
		key := m.messageCacheKey(rm, cfg)
		// Check cache
		if cached, ok := m.renderCache[key]; ok && m.renderCacheKeys[i] == key {
			m.messages[i] = cached
			continue
		}
		// Render and cache
		m.messages[i] = m.renderer.Render(rm)
		m.renderCache[key] = m.messages[i]
		m.renderCacheKeys[i] = key
	}
}

// messageCacheKey builds a unique key for a rendered message based on its
// content, fold state, and current config. This allows cache invalidation
// when any relevant field changes.
func (m *model) messageCacheKey(rm renderingv2.RenderedMessage, cfg renderingv2.Config) string {
	// Use a simple hash combining relevant fields
	h := fnv.New64a()
	writeField := func(s string) {
		_, _ = h.Write([]byte(s))
		_, _ = h.Write([]byte{'|'})
	}
	writeField(rm.ID)
	writeField(rm.Role)
	writeField(rm.From)
	writeField(rm.Thinking)
	writeField(rm.Content)
	writeField(rm.ToolOut)
	writeField(rm.Usage)
	writeField(rm.Aux)
	writeField(rm.Pending)
	if rm.Folded {
		writeField("FOLDED")
	}
	if cfg.HideThink {
		writeField("HIDETHINK")
	}
	if cfg.HideToolCalls {
		writeField("HIDETOOLCALLS")
	}
	if cfg.HideToolOut {
		writeField("HIDETOOLOUT")
	}
	if cfg.HideUsageStats {
		writeField("HIDEUSAGE")
	}
	if cfg.TruncateLogToolOutChars != 0 {
		writeField(fmt.Sprintf("TRUNC%d", cfg.TruncateLogToolOutChars))
	}
	return fmt.Sprintf("%x", h.Sum(nil))
}

func (m *model) renderConvo(full bool, reason string) {
	full = full || m.latestRenderedIndex < 1
	if reason != "ui frag" {
		slog.Info("rendering", "full", full, "reason", reason)
	}
	if full && isdebugging {
		slog.Info(string(debug.Stack()))
	}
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
		m.renderAll()
		m.latestRenderedIndex = len(m.convo) - 1
	} else {
		l := len(m.convo)
		if m.latestRenderedIndex >= l {
			m.latestRenderedIndex = l - 1
		}
		cfg := m.renderer.Config()
		for i := m.latestRenderedIndex; i < l; i++ {
			rm := renderingv2.Convert(m.convo[i])
			rm.Folded = m.fold[m.convo[i].MessageID.String()]
			// Check cache for this message
			key := m.messageCacheKey(rm, cfg)
			if cached, ok := m.renderCache[key]; ok {
				m.messages[i] = cached
				continue
			}
			m.messages[i] = m.renderer.Render(rm)
			m.renderCache[key] = m.messages[i]
		}
		m.latestRenderedIndex = l - 1
	}
	t3 = time.Now()
	m.buildLineMap()
	// Remember scroll position before replacing content: SetContent
	// can transiently mis-report position while content grows, so
	// sticky-bottom must be restored from the pre-set state.
	wasAtBottom := m.viewport.AtBottom()
	m.viewport.SetContent(strings.Join(m.messages, "\n"))
	if m.foldTargetIndex >= 0 {
		// Scroll the just-folded/unfolded message to the TOP of the
		// viewport (like clicking a line number in an editor). lineMap
		// is already in visual (soft-wrapped) row space, so use its
		// value directly as the YOffset.
		if m.foldTargetIndex < len(m.lineMap) {
			y := m.lineMap[m.foldTargetIndex]
			// when the whole conversation fits (short content), keep the
			// target fully visible: SetYOffset clamps to maxYOffset, so
			// pull the target back if the clamp moved it out of view.
			if vpH := m.viewport.Height(); vpH > 0 {
				if total := m.viewport.TotalLineCount(); total <= vpH {
					y = min(y, max(0, total-vpH))
				}
			}
			m.viewport.SetYOffset(y)
		}
	} else if m.Stickybottom || wasAtBottom {
		// Stickybottom can lag a frame behind the actual scroll state
		// (e.g. right after SetContent grew the content), so fall back
		// to the pre-content position we recorded above.
		m.Stickybottom = true
		m.viewport.GotoBottom()
	}
}

// buildLineMap populates m.lineMap so viewport line indices can be mapped
// back to conversation message indices (for mouse-click fold toggling).
// It accounts for soft-wrapping: each message's lines are wrapped to the
// viewport width and each wrapped row maps back to that message.
func (m *model) buildLineMap() {
	width := m.viewport.Width()
	if width <= 0 {
		width = 80
	}
	n := len(m.messages)
	m.lineMap = make([]int, 0, n*2)
	for i, msg := range m.messages {
		for line := range strings.SplitSeq(msg, "\n") {
			w := lipgloss.Width(line)
			rows := max((w+width-1)/width, 1)
			for range rows {
				m.lineMap = append(m.lineMap, i)
			}
		}
		if i < n-1 {
			// messages are joined with "\n"; the separator line
			// maps to the preceding message
			m.lineMap = append(m.lineMap, i)
		}
	}
}

func (m *model) mkview() {
	m.viewportView = m.viewport.View() // SLOW 28ms?
}

// updateVisualYOffset syncs yOffsetVisual with the viewport's current position.
// This tracks where we are in the visual (soft-wrapped) line space for fold clicks.
func (m *model) updateVisualYOffset() {
	m.yOffsetVisual = m.viewport.YOffset()
}

// toggleFoldAt toggles the fold state of the message at the given terminal
// row (y). Clicks above the viewport content area are ignored. When the
// clicked message is found, its fold state is flipped and the conversation
// is fully re-rendered.
func (m *model) toggleFoldAt(x, y int) (model, tea.Cmd) {
	// DEBUG: report what we know when a click arrives
	slog.Info("fold click", "x", x, "y", y, "vpH", m.viewport.Height(), "vpW", m.viewport.Width(),
		"vpYOff", m.viewport.YOffset(), "yOffVisual", m.yOffsetVisual,
		"convoLen", len(m.convo), "msgsLen", len(m.messages), "lineMapLen", len(m.lineMap),
		"page", m.page, "sticky", m.Stickybottom, "atBottom", m.viewport.AtBottom())
	if len(m.lineMap) == 0 || len(m.convo) == 0 || m.page > 1 {
		return *m, nil
	}
	// The viewport is rendered first (top of screen), then the status
	// line (rr) and textarea below. Clicks at/below the viewport bottom
	// (status line, textarea) are ignored.
	vpH := m.viewport.Height()
	if y >= vpH {
		return *m, nil
	}
	// Mouse click y is relative to the viewport's top edge, so it maps
	// directly onto lineMap (which spans all content lines, including
	// soft-wrapped ones). Do NOT subtract the scroll offset here: the
	// viewport renders the same visible rows regardless of scroll, and
	// convoIndexAtLine adds the document offset back when indexing.
	line := y
	_ = x // fold applies to whole message regardless of column
	ci := m.convoIndexAtLine(line)
	if ci < 0 || ci >= len(m.convo) {
		return *m, nil
	}
	id := m.convo[ci].MessageID.String()
	m.fold[id] = !m.fold[id]
	// Remember the clicked message so we can scroll it back into view
	// after the re-render changes line heights (folding shrinks
	// content above, which shifts the view otherwise).
	m.foldTargetIndex = ci
	slog.Info("toggled fold", "msg", id, "role", m.convo[ci].Role, "convoIdx", ci)
	m.renderConvo(true, "toggled fold")
	m.foldTargetIndex = -1
	return *m, nil
}

// convoIndexAtLine maps a viewport content line index to a conversation
// index using m.lineMap (built in renderConvo).
func (m *model) convoIndexAtLine(line int) int {
	if line < 0 || len(m.lineMap) == 0 {
		return -1
	}
	// line is screen-relative (0 = first visible line); add the viewport's
	// YOffset to get the absolute document line before indexing lineMap.
	abs := line + m.viewport.YOffset()
	if abs >= len(m.lineMap) {
		// click beyond last mapped line maps to last message
		return len(m.lineMap) - 1
	}
	return m.lineMap[abs]
}

// gotoPage1 full re-render
func (m *model) gotoPage1() {
	m.page = 1
	m.renderConvo(true, "page switch")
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
	case 5:
		m.textarea.Blur()
		m.gotoPage5()

	}
}

func (m *model) gotoPage2() {
	m.page = 2
	js := string(ncode.JSONIndent(m.mostRecentRequest))
	// req
	mostRecentRequestJS := "```json\n" + js + "\n```\n"
	if m.mostRecentRequest != nil {
		mostRecentRequestJS += fmt.Sprintf("\n(%d messages)\n", len(m.mostRecentRequest.Messages))
	}

	// grab tokens from resp
	if m.mostRecentUsage.Usage != nil {
		mostRecentRequestJS += fmt.Sprintf("\n(%d tokens)\n", *m.mostRecentUsage.Usage.TotalTokens)
	}
	rend := renderingv2.NewRenderer(m.hasDarkBG, 80)
	mostRecentRequestJS = rend.RenderString(mostRecentRequestJS)
	m.viewport.SetContent(mostRecentRequestJS)
}

func (m *model) gotoPage3() {
	m.page = 3
	js := string(ncode.JSONIndent(m.mostRecentResponse))
	mostRecentResponseJS := "```json\n" + js + "\n```\n"
	if m.mostRecentResponse != nil {
		mostRecentResponseJS += fmt.Sprintf("\n(%d chars)\n", len(m.mostRecentResponse.Message.Content))
		if m.mostRecentResponse.Usage != nil {
			mostRecentResponseJS += fmt.Sprintf("\n(%d tokens)\n", *m.mostRecentResponse.Usage.TotalTokens)
		}
	}

	rend := renderingv2.NewRenderer(m.hasDarkBG, 80)
	mostRecentResponseJS = rend.RenderString(mostRecentResponseJS)
	m.viewport.SetContent(mostRecentResponseJS)
}

func (m *model) gotoPage4() {
	m.page = 4
	m.viewport.SetContent(m.mostRecentSystemPrompt)
}

func (m *model) gotoPage5() {
	m.page = 5
	m.page5 = chatmodel.M{Convo: slices.Clone(m.convo), Config: *m.ocfg, I: 0}
}

// updatePage used in [model.Update]
func (m *model) updatePage(msg any) (model, tea.Cmd) {
	switch m.page {
	case 5:
		var cmd tea.Cmd
		// [chatmodel.M.Update]
		if m.page5 == nil {
			m.gotoPage1()
			return *m, nil
		}
		m.page5, cmd = m.page5.Update(msg)
		if m.page5 == nil {
			m.gotoPage1()
			return *m, nil
		}
		return *m, cmd
	}
	return *m, nil
}

// [model.View]
func (m *model) viewPage() tea.View {
	switch m.page {
	default:
		return m.viewPage1()
	case 5:
		if m.page5 == nil {
			m.page = 1
			m.gotoPage1()
			return m.viewPage1()
		}
		return m.page5.View()
	}
}
