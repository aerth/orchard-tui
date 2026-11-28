package main

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"uuid"

	tea "charm.land/bubbletea/v2"
	"github.com/aerth/mostly/mllm"
	"github.com/aerth/orchard"
	"github.com/aerth/orchard-tui/pkg/rendering"
	"github.com/aerth/orchard-tui/pkg/roles"
	"github.com/aerth/orchard/pkg/bgjobs"
	"github.com/aerth/orchard/pkg/compactor"
)

func (m *model) addNewM(msg mllm.ChatMessage) {
	m.convo = append(m.convo, msg)
	m.messages = append(m.messages, "")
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
	m.WithTextMessage("Attached image for next message")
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
		c := exec.CommandContext(context.TODO(), "bash", "-c", cmd)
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
	switch args[0] {
	default:
		return m.withAnyAux(fmt.Errorf("slash-command %q not found", args[0])), nil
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

	case "hide":
		if len(args) != 2 {
			return m.WithTextMessage(fmt.Sprintf("hide think=%v calls=%v toolout=%v usage=%v", mllm.HideThink, mllm.HideToolCalls, rendering.HideToolOut, mllm.HideUsageStats)), nil
		}
		switch args[1] {
		default:
			return m.WithTextMessage("usage: /hide [think|calls|toolout] to toggle display"), nil
		case "think":
			mllm.HideThink = !mllm.HideThink
			m.renderConvo(true)
		case "calls":
			mllm.HideToolCalls = !mllm.HideToolCalls
			m.renderConvo(true)
		case "toolout":
			rendering.HideToolOut = !rendering.HideToolOut
			m.renderConvo(true)
		case "usage":
			mllm.HideUsageStats = !mllm.HideUsageStats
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
		thing, err := os.ReadFile(args[1])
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
					return v == args[1]
				})
			} else {
				m.ocfg.SkillNames = append(m.ocfg.SkillNames, args[1])
			}
		}
		return m.WithTextMessage(fmt.Sprintf("current skills loaded %q (remove with /skill -name", m.ocfg.SkillNames)), nil
		// TODO
	case "compact":
		convo, err := compactor.V1(context.TODO(), m.convo[m.startAt:])
		if err != nil {
			return m.WithError(err), nil
		}
		m.startAt = len(m.convo)
		m.convo = append(m.convo, convo...)
		m.messages = append(m.messages, rendering.RenderConvoSlice(convo, rendering.FormatMessage)...)
		m.renderConvo(true)
		return m.WithTextMessage("Compacted"), nil
	case "role": // used in [startGen]
		if len(args) == 1 {
			return m.WithTextMessage("Current role: " + global.role), nil
		}
		name, err := roles.ReadRole(args[1])
		if err != nil {
			return m.WithError(err), nil
		}
		global.role = name
		return m.WithTextMessage("Current role: " + global.role), nil
	case "clear":
		m.convo = nil
		m.messages = nil
		m.startAt = 0
		m.renderConvo(true)
		if m.ocfg.DB != nil {
			// TODO: log etc
			_, _ = m.ocfg.DB.Where("thread = ?", m.threadID).Delete(context.TODO())
		}
		return m, nil

	case "list_jobs":
		return m.WithTextMessage(fmt.Sprintf("%s", bgjobs.ListJobs())), nil
	case "undo":
		n := 1
		if len(args) != 1 {
			var err error
			n, err = strconv.Atoi(args[1])
			if err != nil {
				return m.WithError(err), nil
			}
			if n < 1 || n > len(m.convo) {
				return m.WithError(fmt.Errorf("out of range")), nil
			}
		}
		if n >= len(m.convo) {
			m.convo = nil
			m.renderConvo(true)
		} else {
			m.convo = m.convo[:len(m.convo)-n]
			m.renderConvo(false)
		}
		*m = m.WithTextMessage(fmt.Sprintf("undid %d messages now have %d", n, len(m.convo)))
		*m = m.WithTextMessage(fmt.Sprintf("convo roles: %v", m.convo.TopN(10).Roles()))
		if m.ocfg.DB != nil {
			ctx := context.TODO()
			if _, err := m.ocfg.DB.Where("thread = ? AND created_at > ?", m.threadID, m.convo.Top().CreatedAt).Delete(ctx); err != nil {
				return m.WithError(err), nil
			}
		}
		return m, nil
	case "cd":
		if len(args) != 2 {
			return m.WithError(fmt.Errorf("need directory to cd")), nil
		}
		if err := os.Chdir(os.ExpandEnv(strings.Replace(args[1], "~/", "${HOME}/", 1))); err != nil {
			return m.WithError(err), nil
		}
		wd, err := os.Getwd()
		if err != nil {
			return m.WithError(err), nil
		}
		m.addNewMessage("user", fmt.Sprintf("(automated system message) Directory has change, current working directory: %q (user requested)", wd))
		m.renderConvo(false)
		return m, nil

	}
}
