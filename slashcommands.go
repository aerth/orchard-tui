package main

import (
	"context"
	"fmt"
	"log"
	"log/slog"
	"net/url"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"syscall"
	"uuid"

	tea "charm.land/bubbletea/v2"
	"github.com/aerth/mostly/mllm"
	"github.com/aerth/mostly/ncode"
	"github.com/aerth/mostly/stackerr"
	"github.com/aerth/orchard"
	"github.com/aerth/orchard-tui/pkg/roles"
	"github.com/aerth/orchard-tui/pkg/uistream"
	"github.com/aerth/orchard/pkg/bgjobs"
	"github.com/aerth/orchard/pkg/compression"
)

func (m *model) addNewM(msg mllm.ChatMessage) {
	m.appendConvoMessage(msg, "")
	m.renderConvo(false, "addNewM")
}

func (m *model) addNewMessage(role string, content string) {
	name := m.userName
	if role != "user" {
		name = m.ocfg.E.From
	}
	if role == "system" {
		name = ""
	}
	msg := *mllm.Message{
		Role:    role,
		Content: content,
	}.ToThreadMessage(name, m.threadID)
	if role == "" {
		msg.Content = ""
		msg.Aux = content
	}
	m.addNewM(msg)
}

// addPendingImage for slash command /attach or /image
func (m *model) addPendingImage(name string) {
	_, err := os.Stat(name)
	if err != nil {
		m.WithError(err)
		return
	}
	m.pendingAttachImages = append(m.pendingAttachImages, name)
	m.WithTextMessage("Attached image for next message")
	// refresh the status line's "[N image]" counter now; idle ticks
	// no longer repaint, so nothing else would update m.rr.
	nimage := len(m.pendingAttachImages) + len(m.pendingAttachImageBytes)
	if rr := getRR(m.convo, m.Size.Width, true, m.isblinking, true, nimage); rr != "" {
		m.rr = strings.TrimRight(rr, "\n") + "\n"
	}
}

// knownSlashCommand see slashcommands_list.go

func isCommandWord(val string) bool {
	if len(val) < 2 { // '/'
		return false
	}
	// check first char
	if val[0] == '@' || val[0] == '!' || val[0] == ':' {
		return true
	}
	if val[0] == '/' {
		// Multi-line input (pasted blocks) is never a command.
		if strings.Contains(val, "\n") {
			return false
		}
		// "/foo" is a slash command, but "/foo/bar" or "/foo/bar.txt" is
		// almost always a pasted file path (e.g. /home/user/file.txt).
		// Exception: known commands like "/write /tmp/x.txt" are still commands.
		if val[1] != '/' && (strings.ContainsRune(val[1:], '/') && knownSlashCommand(val)) {
			return true
		}
		if val[1] != '/' && !strings.ContainsRune(val[1:], '/') {
			return true
		}
	}
	if val == "help" {
		return true
	}
	// check first word (no prefix)
	c := strings.Count(strings.TrimSpace(val), " ") + 1
	for arg := range strings.FieldsSeq(val) {
		switch arg {
		case "cd":
			return c == 1
		case "help", "exit", "quit", "stop":
			return c == 1
		}
		break // first word only
	}
	return false
}

