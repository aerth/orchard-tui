package main

import (
	"flag"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/aerth/mostly/mllm"
	"github.com/aerth/orchard"
	"github.com/aerth/orchard-tui/pkg/rendering"
	"github.com/aerth/orchard-tui/pkg/uistream"
	"github.com/aerth/orchard/pkg/builtintools"
)

var uifps = 30

func withFps() {
	programOptions = append(programOptions, tea.WithFPS(uifps))
}

// Flags for TUI/Session see [global] see [mllm.Flags] see [orchard.Flags]
func Flags(dbfile *string, smoketest *bool) {
	flag.StringVar(&logfilename, "log-file", logfilename, "path for writing JSON log file")
	flag.BoolVar(&nowflag, "now", nowflag, "dont perform startup check")
	flag.IntVar(&startMode, "mode", startMode, "start mode (0,1)")
	flag.StringVar(&placeholder, "placeholder", placeholder, "placeholder on new conversation")
	flag.BoolFunc("plain", "start with rendering off, making it easier to copy to clipboard (as if you pressed shift+tab)", func(s string) error {
		rendering.ToggleMdRend(false, 0)
		return nil
	})
	flag.StringVar(&global.envFile, "e", global.envFile, "use a different env file (or 'none') instead of ~/.config/orchard/env")

	if dbfile != nil {
		flag.StringVar(dbfile, "db", *dbfile, "path to sqlite db file (optional, for persistence. in-memory usage: \"file::memory:?cache=shared\")")
	}
	//flag.BoolVar(&addbash, "bash", addbash, "add the default bash tool even when using toolbox tools")
	flag.Func("guardian-allow", "additional text to help bash guardian identify allowed commands, may be used multiple times", func(s string) error {
		builtintools.AddGuardPrompt(s)
		return nil
	})
	mllm.Defaults.From = "Orchard"
	flag.Func("ui-fps", fmt.Sprintf("max frames per second (UI) see also ui-stream (default %d)", uifps), func(s string) error {
		n, err := strconv.Atoi(s)
		if err != nil {
			return err
		}
		if n < 0 || n > 240 {
			return fmt.Errorf("pick 1-240 (probably 30, 10, 60)")
		}
		uifps = n
		return nil
	})
	flag.Func("ui-stream", "frames per second (STREAM)", func(s string) error {
		n, err := strconv.Atoi(s)
		if err != nil {
			return err
		}
		if n < 0 || n > 240 {
			return fmt.Errorf("pick 1-240 (probably 3)")
		}
		uistream.Refresh = time.Second / time.Duration(n)
		return nil
	})
	flag.StringVar(&mllm.Defaults.From, "bot-name", mllm.Defaults.From, "bot name used in some places")
	flag.StringVar(&global.Username, "user-name", global.Username, "user name used in some places")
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
		// in prohibition.go
		toolName = strings.ReplaceAll(toolName, ",", " ")
		approvals.allowedToolNames = append(approvals.allowedToolNames, strings.Fields(toolName)...)
		return nil
	})
	flag.Func("require-confirm", "add one or comma/space-separated list of tools to be allowed but confirmation is needed. may be used multiple times.", func(toolName string) error {
		// in prohibition.go
		toolName = strings.ReplaceAll(toolName, ",", " ")
		approvals.allowedToolNames = append(approvals.allowedToolNames, strings.Fields(toolName)...)
		approvals.needsApprovals = append(approvals.needsApprovals, strings.Fields(toolName)...)
		return nil
	})
}
