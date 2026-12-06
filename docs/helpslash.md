# Slash Commands

Use the following slash commands in the chat to perform various actions and manage your session.

## Commands

### General
| Command | Description |
| :--- | :--- |
| `/help` | Display help information and keybindings. |
| `/version` | Show the current version of the application. |
| `/buildinfo` | Show the build time information. |
| `/clear` | Clear the current conversation history and reset the session. |
| `/undo [n]` | Undo the last `n` messages in the conversation. |
| `/hide [think\|calls\|toolout\|usage]` | Toggle the visibility of specific output types (think, tool calls, tool output, or usage stats). |
| `/debug` | Cycle through debug levels (0-2) to increase verbosity of information. |
| `/load [file]` | Load content from a file and append it to the prompt suffix. |
| `/skill [name]` | Add a skill (e.g., `/skill python`) or remove it (e.g., `/skill -python`). |

### Context & Configuration
| Command | Description |
| :--- | :--- |
| `/model [name]` | Show the current model or switch to a different model. |
| `/host [url]` | Show the current host or update it. (Note: headers are reset when updating host). |
| `/role [name]` | Show the current role or switch to a different predefined role. |
| `/think [true\|false]` | Toggle the "think" mode for the LLM. |
| `/list [models\|roles\|jobs]` | List available models, roles, or active background jobs. |
| `/list_jobs` | List all current background jobs. |
| `/compact` | Start compressing the conversation history to manage context window usage. |

### System & Execution
| Command | Description |
| :--- | :--- |
| `!` | Prefix for shell commands (e.g., `!ls`). Executes the command in bash. |
| `/cd [dir]` | Change the current working directory. |
| `/attach [path]` | `/image [path]` | Attach a file/image for the next message. |
| `/update` | Update the Orchard TUI to the latest version in the background. |
| `/approve [id]` | Approve a pending request using the provided UUID. |
| `/deny [id]` | Deny a pending request using the provided UUID. |

## Examples

- **Shell Execution:** `!ls -la`
- **Changing Directory:** `/cd ~/projects`
- **Switching Models:** `/model gpt-4o`
- **Clearing History:** `/clear`
- **Viewing Jobs:** `/list jobs`
