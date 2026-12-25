# Slash Commands

Orchard TUI accepts prefixed commands plus a few bare-word commands. Type `/help` for a quick summary, or `/help all` to also see flags and keybinds.

## Input Modes

| Prefix | Behavior |
| :--- | :--- |
| `/command [args]` | Built-in slash command (this page). |
| `!command [args]` | Run a Bash command (`bash -c`). Output is reported in-chat as a fenced code block with the exit code. Interruptible via Ctrl+C, SIGTERM, or SIGHUP. |
| `:command` | Vim-style command. Supported: `:q`, `:quit`, `:x` — quit the TUI. |

Bare words work without a prefix for: `cd`, `help`, `exit`, `quit`, `stop`.

> **Detection notes:**
> - Multi-line (pasted) input is never treated as a command.
> - Paths like `/foo/bar.txt` are treated as paths, not commands — unless the leading word is a known command (e.g. `/write /tmp/x.txt`).

## Session & Help

| Command | Description |
| :--- | :--- |
| `/help` | Basic help. |
| `/help flags` | Flags help. |
| `/help slash` | Slash-commands help (this page). |
| `/help keybinds` | Keybind help. |
| `/help all` | Flags + slash + keybinds combined. |
| `/stop` | Cancel the current generation (same as Ctrl+C). |
| `/clear` | Wipe the conversation, delete stored thread messages from the database, and re-initialize. |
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
| `/truncate [N]` | Keep only the last N messages (default: 10). Strips auxiliary messages and cancels in-flight generation first. |
| `/compact [N]` | Compress the conversation now (alias: `/compression`). No args uses sensible defaults. `N < 1000` sets a message-count threshold; `N >= 1000` sets a token-count threshold. Wait for compression before sending a new message. |
| `/toggle` | Toggle markdown rendering and re-sync the viewport. |
| `/undo` | Not implemented yet. |

## Configuration

| Command | Description |
| :--- | :--- |
| `/model [name]` | Show the current model, or set it. |
| `/host [url]` | Show the current API host, or set it. **Changing the host resets headers** — re-apply keys (e.g. via `/key` or `/envfile`) if needed. |
| `/role [name]` | Show the current role, or switch to one (validated against available roles). |
| `/think [true\|false]` | Show the current think setting, or set it. |
| `/debug` | Cycle the debug level: 0 → 1 → 2 → 0. |
| `/hide [what]` | Show current state, or toggle hiding of `think`, `calls`, `toolout`, or `usage`. |
| `/skill [name]` | Add a skill. `/skill -<name>` removes one; `/skill -all` removes all. No argument lists loaded skills. |
| `/load <file>` | Append a file's contents (`~` expansion supported) to the prompt suffix. |

## Attachments

| Command | Description |
| :--- | :--- |
| `/attach <path>` | Attach an image to the next message (aliases: `/image`, `/img`). Errors if the file doesn't exist. |

## Listing, Jobs & Approvals

| Command | Description |
| :--- | :--- |
| `/list tools` | List available tools. |
| `/list models` | List models (JSON-formatted `/v1/models` response). |
| `/list roles` | List roles (JSON-formatted). |
| `/list jobs` | List background jobs (JSON-formatted). |
| `/list_jobs` | List background jobs (plain format). |
| `/approve <uuid>` | Approve a pending request by ID. |
| `/deny <uuid>` | Deny a pending request by ID. |

> `/list` with no subcommand shows usage: `/list [models|roles|jobs|tools]`.

## Filesystem

| Command | Description |
| :--- | :--- |
| `/cd <dir>` | Change the working directory (`~` and `$HOME` expansion supported). Injects an automated message noting the new directory so the model is aware. |
| `/write <filename>` | Save the latest assistant message to `filename`. Fails if the file already exists or no assistant message exists. |
| `/writeall <filename>` | Save the entire conversation as indented JSON to `filename`. Fails if the file already exists or the conversation is empty. |

> **Note:** `!cd <dir>` also works — it's special-cased to behave like `/cd <dir>` rather than running through bash.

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