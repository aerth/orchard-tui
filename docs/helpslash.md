Here's the new version of `docs/helpslash.md`, derived strictly from what `slashcommands.go` actually implements:

```markdown
# Slash Commands

Orchard TUI supports three kinds of prefixed input, plus a few bare-word commands.

## Input Modes

| Prefix | Behavior |
| :--- | :--- |
| `/command [args]` | Built-in slash command (this page). |
| `!command [args]` | Run a **Bash** shell command (`bash -c`). Output is reported as a message in a fenced code block, including the exit code. Interruptible via Ctrl+C / SIGTERM / SIGHUP. |
| `:command [args]` | Vim-style command. Supported: `:q`, `:quit`, `:x` (quit the TUI). |

> **Notes on detection:** Multi-line pasted text is never treated as a command, and paths like `/foo/bar.txt` are recognized as paths, not commands. Bare words also work without a prefix: `cd`, `help`, `exit`, `quit`, `stop`.

## Session & Help

| Command | Description |
| :--- | :--- |
| `/help` | Show basic help. |
| `/help flags` | Show flags help. |
| `/help slash` | Show this slash-commands help. |
| `/help keybinds` | Show keybind help. |
| `/help all` | Show flags + slash + keybind help. |
| `/stop` | Cancel current generation (same as Ctrl+C). |
| `/clear` | Wipe the conversation, delete stored thread messages, and re-initialize. |
| `/exit`, `/quit` | Quit the TUI. |

## Info & Updates

| Command | Description |
| :--- | :--- |
| `/version` | Print version and git commit. |
| `/buildinfo` | Print build time. |
| `/update` | Reinstall the latest `orchard-tui` in the background via `go install`. **Restart required** to run the new version. |

## Conversation Control

| Command | Description |
| :--- | :--- |
| `/truncate [N]` | Cut the conversation to the last N messages (default: 10). Cancels generation first. |
| `/compact [N]` | Compress the conversation now (alias: `/compression`). No args uses defaults. `N < 1000` sets a message-count threshold; `N >= 1000` sets a token-count threshold. Wait for compression before sending a new message. |
| `/undo` | Not implemented yet. |

## Configuration

| Command | Description |
| :--- | :--- |
| `/model [name]` | Show current model, or set it (via reconfig). |
| `/host [url]` | Show current API host, or set it. **Changing the host resets headers** — re-apply keys via `/key` or `/envfile`. |
| `/role [name]` | Show the current role, or switch to one (validated against available roles). |
| `/think [true\|false]` | Show or set "think" mode. |
| `/debug` | Cycle the debug level through 0 → 1 → 2. |
| `/hide [what]` | Show current state, or toggle hiding of `think`, `calls`, `toolout`, or `usage`. |
| `/skill <name>` | Add a skill to the active set. |
| `/skill -<name>` | Remove a skill (`/skill -all` removes all). |
| `/load <file>` | Append a file's contents (with `~` expansion) to the prompt suffix. |

## Attachments

| Command | Description |
| :--- | :--- |
| `/attach <path>` | Attach an image to the next message. Aliases: `/image`, `/img`. |

## Background Jobs & Approvals

| Command | Description |
| :--- | :--- |
| `/list tools` | List available tools. |
| `/list models` | List models (from `/v1/models` response, JSON-formatted). |
| `/list roles` | List roles. |
| `/list jobs` | List background jobs. |
| `/list_jobs` | List background jobs (same info, plain format). |
| `/approve <uuid>` | Approve a pending request by ID. |
| `/deny <uuid>` | Deny a pending request by ID. |

## Filesystem

| Command | Description |
| :--- | :--- |
| `/cd <dir>` | Change the working directory (`~` and `$HOME` expansion supported). Injects an automated message noting the new directory so the model is aware. |
| `/write <filename>` | Save the latest assistant message to `filename`. Fails if the file already exists. |
| `/writeall <filename>` | Save the entire conversation (convo slice) as indented JSON to `filename`. Fails if the file already exists or the convo is empty. |

> Note: `!cd <dir>` also works — it is treated as `/cd <dir>` rather than run through bash.

## Examples

```text
/help all
/model gpt-5.2
/host https://api.example.com
/skill -coding
/load ~/notes/personality.md
/image ./screenshot.png
/truncate 20
/compact 1500
/deny 3f1c9a2e-0b44-4c8f-9f1a-2d7e6b5a8c01
!ls -la
:q
```
```

Key corrections vs. the old doc: `/compress` and `/shrink` aren't real commands (the code implements `compact` and `compression` only), `/truncate` was missing entirely, and the old `!cd` example was misleading (the code special-cases it to behave like `/cd`).