// Command orchard-tui chat interface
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
	"net/url"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"slices"
	"strings"
	"sync/atomic"
	"syscall"
	"time"
	"uuid"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/aerth/mostly/godotenv"
	"github.com/aerth/mostly/mllm"
	"github.com/aerth/mostly/stackerr"
	"github.com/aerth/orchard"
	"github.com/aerth/orchard-tui/pkg/otui"
	"github.com/aerth/orchard-tui/pkg/persistence"
	"github.com/aerth/orchard-tui/pkg/rendering"
	"github.com/aerth/orchard-tui/pkg/skillfinder"
	"github.com/aerth/orchard-tui/pkg/uistream"
	"github.com/aerth/orchard-tui/pkg/welcomepage"
	"github.com/aerth/orchard/pkg/bgjobs"
	"github.com/aerth/orchard/pkg/builtintools"
	"github.com/aerth/orchard/pkg/compression"
	"github.com/aerth/orchard/pkg/orchardenv"
	"github.com/aerth/orchard/pkg/orchardyml"
	"github.com/aerth/orchard/pkg/systemprompts"
	"github.com/aerth/orchard/pkg/toolboxes"
	"gorm.io/gorm"
)

//go:embed logo.txt
var logo string

//go:embed docs/helpflags.md
var helpflags string

//go:embed docs/helpslash.md
var helpslash string

//go:embed docs/helpkeybinds.md
var helpkeybinds string

//go:embed docs/helpbasic.md
var helpbasic string

//go:embed LICENSE
var license string

var welcomemessage = logo + "\n\n\nWelcome to Orchard AI (Beta)\n" +
	`
Copyright (c) 2026 aerth  All Rights Reserved.

The above copyright notice and this permission notice shall be included in all
copies or substantial portions of the Software.

THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE
SOFTWARE.` +
	"\n--------\nWARNING!! This program is dangerous!" +
	"\n--------\nSource Code: https://github.com/aerth/orchard" +
	""

var warningmessage = "\n\n" + helpmode + "\n\n"

var startMode = 0

func init() {
	welcomepage.SetWelcomeMessage(welcomemessage + "\n" + warningmessage)
	toolboxes.BackgroundToolWrapFunc = bgjobs.BgwrapV1
}

var (
	mainctx, maincancel = context.WithCancelCause(context.Background())
	stopworld           = context.Background()
	logfilename         = "/tmp/orchard.json.log"
)

var helpmode = "Keybinds: ctrl+c/esc: cancel, ctrl+q: quit, shift+enter: newline, shift+tab: toggle render, enter: send, use /help for additional help"

var programOptions = []tea.ProgramOption{
	tea.WithoutSignalHandler(),
	tea.WithInput(os.Stdin),
}

// global for now -- TODO: make smaller not bigger
var global = struct {
	gdbx gorm.CreateInterface[mllm.ChatMessage] // for [orchard.Config.DB]
	gdb  *gorm.DB                               // for closer

	lastsent  time.Time     // to buffer before sending to UI
	SendFunc  func(tea.Msg) // [tea.Program.Send] // BLOCKS, should use go routine
	cancelGen func(error)   // cancel latest gen, replaced by [startGen]
	isRunning atomic.Int32
	envFile   string // cmdline flag, may be 'none'
	Username  string // for orchard.Config
	// Config    orchard.Config
}{
	cancelGen: func(error) {},
}

var (
	version             = "0.0.x"
	gitcommit           = ""
	buildtime           = "???"
	_         tea.Model = model{}
)

type (
	warning         string
	CompressedConvo struct {
		M mllm.ChatMessages
	}
)

func slogReplace(groups []string, a slog.Attr) slog.Attr {
	if a.Key == slog.SourceKey {
		src := a.Value.Any().(*slog.Source)
		a.Value = slog.StringValue(fmt.Sprintf("%s#%d (%s)", filepath.Base(src.File), src.Line, filepath.Base(src.Function)))
	}
	return a
}

var placeholder = ""

