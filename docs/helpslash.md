# Orchard TUI Slash Commands

Type a command into the chat input prefixed with `/` to control the TUI, change session settings, or inspect state. Unknown commands produce a `slash-command "..." not found` error.

> The authoritative list lives in `slashcommands_list.go` (`slashCommands`), which drives both command detection and tab-completion. This document is generated from `slashcommands.go`.

## Quick Start

```
/help          # basic help
/help all      # flags + slash + keybinds
/help slash    # this page
!ls -la        # run a shell command
:q             # quit (vim-style)
```

## Sessions & Lifecycle

| Command | Description |
|---------|-------------|
| `/help [topic]` | Show help. Topics: `flags`, `slash`, `keybinds`, `all`. No topic shows basic help. |
| `/exit` · `/quit` | Quit the TUI. |
| `/stop` | Cancel in-progress generation (equivalent to Ctrl+C). |
| `/version` | Print version and git commit. |
| `/buildinfo` | Print build timestamp. |
| `/update` | Re-install `github.com/aerth/orchard-tui@latest` in the background via `go install` (uses the current binary's directory as `GOBIN`). Runs asynchronously — leave the program open until it reports completion. |

## Conversation History

| Command | Description |
|---------|-------------|
| `/clear` | Empty the conversation, reset render state, and delete persisted thread rows from the DB. |
| `/truncate [n]` | Trim history. `n > 0`: keep the last `n` messages (default **10**). `n == 0`: same as `/clear`. `n < 0`: cut everything before the `\|n\|`-th most recent user message. Runs registered mutation hooks after trimming. |
| `/undo` | Drop the single most recent message. Repeat to keep popping. |
| `/compact` · `/compression [N]` | Compress history now. `N >= 1000` is treated as a **token** threshold; `N < 1000` as a **message count**. No argument uses defaults. |
| `/foldall` · `/unfoldall` | Fold or unfold every non-aux message in the conversation. |

## Exporting

| Command | Description |
|---------|-------------|
| `/write <filename>` | Write the most recent non-empty assistant/tool message content. |
| `/writeall <filename>` | Write the whole conversation as indented JSON. |
| `/writereq <filename>` | Write the exact `mllm.ChatRequest` sent to the API as JSON (useful for debugging prompt caching). |

All three refuse to overwrite an existing file and require a filename argument.

## Configuration

| Command | Description |
|---------|-------------|
| `/model [name]` | Print the current model, or switch to `name`. |
| `/host [url]` | Print the current API host, or set it. **Resets headers** — re-apply keys with `/key` or `/envfile`. |
| `/role [name]` | Print the current role, or switch (validated against known roles). |
| `/think [value]` | Print or set thinking mode. `true`/`false` strings are coerced to booleans. |
| `/skill [name]` | Add a skill to the session. `/skill -name` removes one; `/skill -all` clears the list. |
| `/debug` | Cycle the debug level: `0 → 1 → 2 → 0`. |
| `/toggle` | Toggle markdown rendering and refresh both viewports. |
| `/editor` | Open the editor for the current input. |

## Display

| Command | Description |
|---------|-------------|
| `/hide [what]` | Toggle display of `think`, `calls`, `toolout`, or `usage`. With no argument, prints the current hide settings. |
| `/list models` | List models from the API (`/v1/models`) as indented JSON. |
| `/list roles` | List configured roles as JSON. |
| `/list jobs` | List background jobs as JSON. |
| `/list tools` | List tool names available in the toolbox. |
| `/list` | Show usage hint. |
| `/list_jobs` | Print background jobs (plain text form). |

## Approvals

| Command | Description |
|---------|-------------|
| `/approve <uuid>` | Approve a pending request by UUID. |
| `/deny <uuid>` | Deny a pending request by UUID. |

Errors if the ID is missing, unparseable, or not a known pending request.

## Files & Images

| Command | Description |
|---------|-------------|
| `/attach <path>` · `/image <path>` · `/img <path>` | Queue an image for the next message; the status line's image counter updates immediately. |
| `/load <filename>` | Read a file (tilde-expanded) and inject it into the conversation as a user message tagged with the filename. |
| `/cd <directory>` | Change the working directory (`~/` and `~` expanded) and post an automated system-style notice with the new path. |

## Shell & Vim Commands

| Syntax | Description |
|--------|-------------|
| `!<command>` | Run via `bash -c`; the command, exit code, and fenced output are injected as a user message. Cancellable with SIGINT/SIGTERM/SIGHUP. |
| `:q` · `:quit` · `:x` | Quit the TUI (vim-style). |

Note: `!cd <path>` runs as a shell command and therefore does **not** change the TUI's directory — use `/cd` instead.

## Prefixless Words

These bare words work without a `/` prefix (single-word only): `help`, `cd`, `exit`, `quit`, `stop`.

## Examples

```
/model claude-opus-4-5
/host https://api.example.com/v1
/role coder
/think true
/skill security-review
/skill -all
/hide toolout
/truncate -3
/writeall ./convo.json
/approve 550e8400-e29b-41d4-a716-446655440000
/cd ~/projects/orchard
!git status
:q
```

## Gotchas

- **Paths vs. commands.** A leading `/` followed by another `/` (e.g. `/home/user/file.txt`) is treated as a pasted path, not a command — unless the first word is a known command such as `/write /tmp/out.txt`.
- **Multi-line pastes** are never interpreted as commands.
- **No overwrite.** `/write`, `/writeall`, and `/writereq` fail if the target file exists.
- **Headers reset.** `/host <url>` clears headers; reconfigure credentials afterwards.
- **Async work.** `/update` and `/compact` return immediately and report back through the UI.