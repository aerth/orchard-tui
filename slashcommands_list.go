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

// SlashCommands returns the list of known slash commands (without "/").
func SlashCommands() []string { return slashCommands }

func knownSlashCommand(val string) bool {
	cmd, _ := strings.CutPrefix(val, "/")
	first, _, _ := strings.Cut(cmd, " ")
	return slices.Contains(slashCommands, first)
}