func randomPrompt() string {
	if placeholder != "random" {
		return placeholder
	}
	a := []string{
		"What directory are we in?",
		"Hi",
		"Hello",
		"What tools are available? Give names and descriptions, no markdown no filler",
	}
	return a[rand.Intn(len(a))]
}

var _ = randomPrompt

func tilde(s string) string {
	if s == "" {
		return s
	}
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

func isLocal(s string) bool {
	u, _ := url.Parse(s)
	if u == nil {
		return false
	}
	s = u.Host
	ip, _, _ := net.SplitHostPort(s)
	if net.ParseIP(ip).String() == ip {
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
	if os.Getenv("ORCHARD_USE_INFO") != "1" {
		return "", nil
	}
	if _, err := os.Stat(".git"); err != nil {
		return "", nil
	}
	// const projectget = `echo "Current Project Info"; date; set -x; tree -L2; find ./pytools ./pkg ./cmd -name '*.py' -or -name '*.go' ; bat --style=+header --style=+header-filename --decorations=always --paging=never --wrap=never --terminal-width=60  README.md; git log -n 3; scc`
	out, err := exec.Command("bash", "-c", projectget).Output()
	if err != nil {
		slog.Error("system prompt issue", "err", err)
		return "", nil
	}
	return string(out), err
}

var (
	dbfile    string
	smoketest bool
	nowflag   = os.Getenv("ORCHARD_NOW") == "1"
)

func main() {
	mllm.DefaultOptions.Debug = 0
	sloglvl.Set(slog.LevelDebug)
	log.SetFlags(0)

	// pre-flag pre-dotenv yml load
	if err := orchardyml.Load(orchard.Custom.PostToolHookCommands); err != nil {
		println("Error: read config", err.Error())
		os.Exit(1)
	}

	// command-line flags
	mllm.Flags()
	compression.Flags()
	orchard.Flags(sloglvl)
	orchard.UseFns = true
	orchard.ExtendedFlags()
	Flags(&dbfile, &smoketest)

	flag.Parse()

	// subcommands
	switch flag.Arg(0) {
	case "version":
		fmt.Println(version)
		os.Exit(0)
	case "license":
		fmt.Println(license)
		os.Exit(0)
	case "help":
		flag.Usage()
		os.Exit(1)
	default:
		if flag.NArg() != 0 {
			println("Error: too many arguments, try: orchard-tui --help")
			os.Exit(1)
		}
	}

	// post-flags
	withFps() // tui fps mode
	loadEnv() // load ~/.config/orchard/env or other
	startupCheck()
	start()
}

func startupCheck() {
	client := mllm.Default() // test env
	if err := client.ValidateConfig(nil); err != nil {
		log.Fatalf("%+v", stackerr.Errorf("%w", err))
	}
}

func loadEnv() {
	basename := "env"
	if global.envFile == "none" { // -e flag
		return
	}
	// -e foo => ~/.config/orchard/env.foo
	if base := filepath.Base(global.envFile); base == global.envFile {
		// its a base name such as 'dev' or 'testing' , becomes 'env.dev' or 'env.testing'
		basename = "env." + base
		global.envFile = ""
	}

	// resolve in usual places TODO: stat these in outsideworld package
	if global.envFile == "" {
		if _, ok := os.LookupEnv("XDG_CONFIG_HOME"); ok {
			global.envFile = os.ExpandEnv("${XDG_CONFIG_HOME}/orchard/" + basename)
		} else if _, ok := os.LookupEnv("HOME"); ok {
			global.envFile = os.ExpandEnv("${HOME}/.config/orchard/" + basename)
		} else if _, err := os.Stat("/etc/orchard/" + basename); err == nil {
			global.envFile = os.ExpandEnv("/etc/orchard/" + basename)
		}
	}
	// -e ./foo or -e /foo
	if global.envFile != "" && global.envFile != "none" {
		if err := godotenv.Load(global.envFile); err != nil {
			if !errors.Is(err, os.ErrNotExist) {
				log.Fatalf("dot env: %+v", err)
			}
		} else {
			slog.Debug("loaded env file")
		}
		global.envFile = "" // :)
	}
}

func loadTools(dir string) mllm.Tools {
	tools, err := toolboxesLoad(dir)
	if err != nil {
		slog.Error("load toolboxes", "err", err)
		return nil
	}
	tools = slices.DeleteFunc(tools, IsNotAllowedTool)
	return tools
}

func start() {
	// test env quick first
	{
	}

	// -db flag takes precedence over env
	if dbfile == "" {
		dbfile = os.Getenv("ORCHARD_DB")
	}
	dbfile = tilde(dbfile)
	if s := os.Getenv("ORCHARD_DB"); s != "" && dbfile == "" {
		// make parent directory for sqlite file
		err := os.MkdirAll(filepath.Dir(dbfile), 0o750)
		if err != nil {
			log.Fatalf("could not make directory for sqlite db: %+v", err)
		}
		slog.Info("using ORCHARD_DB", "path", dbfile, "from", s)
	}
	if dbfile != "" && dbfile != "none" {
		wd, err := os.Getwd()
		if err != nil {
			log.Fatalf("getwd: %+v", err)
		}
		if mllm.Defaults.Thread == uuid.Nil() {
			mllm.Defaults.Thread = mllm.ThreadHasher(wd) // use hash(currentdir) as thread uuid
		}
		db := persistence.Opendb(dbfile) // open sqlite file
		if db != nil {
			global.gdb = db
			global.gdbx = gorm.G[mllm.ChatMessage](global.gdb)
		}
	}
	if err := main2(); err != nil {
		if errors.Is(err, ErrConfig) {
			slog.Error("not configured", "err", err)
			fmt.Println("Example environment:\n\tLLM_HOST='https://ollama.home.arpa/v1/chat/completions'  LLM_MODEL=gemma4:12b LLM_API_KEY=12345")
		} else {
			slog.Error("fatal", "err", err)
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
	cancelchan = make(chan os.Signal, 10000)
)

func main2() error {
	toolboxdir := os.Getenv("ORCHARD_TOOLS")
	tools := loadTools(toolboxdir) // scan toolbox dir
	ocfg := orchard.New()

	// CLEAR ENV. no env past this point
	if os.Getenv("ORCHARD_KEEP_ENV") == "" {
		reloadEnv() // for ORCHARD_NO_POPTOP
		guardclient := mllm.Default()
		builtintools.LLM2 = func() mllm.E {
			return guardclient
		}
		e := orchardenv.ExtendedOKENVMAP()
		os.Clearenv()
		for k, v := range e {
			if err := os.Setenv(k, v); err != nil {
				return err
			}
		}
	}

	// TODO: remove include_usage as its default now in mllm package?
	ocfg.E.Options.StreamOptions = map[string]any{"include_usage": true}
	ocfg.UserName = global.Username
	ocfg.DB = global.gdbx
	ocfg.Toolbox = tools
	ocfg.PromptSuffix = "We are in a TUI that renders markdown nicely for the user."
	ocfg.SystemPromptFunc = func(i int, sc systemprompts.StateConfig, pp systemprompts.PromptPackage) (string, error) { // nolint:all
		s, err := systemprompts.DefaultSystemPrompt(i, sc, pp)
		if err != nil {
			return s, err
		}
		if len(sc.SkillNames) != 0 {
			skills := skillfinder.FindSkills(sc.SkillNames...)
			s += "\n" // ensure newline
			s += skillfinder.LoadSkill(skills...)
		}
		if sc.Role != "" {
			slog.Warn("role not being used yet", "role", sc.Role)
		}
		if _, err = os.Stat(".git"); err != nil {
			return s, nil
		}

		s2, err := runBashInfo()
		if err != nil {
			slog.Error("runBashInfo for system prompt", "err", err)
			return s, nil
		}
		wd, _ := os.Getwd()
		if wd == "$HOME" {
			s2 += "\nWe are currently in the user's homedir, be extra careful. Do not list/modify files without explicit permission from the user."
		}

		return s + "\n" + s2, nil
	}
	mllm.Defaults.KeepAlive = -1
	if !isLocal(ocfg.E.Host.Host) {
		mllm.Defaults.KeepAlive = 0
	}
	if len(orchard.Fns) != 0 {
		for _, fn := range orchard.Fns {
			if err := fn(&ocfg); err != nil {
				persistence.Closedb(global.gdb)
				return stackerr.Errorf("migration function failed: %w", err)
			}
		}
		println("migrations completed")
		return nil
	}
	if !nowflag {
		fmt.Println(welcomepage.Welcomemodel{}.View().Content)
	}
	if global.gdbx == nil {
		fmt.Println("Persistence is disabled (use -db flag for sqlite)")
	}
	fmt.Println()
	toolnames := getnames(tools)
	var convo mllm.ChatMessages
	if ocfg.DB != nil {
		got, err := ocfg.GormThreadReader(stopworld, ocfg.E.ThreadID)
		if err != nil {
			slog.Warn("thread reader", "err", err)
		}
		got = slices.DeleteFunc(got, func(v mllm.ChatMessage) bool {
			return v.IsBlank() && v.Aux == nil
		})
		if len(got) != 0 {
			convo = got
		}
		username := ocfg.UserName
		botname := ocfg.E.From
		for i := range convo {
			needsUpdate := false
			if convo[i].MessageID == uuid.Nil() {
				convo[i].MessageID = uuid.New()
				slog.Warn("had to make message id")
				needsUpdate = true
			}
			if username != "" && convo[i].From == "" && convo[i].Role != "system" {
				if convo[i].Role == "user" {
					convo[i].From = username
				} else {
					convo[i].From = botname
					needsUpdate = true
				}
			}
			if needsUpdate {
				ctx := context.TODO()
				if _, err := ocfg.DB.Where("created_at = ?", convo[i].CreatedAt).Updates(ctx, convo[i]); err != nil {
					return err
				}
				slog.Warn("had to migrate db", "i", i, "cm", convo[i])
			}
		}
	}
	if ocfg.Think == nil {
		ocfg.Think = orchard.GetDefaults().Think // might still be nil if prefer default think
	}
	fmt.Println("model:          ", ocfg.E.Model)
	fmt.Println("think:          ", ocfg.Think, orchard.GetDefaults().Think)
	fmt.Println("tool keep:", compression.CompactToolOutputLen)

	fmt.Println("current convo size:", len(convo))
	fmt.Println("max_send:", orchard.GetDefaults().LimitHistory)
	fmt.Println("compress_at_length:", compression.CompactConvoAtLength)
	fmt.Println("compress_at_tokens:", compression.CompactConvoAtTokens)
	fmt.Println("tools available:", toolnames)
	if x := approvals.needsApprovals; len(x) != 0 {
		fmt.Println("tools requiring confirmation:", x)
	}
	for k, v := range orchard.Custom.PostToolHookCommands {
		fmt.Printf("post-tool-hook %q => %s\n", k, v)
	}
	if len(tools) > len(toolnames) {
		slog.Error("weird", "n", len(tools), "n2", len(toolnames))
		return ErrConfig
	}
	fmt.Println()
	if toolboxdir == "" {
		requireBashApprovalIfNewb()
	}
	if !nowflag {
		if err := startupcheck(ocfg, os.Stdout); err != nil {
			fmt.Println("Fatal:", strings.ReplaceAll(err.Error(), "\n", " "))
			persistence.Closedb(global.gdb)
			return ErrConfig
		}
	}
	if !smoketest && !mllm.Defaults.Quiet {
		// log stuff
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
			AddSource:   true,
			Level:       sloglvl,
			ReplaceAttr: slogReplace,
		})))
		slog.Info("Hello Orchard")
	} else {
		defer persistence.Closedb(global.gdb)
	}

	// UI

	hasDarkBG := lipgloss.HasDarkBackground(os.Stdin, os.Stdout) // slow
	rendering.SetMdRend(hasDarkBG, 0)

	var p *tea.Program
	if startMode == 0 {
		p = tea.NewProgram(initialModel(ocfg, convo), programOptions...)
	} else {
		p = tea.NewProgram(otui.InitialModel(ocfg, convo), programOptions...)
	}
	if p == nil {
		return fmt.Errorf("could not make tea program")
	}
	global.SendFunc = p.Send // does block
	uistream.SendFunc = func(v any) {
		p.Send(v)
	}
	if smoketest {
		return nil
	}
	go func() {
		defer func() {
			slog.Warn("signal channel closed, bailing out")
			os.Exit(1)
		}()
		x := 0
		var t1 time.Time
		for sig := range cancelchan {
			if sig == os.Interrupt {
				t1 = time.Now()
				x += 4
			}
			x++
			err := fmt.Errorf("received signal %s", sig.String())
			slog.Error("got signal", "also", len(cancelchan), "x", x)
			if x > 2 && time.Since(t1) < time.Second*2 {
				slog.Error("shutting down ui", "signal", sig.String())
				maincancel(err)
				go p.Quit()               // should exit the program
				<-time.After(time.Second) // wait for tea
				go func() {
					<-time.After(time.Second) // wait for tea
					os.Exit(1)
				}()
				p.Kill() // tea did not exit.
				os.Exit(1)
			}
			global.cancelGen(err)
			go global.SendFunc(sig) // still sending the signal for ui to cancel (see `case os.Signal`)
			if time.Since(t1) > time.Second*3 {
				slog.Debug("reset sig timer", "was", x)
				x = 1
			} else if x > 2 && time.Since(t1) < time.Second*2 {
				slog.Error("too many signals")
				go global.SendFunc(tea.QuitMsg{})
			}
			t1 = time.Now()
		}
	}()

	if !nowflag {
		fmt.Println("To proceed, press ENTER to open the chat interface.")
		_, _ = os.Stdin.Read([]byte{0})
	}
	go signal.Notify(cancelchan, syscall.SIGINT, syscall.SIGHUP, syscall.SIGTERM)
	m, err := p.Run()
	if !config.DontPrintExit && altScreen {
		if m2, ok := m.(model); ok {
			// print whole convo to stderr
			for i := range m2.messages {
				println(m2.messages[i])
			}
		}
	}
	if err != nil {
		return fmt.Errorf("%w", err)
	}
	return nil
}

