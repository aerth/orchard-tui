Based on the `slashcommands.go` file, here is a new version of the `docs/helpslash.md` documentation.

```markdown
# Slash Commands

Use the `/` prefix to execute commands directly from the prompt. You can also use `!` for shell commands and `:` for VCMD commands.

## General Command Syntax

- `/command [args]` - Standard slash command.
- `!command [args]` - Executes the command in a **Bash** shell. The output is displayed in a code block.
- `:command [args]` - Executes a **VCMD** (Virtual Command). Use `:q`, `:quit`, or `:x` to exit.

---

## Navigation & System

| Command | Description | Usage |
| :--- | :--- | :--- |
| `/help` | Display this help menu. | `/help` |
| `/version` | Show version and git commit. | `/version` |
| `/buildinfo` | Show build time. | `/buildinfo` |
| `/update` | Download and install the latest version of Orchard TUI in the background. | `/update` |
| `/cd [dir]` | Change the current working directory. Supports `~/` expansion. | `/cd ~/projects` |
| `/clear` | Clear the conversation history and reset the session. | `/clear` |

## Configuration & Models

| Command | Description | Usage |
| :--- | :--- | :--- |
| `/model` | Show or set the current LLM model. | `/model` (view) / `/model <name>` (set) |
| `/host` | Show or set the LLM host URL. Resets headers on change. | `/host` (view) / `/host <url>` (set) |
| `/think` | Show or toggle the "think" mode. | `/think` (view) / `/think true/false` (toggle) |
| `/hide` | Toggle visibility of specific UI elements. | `/hide [think\|calls\|toolout\|usage]` |
| `/debug` | Cycle through debug levels (0, 1, 2). | `/debug` |
| `/role` | Show or set the current user role. | `/role` (view) / `/role <name>` (set) |
| `/skill` | Add or remove skills from the active context. | `/skill <name>` (add) / `/skill -<name>` (remove) |
| `/load` | Load content from a file into the prompt suffix. | `/load <filename>` |

## Data & Operations

| Command | Description | Usage |
| :--- | :--- | :--- |
| `/list` | List available items for models, roles, or jobs. | `/list [models\|roles\|jobs]` |
| `/list_jobs` | List all currently running background jobs. | `/list_jobs` |
| `/tools` | List available tools in the toolbox. | `/tools` |
| `/tools update` | Update tools (Not implemented). | `/tools update` |
| `/tools install` | Install tools (Not implemented). | `/tools install` |
| `/attach` | Attach a file/image to the next message. | `/attach <path>` (aliases: `/image`, `/img`) |
| `/approve` | Approve a pending request by ID. | `/approve <uuid>` |
| `/deny` | Deny a pending request by ID. | `/deny <uuid>` |
| `/compress` | Compress the conversation history (Shrink). | `/compress` (aliases: `/compact`, `/shrink`) |
| `/undo` | Undo the last action (Not implemented). | `/undo` |

---

## Examples

- **Change directory:** `!cd ~/Downloads`
- **Switch model:** `/model gpt-4o`
- **Toggle Tool Output:** `/hide toolout`
- **Add a tool skill:** `/skill coding`
- **Remove a skill:** `/skill -coding`
- **Attach an image:** `/image ./screenshot.png`
```