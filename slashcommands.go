package main

import (
	"context"
	"fmt"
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
	"github.com/aerth/orchard"
	"github.com/aerth/orchard-tui/pkg/rendering"
	"github.com/aerth/orchard-tui/pkg/roles"
	"github.com/aerth/orchard/pkg/bgjobs"
	"github.com/aerth/orchard/pkg/compactor"
)

func (m *model) addNewM(msg mllm.ChatMessage) {
	m.appendConvoMessage(msg, "")
	m.renderConvo(false)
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
	m.WithTextMessage("Attached image for next messagea")
}

func (m *model) SlashCommandHandler(s string) (tea.Model, tea.Cmd) {
	cmd, isCmd := strings.CutPrefix(s, "/")
	var isShell bool
	if shell, isShell1 := strings.CutPrefix(s, "!"); isShell1 {
		cmd = shell
		isShell = isShell1
	}
	if !isShell && !isCmd {
		return *m, nil
	}
	args := strings.Fields(cmd)
	if isShell && args[0] == "cd" { // prevent misleading successful "!cd" exit code
		isShell = false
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
		return m, nil

	}
	argc := len(args)
	switch args[0] {
	default:
		return m.WithError(fmt.Errorf("slash-command %q not found", args[0])), nil
	case "help":
		m.addNewMessage("", "# Help\n"+helpflags+"\n\n"+helpslash+"\n\n"+helpkeybinds)
		return m, nil
	case "attach", "image", "img":
		m.addPendingImage(args[1])
		return m, nil
	case "update":
		go func() {
			binDir, _ := os.Executable()
			if binDir != "" {
				binDir = filepath.Dir(binDir)
			}

			cmd := exec.Command("go", "install", "-v", "github.com/aerth/orchard-tui@latest")
			cmd.Env = os.Environ()
			if os.Getenv("GOBIN") == "" && binDir != "" {
				cmd.Env = append(cmd.Env, "GOBIN="+binDir)
			}
			go global.SendFunc(warning("Updating Orchard now in the background. Do not close the program yet. Usually takes a minute or two to download and compile."))
			out, err := cmd.Output()
			if err != nil {
				go global.SendFunc(err)
				return
			}
			global.SendFunc(warning("Completed upgrade, now have latest version of Orchard TUI installed, restart to use the new one.\n\nBuild log:\n" + string(out)))
		}()
		return m, nil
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
		return m, func() tea.Msg {
			if !doApproval("approve slash command", id, args[0] == "approve") {
				return fmt.Errorf("was not a known pending request")
			}
			return Approval{UUID: id, Approved: args[0] == "args", From: "slash"}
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
			return m.WithTextMessage("Usage: /list [models|roles|jobs]"), nil
		}
		switch args[1] {
		case "models":
			j, _ := m.ocfg.E.ListModels()
			return m.WithTextMessage("response /v1/models:\n" + wrapjson(j.IDS())), nil
		case "roles":
			j := roles.List()
			return m.WithTextMessage("Current Jobs:\n" + wrapjson(j)), nil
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
			return m.WithTextMessage(fmt.Sprintf("hide think=%v calls=%v toolout=%v usage=%v", mllm.Defaults.HideThink, mllm.Defaults.HideToolCalls, rendering.HideToolOut, mllm.Defaults.HideUsageStats)), nil
		}
		switch args[1] {
		default:
			return m.WithTextMessage("usage: /hide [think|calls|toolout|usage] to toggle display"), nil
		case "think":
			mllm.Defaults.HideThink = !mllm.Defaults.HideThink
			m.renderConvo(true)
		case "calls":
			mllm.Defaults.HideToolCalls = !mllm.Defaults.HideToolCalls
			m.renderConvo(true)
		case "toolout":
			rendering.HideToolOut = !rendering.HideToolOut
			m.renderConvo(true)
		case "usage":
			mllm.Defaults.HideUsageStats = !mllm.Defaults.HideUsageStats
			m.renderConvo(true)
		}

		return m, nil
	case "debug":
		n := m.ocfg.E.Options.Debug
		m.ocfg.E.Options.Debug = (n + 1) % 3

		return m.WithTextMessage(fmt.Sprintf("current debug is now %v", m.ocfg.E.Options.Debug)), nil
	case "load":
		if len(args) != 2 {
			return m.printf("need filename argument"), nil
		}
		thing, err := os.ReadFile(tilde(args[1]))
		if err != nil {
			return m.printf("load file failed: %+v", err), nil
		}
		m.ocfg.PromptSuffix += "\n" + string(thing)
		return m.WithTextMessage(fmt.Sprintf("current prompt suffix:\n\n%s\n", m.ocfg.PromptSuffix)), nil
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
		return m.WithTextMessage(fmt.Sprintf("current skills loaded %q (remove with /skill -name", m.ocfg.SkillNames)), nil
		// TODO
	case "compact", "compression":
		a := slices.Clone(m.convo[m.startAt:])
		if len(a) == 0 {
			return m, nil
		}
		return m.WithTextMessage("started compression"), func() tea.Msg {
			convo, err := compactor.V1(context.TODO(), a)
			if err != nil {
				return err
			}
			return CompressedConvo{M: convo}
		}
		/*
			m.startAt = len(m.convo)
			m.convo = append(m.convo, convo...)                            // slash compact
			m.messages = append(m.messages, make([]string, len(convo))...) // slash compact
			rendering.RenderSlicePair(m.startAt, m.convo[m.startAt:], m.messages[m.startAt:], rendering.FormatMessage)
			m.renderConvo(false)
			return m.WithTextMessage("Compacted"), nil*/
	case "role": // used in [startGen]
		if len(args) == 1 {
			return m.WithTextMessage("Current role: " + m.ocfg.Role), nil
		}
		name, err := roles.ReadRole(args[1])
		if err != nil {
			return m.WithError(err), nil
		}
		m.ocfg.Role = name
		return m.WithTextMessage("Current role: " + m.ocfg.Role), nil
	case "clear":
		m.convo = make(mllm.ChatMessages, 0, 10000)
		m.messages = make([]string, 0, 10000)
		m.startAt = 0
		m.latestRenderedIndex = 0
		m.renderConvo(true)
		if m.ocfg.DB != nil {
			// TODO: log etc
			_, _ = m.ocfg.DB.Where("thread = ?", m.threadID).Delete(context.TODO())
		}
		wd, _ := os.Getwd()
		return m, newInitMessage(m.ocfg.E, wd, m.ocfg.Think)

	case "list_jobs":
		return m.WithTextMessage(fmt.Sprintf("%s", bgjobs.ListJobs())), nil
	case "undo":
		n := 1
		l := len(m.convo)
		if l == 0 {
			return m, nil
		}
		topReal := -1
		for i := range m.convo {
			if m.convo[l-1-i].Aux == nil {
				topReal = l - 1 - i
				break
			}
		}
		if topReal != l-1 {
			n += len(m.convo) - 1 - topReal
		}
		if topReal == -1 {
			return m.WithError(fmt.Errorf("no messages to undo")), nil
		}
		if len(args) != 1 {
			var err error
			n, err = strconv.Atoi(args[1])
			if err != nil {
				m.WithError(err)
				return m.UpdateViewport(nil, "")
			}
			if n < 1 || n > len(m.convo) {
				m.WithError(fmt.Errorf("out of range"))
				return m.UpdateViewport(nil, "")
			}
		}
		if n >= len(m.convo) {
			m.convo = nil
			m.messages = nil
		} else {
			m.convo = m.convo[:len(m.convo)-n]
			m.messages = m.messages[:len(m.messages)-n]
			m.latestRenderedIndex = len(m.messages) - 1

		}
		m.renderConvo(true)
		*m = m.WithTextMessage(fmt.Sprintf("undid %d messages now have %d", n, len(m.convo)))
		*m = m.WithTextMessage(fmt.Sprintf("convo roles: %v", m.convo.TopN(10).Roles()))
		if m.ocfg.DB != nil {
			ctx := context.TODO()
			if _, err := m.ocfg.DB.Where("thread = ? AND created_at > ?", m.threadID, m.convo.Top().CreatedAt).Delete(ctx); err != nil {
				m.WithError(err)
				return m.UpdateViewport(nil, "")
			}
		}
		return m.UpdateViewport(nil, "")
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
		m.renderConvo(false)
		return m.UpdateViewport(nil, "")

	}
}

func wrapjson(j any) string {
	js := ncode.JSONString(j)
	return "```\n" + js + "\n```\n"
}
