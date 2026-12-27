# Orchard TUI Slash Commands

Type any of the following commands into the chat input, prefixed with `/`, to control the TUI, configure the session, or inspect state.

## Core Commands

| Command | Description |
|---------|-------------|
| `/help` | Show basic help. Use `/help slash`, `/help flags`, `/help keybinds`, or `/help all` for more. |
| `/exit` | Quit the application. |
| `/quit` | Same as `/exit`. |
| `/stop` | Cancel in-progress generation (same as Ctrl+C). |
| `/version` | Print the current version and git commit. |
| `/buildinfo` | Print the build timestamp. |
| `/update` | Update Orchard TUI in the background via `go install`. Do not close the program until it completes. |

## Conversation & Messages

| Command | Description |
|---------|-------------|
| `/clear` | Clear the entire conversation history and start a fresh thread. |
| `/truncate [n]` | Truncate the conversation. Positive `n`: keep the last `n` messages (default 10). `0`: same as `/clear`. Negative `n`: cut the beginning up to the `\|n\|`-th most recent user message, keeping it onward. |
| `/compact` or `/compression [N]` | Compress the current conversation now. `N >= 1000` is a token threshold; `N < 1000` is a message count. No argument uses sensible defaults. |
| `/writeall <filename>` | Write the entire conversation as indented JSON to a file. Fails if the file already exists. |
| `/write <filename>` | Write the latest assistant/tool message content to a file. Fails if the file already exists or no such message exists. |
| `/load <filename>` | Append the contents of a file to the current prompt suffix. |

## Configuration

| Command | Description |
|---------|-------------|
| `/model [name]` | Show the current model, or set it to `name`. |
| `/host [url]` | Show the current API host, or set it to `url` (resets headers). |
| `/role [name]` | Show the current role, or switch to `name`. |
| `/think [true\|false]` | Show or set the thinking mode. |
| `/debug` | Cycle the debug level (0 → 1 → 2 → 0). |
| `/skill [name]` | Add a skill. Use `/skill -name` to remove a skill (or `/skill -all` to clear all). |
| `/toggle` | Toggle markdown rendering on/off. |

## Display & Visibility

| Command | Description |
|---------|-------------|
| `/hide [think\|calls\|toolout\|usage]` | Toggle hiding of think blocks, tool calls, tool output, or usage stats. With no argument, shows current hide settings. |
| `/foldall` | Fold (minimize) every message in the conversation. |
| `/unfoldall` | Unfold (expand) every folded message. |

## Jobs & Approvals

| Command | Description |
|---------|-------------|
| `/list_jobs` | List current background jobs. |
| `/approve <id>` | Approve a pending request by UUID. |
| `/deny <id>` | Deny a pending request by UUID. |

## Files & Attachments

| Command | Description |
|---------|-------------|
| `/attach <path>` or `/image <path>` or `/img <path>` | Attach an image file for the next message. |
| `/cd <directory>` | Change the working directory (supports `~/` expansion). |
| `/undo` | Drop the most recent message (cut from the newest end). Repeat to keep popping. |

## Listing

| Command | Description |
|---------|-------------|
| `/list` | Show usage hint. |
| `/list models` | List available models from the API. |
| `/list roles` | List current roles. |
| `/list jobs` | List background jobs. |
| `/list tools` | List available tools. |

## Shell & Vim-Style Commands

In addition to `/` slash commands, the input accepts:

- `!<command>` — Execute a shell command via `bash -c` and inject the output as a user message.
- `:q`, `:quit`, `:x` — Quit the application (vim-style).

## Examples

```
/model claude-3-opus
/host https://api.example.com
/role coder
/think true
/skill -all
/skill security-review
/hide think
/truncate 20
/attach ./screenshot.png
/writeall ./conversation.json
/write ./output.txt
/approve 550e8400-e29b-41d4-a716-446655440000
/cd ~/projects/orchard
!ls -la
```

## Notes

- Unknown slash commands produce a `slash-command "..." not found` error.
- Paths beginning with `/` that are not recognized commands are treated as pasted file paths, not commands (e.g. `/home/user/file.txt`).
- Commands that modify files (`/write`, `/writeall`) refuse to overwrite existing files.
