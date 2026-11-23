package main

// A simple program demonstrating the text area component from the Bubbles
// component library.

import (
	"context"
	_ "embed"
	"errors"
	"flag"
	"fmt"
	"io"
	"log"
	"log/slog"
	"math/rand"
	"net"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"runtime/debug"
	"slices"
	"strings"
	"syscall"
	"time"
	"uuid"

	"charm.land/bubbles/v2/cursor"
	"charm.land/bubbles/v2/textarea"
	"charm.land/bubbles/v2/viewport"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/aerth/mostly/godotenv"
	"github.com/aerth/mostly/mllm"
	"github.com/aerth/mostly/ncode"
	"github.com/aerth/mostly/stackerr"
	"github.com/aerth/orchard"
	"github.com/aerth/orchard-tui/pkg/persistence"
	"github.com/aerth/orchard-tui/pkg/rendering"
	"github.com/aerth/orchard-tui/pkg/roles"
	"github.com/aerth/orchard-tui/pkg/tuilite"
	"github.com/aerth/orchard-tui/pkg/welcomepage"
	"github.com/aerth/orchard/pkg/builtintools"
	"github.com/aerth/orchard/pkg/compactor"
	"github.com/aerth/orchard/pkg/toolboxes"
	"github.com/aerth/orchard/pkg/visions"
	"gorm.io/gorm"
)

type (
	NewAppendMessage mllm.ChatMessage
	Frag             struct {
		ID    uuid.UUID
		M     mllm.ChatMessage
		Done  bool
		Usage *mllm.Usage
	}
)

//go:embed logo.txt
var logo string

//go:embed flags.txt
var flagstxt string

//go:embed docs/helpflags.md
var helpflags string

//go:embed docs/helpslash.md
var helpslash string

var welcomemessage = logo + "\n\n\nWelcome to Orchard AI (Beta)\n" +
	`
Copyright (c) 2026 aerth

All Rights Reserved.

The above copyright notice and this permission notice shall be included in all
copies or substantial portions of the Software.

THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE
SOFTWARE.` +
	"\n--------\nFlags:\n" + flagstxt +
	"\n--------\nWARNING!! This program is dangerous!" +
	"\n--------\nSource Code: https://github.com/aerth/orchard" +
	""

var warningmessage = "\n\n" + helpmode + "\n\n"

func init() {
	welcomepage.SetWelcomeMessage(welcomemessage + "\n" + warningmessage)
}

var helpmode = "Keybinds: ctrl+c/esc: cancel, ctrl+q: quit, shift+enter: newline, shift+tab: toggle render, enter: send"

var programOptions = []tea.ProgramOption{
	tea.WithoutSignalHandler(),
}

var global = struct {
	gdbx gorm.CreateInterface[mllm.ChatMessage] // for [orchard.Config.DB]
	gdb  *gorm.DB                               // for closer

	lastsent  time.Time     // to buffer before sending to UI
	SendFunc  func(tea.Msg) // [tea.Program.Send]
	cancelGen func(error)   // cancel latest gen, replaced by [startGen]
	Refresh   time.Duration
	envFile   string // cmdline flag, may be 'none'
	role      string // to read ./roles/match*.md
	Config    orchard.Config
}{
	cancelGen: func(error) {},
	Refresh:   time.Second / 3,
}

var (
	version             = "0.0.x"
	gitcommit           = ""
	_         tea.Model = model{}
)

func randomPrompt() string {
	a := []string{
		"What directory are we in?",
		"Hi",
		"Hello",
		"What tools are available? Give names and descriptions, no markdown no filler",
	}
	return a[rand.Intn(len(a))]
}

func tilde(s string) string {
	s = strings.Replace(s, "~/", os.ExpandEnv("$HOME")+"/", 1)
	return os.ExpandEnv(s)
}

func toolboxesLoad(dirsfull string) (mllm.Tools, error) {
	tools := orchard.AllTools
	dirs := strings.SplitSeq(dirsfull, ":")

	for dir := range dirs {
		dir = strings.TrimSpace(dir)
		dir = tilde(dir)
		if len(dir) == 0 {
			continue
		}
		box, err := toolboxes.NewToolboxFS(dir)
		if err != nil {
			return tools, stackerr.Errorf("error loading toolbox %q: %w", dir, err)
		}
		boxtools := box.AllTools()
		boxname := filepath.Base(dir)
		slog.Debug("loaded toolx", "n", len(boxtools), "box", boxname, "tools", boxtools.Names())
		tools = append(tools, boxtools...) // TODO: categorize? (web.search_web, basic.read_file_v2)
	}
	return slices.DeleteFunc(tools, IsNotAllowedTool), nil
}

