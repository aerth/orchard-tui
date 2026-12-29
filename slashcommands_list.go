package main

import (
	"slices"
	"strings"
)

// slashCommands is the single source of truth for slash commands, used by
// [knownSlashCommand] (command detection) and tab-completion. Keep in sync
// with docs/helpslash.md.
var slashCommands = []string{
	"help", "exit", "quit", "stop", "attach", "image", "img", "update",
	"version", "buildinfo", "approve", "deny", "think", "model", "list",
	"host", "hide", "debug", "load", "skill", "truncate", "toggle", "editor",
	"compact", "compression", "role", "clear", "list_jobs", "undo",
	"cd", "write", "writeall", "writereq", "foldall", "unfoldall",
}

// slashCommandDescriptions gives a one-line summary of each command, shown
// in the tab-completion popup.
var slashCommandDescriptions = map[string]string{
	"help":        "show help ([flags|slash|keybinds|all])",
	"exit":        "quit the TUI",
	"quit":        "quit the TUI",
	"stop":        "cancel generation (like ctrl+c)",
	"attach":      "attach an image to the next message",
	"image":       "attach an image to the next message",
	"img":         "attach an image to the next message",
	"update":      "self-update via go install @latest",
	"version":     "print version and git commit",
	"buildinfo":   "print build info",
	"approve":     "approve a pending tool request by ID",
	"deny":        "deny a pending tool request by ID",
	"think":       "show or set think mode",
	"model":       "show or switch the model",
	"list":        "list [models|roles|jobs|tools]",
	"host":        "show or set the API host URL",
	"hide":        "toggle hiding [think|calls|toolout|usage]",
	"debug":       "cycle debug level",
	"load":        "load a file into the conversation",
	"skill":       "add/remove a skill (-name to remove)",
	"truncate":    "truncate convo to N messages",
	"toggle":      "toggle markdown rendering",
	"editor":      "open the external editor",
	"compact":     "compress the conversation now",
	"compression": "compress the conversation now",
	"role":        "show or switch the active role",
	"clear":       "clear the conversation",
	"list_jobs":   "list background jobs",
	"undo":        "drop the most recent message",
	"cd":          "change working directory",
	"write":       "write latest assistant message to file",
	"writeall":    "write whole conversation as JSON",
	"writereq":    "write last API request as JSON",
	"foldall":     "fold all messages",
	"unfoldall":   "unfold all messages",
}

// slashCommandDesc returns the one-line description of a command.
func slashCommandDesc(name string) string { return slashCommandDescriptions[name] }

// SlashCommands returns the list of known slash commands (without "/").
func SlashCommands() []string { return slashCommands }

func knownSlashCommand(val string) bool {
	cmd, _ := strings.CutPrefix(val, "/")
	first, _, _ := strings.Cut(cmd, " ")
	return slices.Contains(slashCommands, first)
}
