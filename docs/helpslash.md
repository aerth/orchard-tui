# Slash Commands

Use the `/` prefix to execute various commands within the Orchard TUI.

## Overview

| Command | Description | Arguments |
| --- | --- | --- |
| `/help` | Display help information, including flags and keybinds. | None |
| `/attach` | `<file_path>` | Attach an image for the next message. |
| `/image` | `<file_path>` | Alias for `/attach`. |
| `/img` | `<file_path>` | Alias for `/attach`. |
| `/update` | Check for and install the latest version of Orchard TUI. | None |
| `/version` | Display the current version and git commit. | None |
| `/buildinfo` | Display the build time. | None |
| `/approve` | `<uuid>` | Approve a pending request using its UUID. |
| `/deny` | `<uuid>` | Deny a pending request using its UUID. |
| `/think` | `<true|false>` | Toggle the "think" mode. |
| `/model` | `[<model_name>]` | View or change the current model. |
| `/list` | `[models|roles|jobs]` | List available models, roles, or background jobs. |
| `/host` | `[<url>]` | View or reconfigure the host URL. |
| `/hide` | `[think|calls|toolout|usage]` | Toggle the display of specific metadata (think, tool calls, tool output, or usage stats). |
| `/debug` | None | Cycle through debug modes (0, 1, 2). |
| `/load` | `<file_path>` | Load content from a file into the prompt suffix. |
| `/skill` | `[<name>|-<name>]` | Load or remove skills. Use `-` to remove a skill name. |
| `/compact` | `/compression` | Compact the current conversation (compression). |
| `/role` | `[<role_name>]` | View or change the current role. |
| `/clear` | None | Clear the current conversation and reset the environment. |
| `/list_jobs` | None | List all current background jobs. |
| `/undo` | None | Undo action (not implemented). |
| `/cd` | `<directory>` | Change the current working directory. |

## Special Commands

### Shell Execution
You can execute shell commands by prefixing them with `!` or `:`.
- `!command`: Execute via Bash.
- `:command`: Execute via VCMD.

Example: `!ls -la`
The output will be displayed in a code fence in the chat.

## Notes
- **Update**: Running `/update` will trigger a background installation. Please do not close the program until it completes.
- **CD**: The `/cd` command supports tilde (`~`) expansion.
- **Hide**: If you want to toggle a setting, use the specific keyword (e.g., `/hide think`).