var sloglvl = new(slog.LevelVar)

// Flags for TUI/Session see [global]
func Flags(dbfile *string, smoketest *bool) {
	flag.StringVar(&global.envFile, "e", global.envFile, "use a different env file (or 'none') instead of ~/.config/orchard/env")

	if dbfile != nil {
		flag.StringVar(dbfile, "db", *dbfile, "path to sqlite db file (optional, for persistence. in-memory usage: \"file::memory:?cache=shared\")")
	}
	//flag.BoolVar(&addbash, "bash", addbash, "add the default bash tool even when using toolbox tools")
	flag.Func("guardian-allow", "additional text to help bash guardian identify allowed commands, may be used multiple times", func(s string) error {
		builtintools.AddGuardPrompt(s)
		return nil
	})
	mllm.DefaultFrom = "Orchard"
	flag.StringVar(&mllm.DefaultFrom, "bot-name", mllm.DefaultFrom, "bot name used in some places")
	flag.StringVar(&global.Config.UserName, "user-name", global.Config.UserName, "user name used in some places")
	flag.BoolFunc("no-bash", "remove bash tool, only use toolboxes", func(s string) error {
		orchard.AllTools = nil
		return nil
	})
	if smoketest != nil {
		flag.BoolVar(smoketest, "smoke", *smoketest, "say hello, list tools available, and exit (no tool calling)")
	}
	flag.BoolFunc("version", "show version info", func(s string) error {
		fmt.Println(version)
		fmt.Println(gitcommit)
		os.Exit(1)
		return nil
	})
	flag.Func("tool", "add one or comma/space-separated list of tools to be allowed. may be used multiple times.", func(toolName string) error {
		toolName = strings.ReplaceAll(toolName, ",", " ")
		approvals.allowedToolNames = append(approvals.allowedToolNames, strings.Fields(toolName)...)
		return nil
	})
	flag.Func("require-confirm", "add one or comma/space-separated list of tools to be allowed but confirmation is needed. may be used multiple times.", func(toolName string) error {
		toolName = strings.ReplaceAll(toolName, ",", " ")
		approvals.allowedToolNames = append(approvals.allowedToolNames, strings.Fields(toolName)...)
		approvals.needsApprovals = append(approvals.needsApprovals, strings.Fields(toolName)...)
		return nil
	})
}

func isLocal(s string) bool {
	if net.ParseIP(s).String() == s {
		return true
	}
	if strings.Contains(s, ".home.arpa") {
		return true
	}
	if strings.Contains(s, "localhost") {
		return true
	}
	return false
}

//go:embed embed/project_info.bash
var projectget string

func runBashInfo() (string, error) {
	// const projectget = `echo "Current Project Info"; date; set -x; tree -L2; find ./pytools ./pkg ./cmd -name '*.py' -or -name '*.go' ; bat --style=+header --style=+header-filename --decorations=always --paging=never --wrap=never --terminal-width=60  README.md; git log -n 3; scc`
	out, err := exec.Command("bash", "-c", projectget).Output()
	if err != nil {
		slog.Error("system prompt issue", "err", err)
		return "", nil
	}
	return string(out), err
}

func main() {
	mllm.DefaultWriter = io.Discard
	mllm.DefaultOptions.Debug = 0
	sloglvl.Set(slog.LevelDebug)
	var dbfile string
	var smoketest bool
	log.SetFlags(0)
	mllm.Flags()
	compactor.Flags()
	orchard.Flags(sloglvl)
	Flags(&dbfile, &smoketest)
	flag.Parse() // orchard flags might change dir
	loadEnv()
	start(dbfile, smoketest)
}