// config orchard-tui specific compile-time config
var config = struct {
	DontPrintExit bool
}{
	DontPrintExit: noexitdump != "",
}

// -X main.noexitdump=1
var noexitdump = ""

func startupcheck(client orchard.Config, w io.Writer) error {
	ctx := context.TODO()
	client.E.StreamWriter.Writer = w
	client.E.StreamWriter.ThinkWriter = w
	_, err := client.E.Single(ctx, " ",
		"You are a greeter for Orchard AI system. "+
			"Create a (very) short greeting for the user, as a robot from a different solar system. "+
			"In it, the user should be told to press the ENTER key "+
			"to begin using the Orchard AI Agent system. Markdown OK. "+
			"No filler text, your output will be used directly. No fencing or preamble.", false)
	if err != nil {
		return stackerr.Errorf("%w", err)
	}
	return nil
}

func isCommandWord(val string) bool {
	if len(val) == 0 {
		return false
	}
	// check first char
	if val[0] == '@' || val[0] == '!' || val[0] == ':' {
		return true
	}
	if val[0] == '/' {
		// "/foo" is a slash command, but a "/foo/bar" or "/foo/bar.txt" is
		// almost always a pasted file path (e.g. /home/user/file.txt).
		// Only treat the first word as a command if it contains no path
		// separator. Multi-line input (pasted blocks) is never a command.
		if strings.Contains(val, "\n") {
			return false
		}
		if len(val) > 1 && val[1] != '/' && !strings.ContainsRune(val[1:], '/') {
			return true
		}
	}
	if val == "help" {
		return true
	}
	// check first word
	c := strings.Count(strings.TrimSpace(val), " ")
	for arg := range strings.FieldsSeq(val) {
		switch arg {
		case "cd":
			return c == 1
		case "help", "exit", ":q", ":quit":
			return true
		}
		break // first word only
	}
	return false
}