func (m *model) SlashCommandHandler(s string) (model, tea.Cmd) {
	cmd, isCmd := strings.CutPrefix(s, "/")
	var isShell, isVcmd bool
	if shell, isShell1 := strings.CutPrefix(s, "!"); isShell1 {
		cmd = shell
		isShell = isShell1
	} else if shell, isVcmd1 := strings.CutPrefix(s, ":"); isVcmd1 {
		cmd = shell
		isVcmd = isVcmd1
	}

	args := strings.Fields(cmd)
	if !isShell && !isCmd && !isVcmd && !isCommandWord(cmd) {
		return m.WithError(fmt.Errorf("slash-command %q not found", args[0])), nil
	}
	if !isCmd && args[0] == "cd" { // if user sends '!cd [path]' it will succeed but the directory will not be changed!
		isShell = false // as if /cd [path] was typed
		isVcmd = false
	}
	if isShell {
		ctx, cancel := signal.NotifyContext(mainctx, syscall.SIGINT, syscall.SIGTERM, syscall.SIGHUP)
		defer cancel()
		c := exec.CommandContext(ctx, "bash", "-c", cmd)
		out, err := c.CombinedOutput()
		output := strings.TrimSpace(string(out))
		if output == "" {
			output = "(no output)"
		}
		exitcode := c.ProcessState.ExitCode()
		if err == nil && exitcode != 0 {
			err = fmt.Errorf("non-zero exit code")
		}
		if err != nil {
			output += "Error: " + err.Error()
		}
		content := fmt.Sprintf("Bash executed: %s\nExit Code %d\nOutput (in code fencing):\n\n```\n%s\n```\n", cmd, exitcode, output)
		m.addNewMessage("user", content)
		return *m, nil

	}
	argc := len(args)
	if isVcmd {
		switch args[0] {
		case "q", "quit", "x":
			return *m, tea.Quit
		default:
			return m.WithError(fmt.Errorf("command %q not found", args[0])), nil
		}
	}
	switch args[0] {
	default:
		return m.WithError(fmt.Errorf("slash-command %q not found", args[0])), nil
	case "exit", "quit":
		return *m, tea.Quit
	case "stop": // same as ctrl+c
		global.cancelGen(fmt.Errorf("stop command"))
		return *m, nil
	case "help":
		arg1 := ""
		if argc > 1 {
			arg1 = args[1]
		}
		switch arg1 {
		case "flags":
			return m.printf("%s", helpflags), nil
		case "slash":
			return m.printf("%s", helpslash), nil
		case "keybinds":
			return m.printf("%s", helpkeybinds), nil
		case "all":
			return m.printf("%s\n\n%s\n\n%s", helpflags, helpslash, helpkeybinds), nil
		case "":
			return m.printf("%s", helpbasic), nil
		}
		return *m, nil
	case "attach", "image", "img":
		m.addPendingImage(args[1])
		return *m, nil
	case "update":
		// TODO: add confirm, maybe set GOBIN, etc
		go doUpdateSelfGoInstall()
		// TODO: add  ask update tools, orchard-io, etc
		// TODO: ask to run migrations if config changed etc
		return *m, nil
	case "version":
		return m.printf("%s %s", version, gitcommit), nil
	case "buildinfo":
		return m.printf("%s", buildtime), nil
	case "approve", "deny":
		if len(args) != 2 {
			return m.WithError(fmt.Errorf("need ID to approve")), nil
		}
		id, err := uuid.Parse(args[1])
		if err != nil {
			return m.WithError(err), nil
		}
		// in a goroutine, send it back to the ui as an approval for notification
		return *m, func() tea.Msg {
			if !doApproval("approve slash command", id, args[0] == "approve") {
				return fmt.Errorf("was not a known pending request")
			}
			return Approval{UUID: id, Approved: args[0] == "approve", From: "slash"}
		}
	case "think":
		if len(args) != 2 {
			return m.WithTextMessage(fmt.Sprintf("current think is: %v", m.ocfg.Think)), nil
		}
		m.ocfg.Think = args[1]
		if m.ocfg.Think == "true" {
			m.ocfg.Think = true
		}
		if m.ocfg.Think == "false" {
			m.ocfg.Think = false
		}
		orchard.GetDefaults().Think = m.ocfg.Think // TODO: remove
		return m.WithTextMessage(fmt.Sprintf("current think is now: %v", m.ocfg.Think)), nil
	case "model":
		if argc == 1 {
			return m.printf("current model: %v", m.ocfg.E.Model), nil
		}
		return m.Reconfig(func(e *mllm.E, ocfg *orchard.Config) (string, error) {
			e.Model = args[1]
			return "", nil
		}), nil
	case "list":
		if len(args) == 1 {
			return m.WithTextMessage("Usage: /list [models|roles|jobs|tools]"), nil
		}
		wrapjson := func(j any) string {
			js := string(ncode.JSONIndent(j)) // 2-space indent for readability in the TUI
			return "```\n" + js + "\n```\n"
		}
		switch args[1] {
		// TODO: add more things to list
		case "tools":
			return m.printf("Available tools:\n%s", strings.Join(m.ocfg.Toolbox.Names(), "\n")), nil
		case "models":
			j, _ := m.ocfg.E.ListModels()
			return m.WithTextMessage("response /v1/models:\n" + wrapjson(j.IDS())), nil
		case "roles":
			j := roles.List()
			return m.WithTextMessage("Current Roles:\n" + wrapjson(j)), nil
		case "jobs":
			j := bgjobs.ListJobs()
			return m.WithTextMessage("Current Jobs:\n" + wrapjson(j)), nil
		default:
			return m.printf("unknown list type: %v", args[1]), nil
		}
	case "host":
		if argc == 1 {
			return m.printf("current host: %v", m.ocfg.E.Host.Host), nil
		}
		return m.Reconfig(func(e *mllm.E, ocfg *orchard.Config) (string, error) {
			u, err := url.Parse(args[1])
			if err != nil {
				return "", Errorf("invalid url: %w", err)
			}
			e.Host = *u
			e.Headers = nil
			return "headers have been reset. please use /key or /envfile if needed", nil
		}), nil
	case "hide":
		if len(args) != 2 {
			cfg := m.renderer.Config()
			return m.WithTextMessage(fmt.Sprintf("hide think=%v calls=%v toolout=%v usage=%v", cfg.HideThink, cfg.HideToolCalls, cfg.HideToolOut, cfg.HideUsageStats)), nil
		}
		switch args[1] {
		default:
			return m.WithTextMessage("usage: /hide [think|calls|toolout|usage] to toggle display"), nil
		case "think":
			cfg := m.renderer.Config()
			cfg.HideThink = !cfg.HideThink
			m.renderer.SetConfig(cfg)
			m.renderConvo(true, "toggle hide think")
		case "calls":
			cfg := m.renderer.Config()
			cfg.HideToolCalls = !cfg.HideToolCalls
			m.renderer.SetConfig(cfg)
			m.renderConvo(true, "toggle hide calls")
		case "toolout":
			cfg := m.renderer.Config()
			cfg.HideToolOut = !cfg.HideToolOut
			m.renderer.SetConfig(cfg)
			m.renderConvo(true, "toggle hide toolout")
		case "usage":
			cfg := m.renderer.Config()
			cfg.HideUsageStats = !cfg.HideUsageStats
			m.renderer.SetConfig(cfg)
			m.renderConvo(true, "toggle hide usage")
		}

		return *m, nil
	case "foldall":
		// fold every non-aux message
		for _, cm := range m.convo {
			if cm.Aux == nil {
				m.fold[cm.MessageID.String()] = true
			}
		}
		m.renderConvo(true, "foldall")
		return *m, nil
	case "unfoldall":
		for _, cm := range m.convo {
			if cm.Aux == nil {
				m.fold[cm.MessageID.String()] = false
			}
		}
		m.renderConvo(true, "unfoldall")
		return *m, nil
	case "debug":
		n := m.ocfg.E.Options.Debug
		m.ocfg.E.Options.Debug = (n + 1) % 3

		return m.WithTextMessage(fmt.Sprintf("current debug is now %v", m.ocfg.E.Options.Debug)), nil
	case "load":
		if len(args) != 2 {
			return m.printf("need filename argument"), nil
		}
		path := tilde(args[1])
		thing, err := os.ReadFile(path)
		if err != nil {
			return m.printf("load file failed: %+v", err), nil
		}
		content := fmt.Sprintf("The contents of %q:\n\n%s", path, string(thing))
		usermsg := mllm.Message{Role: "user", Content: content}.
			ToThreadMessage(m.userName, m.threadID)
		usermsg.Meta = MsgMeta{"filename": path}
		m.appendConvoMessage(*usermsg, "")
		m.renderConvo(false, "load")
		return m.WithTextMessage(fmt.Sprintf("loaded %q into the conversation", path)), nil
	case "skill":
		if len(args) == 2 {
			post, isMinus := strings.CutPrefix(args[1], "-")
			if isMinus {
				args[1] = post
				m.ocfg.SkillNames = slices.DeleteFunc(m.ocfg.SkillNames, func(v string) bool {
					return v == args[1] || args[1] == "all"
				})
			} else {
				m.ocfg.SkillNames = append(m.ocfg.SkillNames, args[1])
			}
		}
		return m.WithTextMessage(fmt.Sprintf("current skills loaded %q (remove with /skill -name)", m.ocfg.SkillNames)), nil
	case "editor":
		return m.UpdateEditor()
	case "truncate":
		n := 10
		if len(args) == 2 {
			var err error
			n, err = strconv.Atoi(args[1])
			if err != nil {
				return m.printf("invalid number: %v", args[1]), nil
			}
		}
		global.cancelGen(stackerr.Errorf("truncate slash command was called"))
		m.convo = m.convo.WithoutAux()
		m.messages = make([]string, len(m.convo), 10000) // realign messages after WithoutAux
		m.latestRenderedIndex = 0
		l := len(m.convo)
		switch {
		case n > 0:
			// positive n: keep the last n messages (positional, role-agnostic)
			if l < n {
				m.renderConvo(false, "truncate")
				return m.WithTextMessage(fmt.Sprintf("not enough messages to truncate (%d > %d)", n, l)), nil
			}
			m.convo = m.convo[l-n:]
			m.messages = m.messages[l-n:]
		case n == 0:
			// zero: same as /clear
			return m.SlashCommandHandler("/clear")
		default:
			// negative n: find the |n|-th most recent user message and keep
			// it onward (cut the beginning). e.g. /truncate -1 cuts at the
			// first user message, usually a no-op since it is m.convo[0].
			keep := 0
			i := -1
			for j := l - 1; j >= 0; j-- {
				if m.convo[j].Role == "user" {
					keep++
					if keep == -n {
						i = j
						break
					}
				}
			}
			if i < 0 {
				m.renderConvo(false, "truncate")
				return m.WithTextMessage(fmt.Sprintf("not enough user messages to truncate (%d)", -n)), nil
			}
			m.convo = m.convo[i:]
			m.messages = m.messages[i:]
		}
		// Mutation Hook: /truncate is the deliberate cache-bust point, so
		// run any registered mutators (shrink/reorder/append) here, in one
		// go, instead of per-round. Errors surface as a UI message.
		if m.mutators != nil {
			if mutated, err := m.mutators.Run(context.TODO(), m.convo); err != nil {
				slog.Error("truncate mutators failed", "err", err)
				m.WithError(err)
			} else {
				m.convo = mutated
			}
		}
		m.renderConvo(false, "truncate")
		switch {
		case n == 0:
			return *m, nil // /clear already reported
		case n < 0:
			return m.WithTextMessage(fmt.Sprintf("truncated the beginning up to the %d most recent user message", -n)), nil
		default:
			return m.WithTextMessage(fmt.Sprintf("truncated to %d messages", n)), nil
		}

	case "toggle":
		m.renderer.ToggleMarkdown()
		m.syncpage()
		return m.UpdateBoth()
	case "compact", "compression":
		// /compression [N] compresses the current conversation now.
		// N >= 1000 → token threshold (atTok); N < 1000 → message count (atLen).
		// No argument uses sensible defaults.
		atLen, atTok := compression.CompactConvoAtLength, compression.CompactConvoAtTokens
		if len(args) >= 2 {
			n, err := strconv.Atoi(args[1])
			if err != nil {
				return m.printf("invalid number: %v", args[1]), nil
			}
			if n >= 1000 {
				atTok = n
			} else {
				atLen = n
			}
		}
		global.cancelGen(fmt.Errorf("started compression"))
		a := slices.Clone(m.convo) // m.startAt
		if len(a) == 0 {
			return *m, nil
		}
		cctx := context.TODO()
		cctx = mllm.WithClient(cctx, m.ocfg.E)
		ccfg := *m.ocfg
		hookitup(&ccfg, &uistream.PendingStreamTUI{
			From:   compression.CompressorName,
			Thread: m.threadID,
		})
		cctx = orchard.WithConfig(cctx, ccfg)
		m.WithTextMessage("started compression.. please wait before sending a new message")
		return *m, func() tea.Msg {
			convo, err := compression.V2(cctx, a, atLen, atTok)
			if err != nil {
				return err
			}
			return CompressedConvo{M: convo}
		}
	case "role": // used in [startGen]
		if len(args) == 1 {
			return m.WithTextMessage("Current role: " + m.ocfg.Role), nil
		}
		if _, err := roles.ReadRole(args[1]); err != nil {
			return m.WithError(err), nil
		}
		m.ocfg.Role = args[1]
		return m.WithTextMessage("Current role: " + m.ocfg.Role), nil
	case "clear":
		m.convo = make(mllm.ChatMessages, 0, 10000)
		m.messages = make([]string, 0, 10000)
		m.startAt = 0
		m.latestRenderedIndex = 0
		m.renderConvo(true, "clear")
		if m.ocfg.DB != nil {
			// TODO: log etc
			_, _ = m.ocfg.DB.Where("thread = ?", m.threadID).Delete(context.TODO())
		}
		wd, _ := os.Getwd()
		return *m, newInitMessage(m.ocfg.E, wd, m.ocfg.Think, len(m.convo))

	case "list_jobs":
		return m.WithTextMessage(fmt.Sprintf("%s", bgjobs.ListJobs())), nil
	case "undo":
		// cut from the newest end: drop the most recent message. Repeat
		// /undo to keep popping.
		global.cancelGen(stackerr.Errorf("undo slash command was called"))
		m.convo = m.convo.WithoutAux()
		m.messages = make([]string, len(m.convo), 10000)
		m.latestRenderedIndex = 0
		if len(m.convo) == 0 {
			return m.WithTextMessage("nothing to undo"), nil
		}
		m.convo = m.convo[:len(m.convo)-1]
		m.messages = m.messages[:len(m.messages)-1]
		m.renderConvo(false, "undo")
		return m.WithTextMessage("undid the most recent message"), nil
	case "writereq":
		// like /writeall, but writes the mostRecentRequest (page 2 view):
		// the exact mllm.ChatRequest sent to the API, for debugging
		// prompt caching across restarts.
		if len(args) != 2 {
			m.WithError(fmt.Errorf("usage: /writereq <filename>"))
			return m.UpdateViewport(nil, "")
		}
		name := args[1]
		if _, err := os.Stat(name); err == nil {
			m.WithError(fmt.Errorf("%q already exists", name))
			return m.UpdateViewport(nil, "")
		}
		if m.mostRecentRequest == nil {
			m.WithError(fmt.Errorf("no request captured yet; send a message first"))
			return m.UpdateViewport(nil, "")
		}
		req := *m.mostRecentRequest
		req.Messages = slices.Clone(req.Messages)
		js := ncode.JSONIndent(&req)
		if err := os.WriteFile(name, js, 0o644); err != nil {
			m.WithError(err)
			return m.UpdateViewport(nil, "")
		}
		return m.WithTextMessage(fmt.Sprintf("wrote request (%d messages) as JSON to %q", len(req.Messages), name)), nil
	case "writeall":
		if len(args) != 2 {
			m.WithError(fmt.Errorf("usage: /writeall <filename>"))
			return m.UpdateViewport(nil, "")
		}
		name := args[1]
		if _, err := os.Stat(name); err == nil {
			m.WithError(fmt.Errorf("%q already exists", name))
			return m.UpdateViewport(nil, "")
		}
		if len(m.convo) == 0 {
			m.WithError(fmt.Errorf("empty conversation"))
			return m.UpdateViewport(nil, "")
		}
		js := ncode.JSONIndent(m.convo)
		if err := os.WriteFile(name, js, 0o644); err != nil {
			m.WithError(err)
			return m.UpdateViewport(nil, "")
		}
		return m.WithTextMessage(fmt.Sprintf("wrote entire conversation (%d messages) as JSON to %q", len(m.convo), name)), nil
	case "write":
		if len(args) != 2 {
			m.WithError(fmt.Errorf("usage: /write <filename>"))
			return m.UpdateViewport(nil, "")
		}
		name := args[1]
		if _, err := os.Stat(name); err == nil {
			m.WithError(fmt.Errorf("%q already exists", name))
			return m.UpdateViewport(nil, "")
		}
		topI := m.convo.RIndexFunc(func(cm mllm.ChatMessage) bool {
			return (cm.Role == "assistant" || cm.Role == "tool") && cm.Content != ""
		})
		if topI < 0 {
			m.WithError(fmt.Errorf("no assistant/tool message found"))
			return m.UpdateViewport(nil, "")
		}
		top := m.convo[topI]
		if top.Content == "" {
			m.WithError(fmt.Errorf("no assistant/tool message found"))
			return m.UpdateViewport(nil, "")
		}
		if err := os.WriteFile(name, []byte(top.Content), 0o644); err != nil {
			m.WithError(err)
			return m.UpdateViewport(nil, "")
		}
		return m.WithTextMessage(fmt.Sprintf("wrote latest assistant message to %q", name)), nil
	case "cd":
		if len(args) != 2 {
			m.WithError(fmt.Errorf("need directory to cd"))
			return m.UpdateViewport(nil, "")
		}
		if err := os.Chdir(os.ExpandEnv(strings.Replace(args[1], "~/", "${HOME}/", 1))); err != nil {
			m.WithError(err)
			return m.UpdateViewport(nil, "")
		}
		wd, err := os.Getwd()
		if err != nil {
			m.WithError(err)
			return m.UpdateViewport(nil, "")
		}
		m.addNewMessage("user", fmt.Sprintf("(automated system message) Directory has change, current working directory: %q (user requested)", wd))
		return m.UpdateViewport(nil, "")

	}
}

func doUpdateSelfGoInstall() {
	slog.Info("started update...")
	defer func() {
		slog.Info("finished update...")
	}()
	binDir, _ := os.Executable()
	if binDir != "" {
		binDir = filepath.Dir(binDir)
	}

	cmd := exec.Command("go", "install", "-v", "github.com/aerth/orchard-tui@latest")
	cmd.Env = os.Environ()
	if os.Getenv("GOBIN") == "" && binDir != "" {
		cmd.Env = append(cmd.Env, "GOBIN="+binDir)
	}
	cmd.Stdout = log.Writer()
	cmd.Stderr = log.Writer()
	go global.SendFunc(warning("Updating Orchard now in the background. Do not close the program yet. Usually takes a minute or two to download and compile."))
	err := cmd.Run()
	if err != nil {
		go global.SendFunc(err)
		return
	}
	global.SendFunc(warning("Completed upgrade, now have latest version of Orchard TUI installed, restart to use the new one"))
}