func loadEnv() {
	// load missing env
	if global.envFile == "" {
		envfile := os.ExpandEnv("${XDG_CONFIG_HOME}/orchard/env")
		if _, err := os.Stat(envfile); err != nil {
			if x := os.ExpandEnv("${HOME}/.config/orchard/env"); x != envfile {
				envfile = x
				if _, err = os.Stat(envfile); err != nil {
					envfile = ""
				}
			}
		}
		global.envFile = envfile
	}
	if global.envFile != "" && global.envFile != "none" {
		if err := godotenv.Load(global.envFile); err != nil {
			if !errors.Is(err, os.ErrNotExist) {
				log.Fatalf("dot env: %+v", err)
			}
		}
		global.envFile = "" // :)
	}
}

func loadTools() mllm.Tools {
	var tools mllm.Tools
	dirs := os.Getenv("ORCHARD_TOOLS")
	var err error
	if tools, err = toolboxesLoad(dirs); err != nil {
		slog.Error("load toolboxes", "err", err)
		return nil
	}
	tools = slices.DeleteFunc(tools, IsNotAllowedTool)
	return tools
}

func start(dbfile string, smoketest bool) {
	wd, err := os.Getwd()
	if err != nil {
		log.Fatalf("getwd: %+v", err)
	}
	// test env quick first
	client := mllm.Default()
	if err := client.ValidateConfig(nil); err != nil {
		log.Fatalf("%+v", stackerr.Errorf("%w", err))
	}
	if mllm.DefaultThread == uuid.Nil() {
		mllm.DefaultThread = mllm.ThreadHasher(wd) // use hash(currentdir) as thread uuid
	}
	if s := os.Getenv("ORCHARD_DB"); s != "" && dbfile == "" {
		dbfile = tilde(s)
		// make parent directory for sqlite file
		err := os.MkdirAll(filepath.Dir(dbfile), 0o750)
		if err != nil {
			log.Fatalf("could not make directory for sqlite db: %+v", err)
		}
		slog.Info("using ORCHARD_DB", "path", dbfile, "from", s)
	}
	if dbfile != "" {
		db := persistence.Opendb(dbfile) // open sqlite file
		global.gdb = db
		global.gdbx = gorm.G[mllm.ChatMessage](global.gdb)
	}
	tools := loadTools() // scan toolbox dir
	if err := main2(tools, smoketest); err != nil {
		if !errors.Is(err, ErrConfig) {
			slog.Error("fatal", "err", err)
		} else {
			fmt.Println("Example: LLM_HOST='https://ollama.home.arpa/v1/chat/completions'  LLM_MODEL=gemma4:12b LLM_API_KEY=12345")
		}
		os.Exit(1)
	}
}

func getnames(tools mllm.Tools) []string {
	names := make([]string, len(tools))
	for i := range tools {
		names[i] = tools[i].GetName()
	}
	return names
}

var (
	ErrConfig  = errors.New("bad config")
	cancelchan = make(chan os.Signal, 10)
)

