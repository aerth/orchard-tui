# Help Flags

Use the following flags when running `bin/orchard-tui` to configure the application behavior.

## General Configuration

| Flag | Description | Default |
| :--- | :--- | :--- |
| `-C value` | Switch directory first. | - |
| `-e string` | Use a different environment file (or `none`) instead of `~/.config/orchard/env`. | - |
| `-db string` | Path to SQLite database file for persistence. (Use `file::memory:?cache=shared` for in-memory). | - |
| `-host string` | Host URL (ONLY if no environment variable is set). | - |
| `-model string` | Model to use (ONLY if no environment variable is set). | - |
| `-now` | Do not perform startup check. | - |
| `-version` | Show version information. | - |
| `-user-name string` | User name used in some places. | - |
| `-bot-name string` | Bot name used in some places. | `"Orchard"` |

## LLM & Conversation Settings

| Flag | Description | Default |
| :--- | :--- | :--- |
| `-llm-ctx int` | LLM number of context tokens (0 does not send to API). | - |
| `-llm-seed int` | LLM seed. (0 does not send to API; omitted or `-1` is likely random). | `-1` |
| `-temperature float` | Temperature setting. Negative values use model default. | `1` |
| `-limit-history int` | Limit history (conversation) given to the LLM. | `1000` |
| `-limit-rounds int` | Limit rounds (turns) in the loop. (`-1` for infinite). | `-1` |
| `-keep-alive int` | Keep-alive interval. (`0` does not send to API; `-1` for infinite). | `-1` |
| `-mode int` | Start mode (0, 1). | - |
| `-thread value` | Conversation thread ID (if applicable). | - |
| `-rename-thread value` | Rename current auto-thread to new UUID/name. | - |
| `-delete-thread value` | Rename current auto-thread to new UUID/name. | - |
| `-placeholder string` | Placeholder text on new conversations. | - |
| `-think value` | Think value (e.g., 'low', 'none', 'false'). **Not validated** before sending to LLM. | - |

## Tool Configuration

| Flag | Description | Default |
| :--- | :--- | :--- |
| `-tool value` | Add one or comma/space-separated list of tools to be allowed. (Can be used multiple times). | - |
| `-guardian-allow value` | Additional text to help Bash Guardian identify allowed commands. (Can be used multiple times). | - |
| `-require-confirm value` | Add one or comma/space-separated list of tools to be allowed but confirmation is needed. (Can be used multiple times). | - |
| `-toolhook value` | Add tool hook (shell command for after running tool by name). Format: `toolname:commandline`. (Example: `--toolhook "all:make lint"`). | - |
| `-tool-ephemeral int` | Forget tool outputs after this many messages. | `20` |
| `-autocompress-tool int` | Compact all tool outputs larger than `n` characters (0 to disable, see also `--tool-ephemeral`). | `1000` |
| `-no-bash` | Remove Bash tool; only use toolboxes. | - |
| `-no-run` | Experimental: for external tool runner, use `--tool-fd`. | - |

## UI & Output Settings

| Flag | Description | Default |
| :--- | :--- | :--- |
| `-ui-fps value` | Max frames per second (UI). | `30` |
| `-ui-stream value` | Frames per second (STREAM). | - |
| `-hide-think` | Hide thinking when thinking is enabled. | - |
| `-hide-tools int` | Truncate tool output for printing to `n` chars. (Negative = infinite, 0 = hidden). | `-1` |
| `-hide-usage` | Hide usage when usage is enabled. | - |
| `-plain` | Start with rendering off, making it easier to copy to clipboard (similar to `shift+tab`). | - |
| `-autocompress int` | Compress conversation after it grows to `n` tokens (0 to disable). | `0` |
| `-autocompress-n int` | Compress conversation after it grows to `n` messages (0 to disable). | `0` |
| `-slow duration` | Sleep between turns. | `0` |
| `-smoke` | Say hello, list available tools, and exit (no tool calling). | - |
| `-add-system value` | Add a file to the sticky system prompt. | - |

## Logging & Debugging

| Flag | Description | Default |
| :--- | :--- | :--- |
| `-log-file string` | Path for writing JSON log file. | `"/tmp/orchard.json.log"` |
| `-log-level value` | Log level: `debug`, `info`, `warn`, `error`. | - |