func main2(tools mllm.Tools, smoketest bool) error {
	ocfg := global.Config
	ocfg.E = mllm.Default()
	ocfg.DB = global.gdbx
	ocfg.Toolbox = tools
	ocfg.PromptSuffix = "We are in a TUI that renders markdown nicely for the user."
	ocfg.SystemPromptFunc = func(sc orchard.StateConfig) (string, error) {
		s, err := ocfg.DefaultSystemPrompt(sc)
		if err != nil {
			return s, err
		}
		if len(sc.SkillNames) != 0 {
			return s, err
		}
		if sc.Role != "" {
			return s, err
		}
		if _, err = os.Stat(".git"); err != nil {
			return s, nil
		}
		s2, err := runBashInfo()
		if err != nil {
			slog.Error("runBashInfo for system prompt", "err", err)
			return s, nil
		}
		return s + "\n" + s2, nil
	}
	mllm.DefaultKeepAlive = -1
	if !isLocal(ocfg.E.Host.Host) {
		mllm.DefaultKeepAlive = 0
	}
	// rendered
	fmt.Println(welcomepage.Welcomemodel{}.View().Content)
	if global.gdbx == nil {
		fmt.Println("Persistence is disabled (use -db flag for sqlite)")
	}
	fmt.Println()
	toolnames := getnames(tools)
	var convo mllm.ChatMessages
	if ocfg.DB != nil {
		got, err := ocfg.GormThreadReader(context.TODO(), ocfg.E.ThreadID)
		if err != nil {
			slog.Warn("thread reader", "err", err)
		}
		got = slices.DeleteFunc(got, func(v mllm.ChatMessage) bool {
			return v.IsBlank() && v.Aux == nil
		})
		if len(got) != 0 {
			convo = got
		}
		username := global.Config.UserName
		botname := global.Config.E.From
		for i := range convo {
			needsUpdate := false
			if convo[i].MessageID == uuid.Nil() {
				convo[i].MessageID = uuid.New()
				needsUpdate = true
			}
			if convo[i].From == "" && convo[i].Role != "system" {
				if convo[i].Role == "user" {
					convo[i].From = username
				} else {
					convo[i].From = botname
				}
				needsUpdate = true
			}
			if needsUpdate {
				ctx := context.TODO()
				if _, err := ocfg.DB.Where("created_at = ?", convo[i].CreatedAt).Updates(ctx, convo[i]); err != nil {
					return err
				}
			}
		}
	}
	fmt.Println("model:          ", ocfg.E.Model)
	fmt.Println("think:          ", ocfg.Think)
	fmt.Println("tool keep:", compactor.CompactToolOutputLen)
	fmt.Println("current convo size:", len(convo))
	fmt.Println("max_send:", orchard.GetDefaults().LimitHistory)
	fmt.Println("compress_freq:", compactor.CompactConvoAtLength)
	fmt.Println("tools available:", toolnames)
	if x := approvals.needsApprovals; len(x) != 0 {
		fmt.Println("tools requiring confirmation:", x)
	}
	if len(tools) != len(toolnames) {
		slog.Error("weird", "n", len(tools), "n2", len(toolnames))
		return ErrConfig
	}
	if len(tools) == 0 {
		println("no tools found")
		return ErrConfig
	}
	fmt.Println()
	if len(approvals.allowedToolNames) == 0 || (!slices.Contains(approvals.allowedToolNames, "run_bash")) {
		if os.Getenv("ORCHARD_TOOLS") == "" {
			println("\nTo install tools, clone https://github.com/aerth/orchard-tools\nThen, use ORCHARD_TOOLS=/path/to/otools")
			println("Because no ORCHARD_TOOLS directory is configured, shell confirmation will be required for this session.")
			println("To change this, add explicit flag: ( --tool run_bash ) to proceed without confirmations.")
			for i := range 5 {
				time.Sleep(time.Second * 2)
				fmt.Printf("Starting a \"Hello World\" greeting in %d..\n", 10-(i*2))
			}
			// no script tools. assume first-time user and enable confirmation for run_bash
			// test with -e none
			approvals.needsApprovals = append(approvals.needsApprovals, "run_bash")
		}
		fmt.Println()
	}
	if err := startupcheck(ocfg, os.Stdout); err != nil {
		fmt.Println("Fatal:", strings.ReplaceAll(err.Error(), "\n", " "))
		persistence.Closedb(global.gdb)
		return ErrConfig
	}
	if !smoketest && !mllm.Quiet {
		// log stuff
		logfilename := "/tmp/orchard.json.log"
		logfile, err := os.OpenFile(logfilename, os.O_CREATE|os.O_APPEND|os.O_RDWR, 0o600)
		if err != nil {
			log.Printf("fatal: %v", err)
		}
		defer func() {
			slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stderr, &slog.HandlerOptions{
				AddSource: true,
				Level:     sloglvl,
			})))
			persistence.Closedb(global.gdb)
			if err := logfile.Close(); err != nil {
				println("closing log file", "err", err.Error(), "name", logfilename)
			} else {
				println("closed log file", logfilename)
			}
		}()
		slog.SetDefault(slog.New(slog.NewJSONHandler(logfile, &slog.HandlerOptions{
			AddSource: true,
			Level:     slog.LevelDebug,
		})))
		slog.Info("Hello Orchard")
	} else {
		defer persistence.Closedb(global.gdb)
	}
	p := tea.NewProgram(initialModel(ocfg, convo), programOptions...)
	if p == nil {
		return fmt.Errorf("could not make tea program")
	}
	global.SendFunc = p.Send // does block
	go func() {
		x := 0
		var t1 time.Time
		for sig := range cancelchan {
			global.cancelGen(fmt.Errorf("received signal %s", sig.String()))
			x++
			slog.Error("got signal", "also", len(cancelchan), "x", x)
			if time.Since(t1) > time.Second*10 {
				x = 1
			} else if x > 3 && time.Since(t1) < time.Second*10 {
				slog.Error("too many signals")
				global.SendFunc(tea.QuitMsg{})
			}
			t1 = time.Now()
			go global.SendFunc(sig) // still sending the signal for ui to cancel
		}
	}()
	if smoketest {
		return nil
	}
	fmt.Println("To proceed, press ENTER to open the chat interface.")
	_, _ = os.Stdin.Read([]byte{0})
	signal.Notify(cancelchan, syscall.SIGINT, syscall.SIGHUP, syscall.SIGTERM)
	if _, err := p.Run(); err != nil {
		return fmt.Errorf("%w", err)
	}
	return nil
}

func startupcheck(client orchard.Config, w io.Writer) error {
	ctx := context.TODO()
	//client := orchard.Config{E: mllm.Default()}
	client.Toolbox = nil
	client.E.StreamWriter.Writer = nil
	client.E.Writer = w
	s, err := client.SystemPrompt(client.StateConfig)
	if err != nil {
		return stackerr.Errorf("%w", err)
	}
	if len(s) == 0 {
		return stackerr.Errorf("no prompt template")
	}
	_, err = client.E.Generate(ctx, s,
		"Create a (very) short greeting for the user, as a robot from a different solar system. "+
			"In it, the user should be told to press the ENTER key "+
			"to begin using the Orchard AI Agent system. Markdown OK. No filler text, your output will be used directly. No fencing or preamble.", false)
	if err != nil {
		return stackerr.Errorf("%w", err)
	}
	return nil
}

type model struct {
	viewport viewport.Model
	messages []string
	convo    mllm.ChatMessages // convo is messages. but some are only msg.Aux and no msg.Content,msg.Role.
	startAt  int               // for keeping but not using old historical messages
	textarea textarea.Model
	page     int

	err      error
	ocfg     orchard.Config
	threadID uuid.UUID
	userName string // bob

	Stickybottom bool

	// state

	pendingAttachImages []string
	mostRecentRequest   mllm.ChatRequest
	mostRecentResponse  mllm.ChatResponse
}

// View see [model.Update] [model.Init]
func (m model) View() tea.View {
	m.viewport.FillHeight = false
	viewportView := m.viewport.View()
	//slog.Info("viewport", "size", len(viewportView))
	var v tea.View
	switch m.page {
	case 2:
		v.Content = viewportView
	default:
		v.Content = viewportView + "\n" + m.textarea.View()
	}
	c := m.textarea.Cursor()
	if c != nil {
		c.Y += lipgloss.Height(viewportView)
	}
	v.Cursor = c
	v.AltScreen = false
	v.WindowTitle = "Orchard AI"
	v.MouseMode = tea.MouseModeCellMotion
	return v
}

func initialModel(ocfg orchard.Config, convo mllm.ChatMessages) tea.Model {
	ta := textarea.New()
	ta.Placeholder = "Send a message. Press Ctrl+Q to quit. Shift+Tab to toggle markdown."
	ta.SetVirtualCursor(false)
	ta.Focus() // activate input textarea

	ta.Prompt = "┃ "
	ta.CharLimit = 28000

	ta.SetWidth(30)
	ta.MinHeight = 3
	ta.DynamicHeight = true

	// Remove cursor line styling
	s := ta.Styles()
	s.Focused.CursorLine = lipgloss.NewStyle()
	ta.SetStyles(s)

	ta.ShowLineNumbers = true

	vp := viewport.New(viewport.WithWidth(30), viewport.WithHeight(10))
	vp.KeyMap.Left.SetEnabled(false)
	vp.KeyMap.Right.SetEnabled(false)
	vp.SoftWrap = false

	ta.KeyMap.InsertNewline.SetEnabled(false)

	if mllm.DefaultThread == uuid.Nil() {
		slog.Error("nil thread ID")
		return nil
	} else {
		slog.Info("welcome thread", "id", mllm.DefaultThread)
	}
	//var convo mllm.ChatMessages
	ocfg.E.PreRequest = func(request *mllm.ChatRequest) error {
		if request == nil {
			return nil
		}
		var req mllm.ChatRequest = *request
		req.Messages = slices.Clone(req.Messages)
		// TODO copy ChatRequest
		go global.SendFunc(req) // for the "most recent request" view
		return nil
	}

	// add previous convo to view
	if len(convo) != 0 {
		topTime := convo.Top().CreatedAt
		if top := convo.Top(); top.Role == "user" {
			ta.InsertString(top.Content)
			convo = convo[:len(convo)-1]
		}
		if len(convo) != 0 {
			convo = append(convo, *mllm.Message{Role: "user", Content: fmt.Sprintf("The conversation has resumed after %s since the most recent message.", time.Since(topTime).Truncate(time.Second))}.ToThreadMessage("", ocfg.E.ThreadID))
		}
	}
	if ta.Length() == 0 && len(convo) == 0 {
		ta.InsertString(randomPrompt())
	}
	x := model{
		textarea:     ta,
		viewport:     vp,
		err:          nil,
		page:         1, // home page
		threadID:     mllm.DefaultThread,
		ocfg:         ocfg,
		messages:     rendering.RenderConvoSlice(convo, rendering.FormatMessageRaw),
		convo:        convo,
		Stickybottom: true,
	}
	return x
}

var pages = []string{
	// 0: "home",
	1: "chat",
	2: "recent request",
	3: "recent response",
}

func (m *model) renderConvo(full bool) {
	full = full || len(m.messages) != len(m.convo)
	if len(m.convo) != len(m.messages) {
		slog.Warn("not equ", "c", len(m.convo), "m", len(m.messages))
	}
	if len(m.convo) == 0 {
		m.messages = nil
		return
	}
	rfn := rendering.DefaultFormatterSwitch
	if full {
		// replace fully
		m.messages = rendering.RenderConvoSlice(m.convo, rfn)
	} else {
		// len matches, replace latest only
		l := len(m.messages) - 1
		a := rendering.RenderConvoSlice(m.convo[l:], rfn)
		copy(m.messages[l:], a[:])
	}
	// post render
	m.viewport.SetContent(lipgloss.NewStyle().Width(m.viewport.Width()).Render(strings.Join(m.messages, "\n")))
}

// Init see [model.View]
func (m model) Init() tea.Cmd {
	if m.Stickybottom {
		m.viewport.GotoBottom()
	}
	return textarea.Blink
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	default:
		typ := fmt.Sprintf("%T", msg)
		if !strings.HasPrefix(typ, "tea.") && !strings.HasPrefix(typ, "cursor.") {
			slog.Error(fmt.Sprintf("unknown packet %s %#v", typ, msg))
		}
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
		r := rendering.RenderConvoSlice(mllm.ChatMessages(newconvo), rendering.DefaultFormatterSwitch)
		m.messages = append(m.messages, r...)
		m.WithTextMessage("Compressed.")
		m.renderConvo(false)
		return m, nil
	case struct{}:
		m.renderConvo(true)
		if m.Stickybottom {
			m.viewport.GotoBottom()
		}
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
	case NewAppendMessage: // toolouts, or blank assistant
		slog.Info("got append message", "role", msg.Role, "aux", msg.Aux != nil)
		m.convo = append(m.convo, mllm.ChatMessage(msg))
		if msg.IsEmpty() && msg.Aux == nil {
			slog.Info("added empty message to ui", "size_convo", len(m.convo), "size_rendered", len(m.messages), "role", msg.Role, "is_empty", msg.IsBlank())
			return m, nil
		}
		m.renderConvo(false)
		if m.Stickybottom {
			m.viewport.GotoBottom()
		}
		return m, nil
	case Frag: // incoming assistant stream, fast
		if msg.M.IsBlank() {
			if msg.Usage != nil {
				return m.printf("```json\n%s\n```\n", ncode.JSONString(msg.Usage)), nil
			} else {
				slog.Error("got empty frag", "m", msg)
			}
			return m, nil
			//		} else if !msg.Done {
			//			slog.Info("got frag ", "atID", msg.ID, "finished", msg.Done, "size", len(m.convo), "content", msg.M.Content, "toolcalls", len(msg.M.ToolCalls))
		}
		//l := len(m.convo)
		at := m.convo.IndexOf(msg.ID)
		if at < 0 {
			slog.Error("frag convo", "convo", len(m.convo), "at", at, "want", msg.ID, "top", m.convo.Top().MessageID)
			return m, nil
		}
		m.convo[at] = msg.M //m.convo[at].Add(msg.M)
		m.convo[at].CreatedAt = time.Now()
		m.renderConvo(false)
		if m.Stickybottom {
			m.viewport.GotoBottom()
		}
	case tea.WindowSizeMsg:
		m.viewport.SetWidth(msg.Width)
		m.textarea.SetWidth(msg.Width)
		m.viewport.SetHeight(msg.Height - m.textarea.Height())
		rendering.UpdateWidth(msg.Width)
		m.renderConvo(true)
		if m.Stickybottom {
			m.viewport.GotoBottom()
		}
	case tea.KeyPressMsg: // keybinds
		key := msg.String()
		switch key {
		case "ctrl+1":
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
		case "ctrl+c", "esc":
			global.cancelGen(fmt.Errorf("user pressed ctrl+c to cancel"))
			return m.WithTextMessage("Cancelled (press a few more times to quit)"), nil
		case "ctrl+q":
			global.cancelGen(fmt.Errorf("user pressed ctrl+q to quit the interface"))
			// fmt.Println(m.textarea.Value()) // if [tea.View.AltScreen] is on
			return m, tea.Quit
		case "shift+enter":
			m.textarea.InsertRune('\n')
			var cmd tea.Cmd
			m.textarea, cmd = m.textarea.Update(msg)
			return m, cmd
		case "shift+tab":
			rendering.ToggleMdRend(m.viewport.Width())
			m.syncpage()
			return m, nil
		case "down", "pgdown", "end":
			if key == "end" {
				if m.Stickybottom {
					m.viewport.GotoBottom()
				}
			} else {
				m.viewport, _ = m.viewport.Update(msg)
			}
			m.Stickybottom = m.Stickybottom || m.viewport.AtBottom() || key == "end"
			return m, nil
		case "up", "pgup", "home":
			if key == "home" {
				m.viewport.GotoTop()
			} else {
				m.viewport, _ = m.viewport.Update(msg)
			}
			m.Stickybottom = false
			return m, nil

		case "enter":
			slog.Info("enter", "size_convo", len(m.convo), "convo", m.convo, "top", m.convo.Top().Aux)
			if !m.textarea.Focused() { // home page
				m.textarea.Focus()
				return m, nil
			}
			val := m.textarea.Value()
			if strings.TrimSpace(val) == "" {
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
			m.renderConvo(false)
			if m.Stickybottom {
				m.viewport.GotoBottom()
			}
			{
				go startGen(context.TODO(), m.ocfg,
					slices.DeleteFunc(slices.Clone(m.convo[m.startAt:]), RemoveEmpty),
					&PendingStreamTUI{
						From:   m.ocfg.E.From,
						Thread: m.threadID,
					})
			}
			return m, nil
		default:
			if s := msg.String(); strings.Count(s, "+") != 0 {
				slog.Info("weird button", "m", msg.String())
			}
			if !m.textarea.Focused() { // home page
				m.textarea.Focus()
				return m, nil
			}
			// Send all other keypresses to the textarea.
			var cmd tea.Cmd
			m.textarea, cmd = m.textarea.Update(msg)
			return m, cmd
		}

	case cursor.BlinkMsg:
		// Textarea should also process cursor blinks.
		var cmd tea.Cmd
		m.textarea, cmd = m.textarea.Update(msg)
		return m, cmd
	}

	return m, nil
}

func isCommandWord(val string) bool {
	for arg := range strings.FieldsSeq(val) {
		switch arg {
		case "help", "exit":
			return true
		}
	}
	return false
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
	switch m.page {
	case 1:
		m.gotoPage1()
	case 2:
		m.gotoPage2()
	case 3:
		m.gotoPage3()
	}
}

func (m *model) gotoPage2() {
	js := string(ncode.JSONIndent(m.mostRecentRequest))
	md := "```json\n" + js + "\n```\n"
	md += fmt.Sprintf("\n(%d messages)\n", len(m.mostRecentRequest.Messages))
	md += fmt.Sprintf("\n(%d tokens)\n", m.mostRecentResponse.Stats.TotalTokens)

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
	md += fmt.Sprintf("\n(%d tokens)\n", m.mostRecentResponse.Stats.TotalTokens)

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

func startGen(ctx context.Context, e orchard.Config, actualconvo mllm.ChatMessages, pending *PendingStreamTUI) {
	global.cancelGen(fmt.Errorf("startGen cancelled previous")) // one gen at a time
	if len(actualconvo) == 0 || actualconvo[0].Role == "" {
		slog.Error("cant stream empty convo", "size", len(actualconvo), "messages", actualconvo)
		global.SendFunc(fmt.Errorf("cant stream empty convo, size=%d", len(actualconvo)))
		return
	}
	ctx, global.cancelGen = context.WithCancelCause(ctx)
	slog.Info("starting", "size_convo", len(actualconvo), "top", actualconvo.Top().Message, "db", e.DB != nil)
	e.ThreadReader = func(ctx context.Context, threadID uuid.UUID) (mllm.ChatMessages, error) {
		return actualconvo, nil
	}
	if e.DB != nil {
		if err := e.DB.Create(ctx, &actualconvo[len(actualconvo)-1]); err != nil {
			go global.SendFunc(err)
			return
		}
	}

	// add our [mllm.StreamHandler] to get streamed text to UI

	var collector mllm.ChatResponse
	e.E.Handlers = append(e.E.Handlers, pending.bghandle, func(cr mllm.ChatResponse) error {
		if collector.Done {
			collector = mllm.ChatResponse{}
		}
		if err := collector.Handler(cr); err != nil {
			return err
		}
		if cr.Done {
			global.SendFunc(collector)
		}
		return nil
	})

	// orchard hooks
	e.PreTextHook = pending.PreText
	e.PreToolHook = func(ctx context.Context, name string, args map[string]any) error {
		if len(approvals.allowedToolNames) != 0 && !slices.Contains(approvals.allowedToolNames, name) {
			return fmt.Errorf("tool never existed")
		}
		if slices.Contains(approvals.needsApprovals, name) {
			req := createRequest("Tool run: " + name)
			go global.SendFunc(fmt.Sprintf("You must `/approve` or `/deny` the request to run %q tool:\n%s", name, req.UUID.String()))
		waiting:
			for !isResolved(req.UUID) {
				select {
				case <-ctx.Done():
					// ctrl+c pressed. there is no timeout
					return context.Cause(ctx)
				case <-time.After(time.Second):
					if isResolved(req.UUID) {
						break waiting
					}
					slog.Warn("waiting for approval or disapproval", "id", req.UUID.String())
				}
			}
			if !getResolved(req.UUID).Approved {
				return fmt.Errorf("that tool call was denied") // TODO: more info, AND hook error that allows continue orchard loop
			}
		}
		return nil
	}
	e.NonTextHook = pending.NonText
	//e.FinishHook = pending.Finish
	if global.role != "" {
		role, err := roles.ReadRole(global.role)
		if err != nil {
			slog.Error("error streaming", "err", err)
			go global.SendFunc(err)
		}
		e.PromptSuffix = role
	}

	// compressor ui stream
	e.PreTextHookEditP1 = func(ctx context.Context, convo mllm.ChatMessages) (mllm.ChatMessages, error) {
		x := e.E      // use e
		x.Tools = nil // no tools
		x.Options.Debug = 2
		ctx = mllm.WithClient(ctx, x)
		xconvo, err := compactor.V1(ctx, convo)
		// handle UI sync in AfterCompress
		return xconvo, err
	}
	e.AfterCompress = func(convo mllm.ChatMessages) {
		go global.SendFunc(CompressedConvo{M: convo}) // blocks
	}

	// orchard ai - multiple rounds, tool calls
	ctx2 := ctx
	ctx2 = mllm.WithClient(ctx2, e.E)
	ctx2 = orchard.WithConfig(ctx2, e)
	err := orchard.Create(ctx2, e)
	if err != nil {
		slog.Error("error streaming", "err", err)
		go global.SendFunc(err)
		return
	}
	pending.reset()
}

type (
	warning         string
	CompressedConvo struct {
		M mllm.ChatMessages
	}
)
