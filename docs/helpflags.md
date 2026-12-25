# Orchard TUI — Command-Line Flags

Reference for all flags accepted by `orchard-tui` at startup.

> **Tip:** Like most Go CLI programs, a single leading dash is the convention (`-flag value`), but double dashes (`--flag value`) also work — examples below use both.

## Flag Basics

- **Types:** `string` / `value` (text), `int`, `float`, `duration` (e.g. `5s`, `1m`). Flags listed as *bool* take no argument.
- **Repeatable flags** accept one or comma/space-separated lists and can be passed multiple times (marked ⟳ in the tables).
- **Defaults** appear in the last column; `—` means no default is documented.

## General & Configuration

| Flag | Type | Description | Default |
| :--- | :--- | :--- | :--- |
| `-C` | value | Switch directory first. | — |
| `-c` | value | Config file path (YAML). | — |
| `-e` | string | Use a different env file (or `none`) instead of `~/.config/orchard/env`. | — |
| `-db` | string | Path to sqlite db file (optional, for persistence). In-memory usage: `file::memory:?cache=shared`. | — |
| `-host` | string | Host URL — **only** if no env var is set. | — |
| `-model` | string | Model — **only** if no env var is set. | — |
| `-mode` | int | Start mode (`0`, `1`). | — |
| `-bot-name` | string | Bot name used in some places. | `Orchard` |
| `-user-name` | string | User name used in some places. | — |
| `-now` | bool | Don't perform startup check. | off |
| `-version` | bool | Show version info. | off |

## Conversation & Threads

| Flag | Type | Description | Default |
| :--- | :--- | :--- | :--- |
| `-thread` | value | Conversation thread ID (if applicable). | — |
| `-rename-thread` | value | Rename current auto-thread to a new uuid/name. | — |
| `-delete-thread` | value | Delete the current auto-thread and re-key it under a new uuid/name. | — |
| `-add-system` | value | Add a file to the sticky system prompt. | — |
| `-placeholder` | string | Placeholder on a new conversation. | — |
| `-limit-history` | int | Limit history (conversation) given to the LLM. | `1000` |
| `-limit-rounds` | int | Limit rounds (turns) in the loop (`-1` = infinite). | `-1` |
| `-slow` | duration | Sleep between turns (`0` disables). | `0` |
| `-smoke` | bool | Say hello, list available tools, and exit (no tool calling). | off |

## Model & Sampling

| Flag | Type | Description | Default |
| :--- | :--- | :--- | :--- |
| `-llm-ctx` | int | LLM `num_ctx` (`0` does not send to API). | — |
| `-llm-seed` | int | LLM seed if necessary (`0` does not send to API; omitted or `-1` is likely "random"). | `-1` |
| `-temperature` | float | Temperature; negative uses the model default. | `1` |
| `-keep-alive` | int | Keep-alive (`0` does not send to API; `-1` = infinite). | `-1` |
| `-think` | value | Think value, such as `low`, `none`, or `false`. **Not validated** before sending to the LLM. | — |

## Tools & Safety

| Flag | Type | Description | Default |
| :--- | :--- | :--- | :--- |
| `-tool` | value ⟳ | Add one or comma/space-separated list of tools to be allowed; may be used multiple times. | — |
| `-guardian-allow` | value ⟳ | Additional text to help the bash guardian identify allowed commands; may be used multiple times. | — |
| `-require-confirm` | value ⟳ | Add one or comma/space-separated list of tools that are allowed but require confirmation; may be used multiple times. | — |
| `-no-bash` | bool | Remove the bash tool; only use toolboxes. | off |
| `-no-run` | bool | Experimental: for external tool runner, use `--tool-fd`. | off |
| `-tool-ephemeral` | int | Forget tool outputs after this many messages (`0` disables). | `10` |
| `-toolhook` | value ⟳ | Tool hook — a shell command line run after a named tool, format `toolname:commandline` (use quotes). May be used multiple times. Example: `--toolhook "apply_patch_id:make lint"` or `--toolhook "all:make lint"`. | — |

## Context Compression

| Flag | Type | Description | Default |
| :--- | :--- | :--- | :--- |
| `-autocompress` | int | Compress conversation after it grows to *n* tokens (`0` disables). | `0` |
| `-autocompress-n` | int | Compress conversation after it grows to *n* messages (`0` disables). | `0` |
| `-autocompress-tool` | int | Compact all tool outputs larger than *n* characters (`0` disables; see `-tool-ephemeral`). | `1000` |

## UI & Rendering

| Flag | Type | Description | Default |
| :--- | :--- | :--- | :--- |
| `-plain` | bool | Start with rendering off, making it easier to copy to the clipboard (as if you pressed shift+tab). | off |
| `-ui-fps` | value | Max frames per second (UI); see also `-ui-stream`. | `30` |
| `-ui-stream` | value | Frames per second (stream). | — |
| `-hide-think` | bool | Hide thinking when thinking is enabled. | off |
| `-hide-usage` | bool | Hide usage when usage is enabled. | off |
| `-hide-tools` | int | For printing, truncate tool output to this many characters (negative = infinite, zero = hidden). | `-1` |

## Logging & Diagnostics

| Flag | Type | Description | Default |
| :--- | :--- | :--- | :--- |
| `-log-file` | string | Path for writing the JSON log file. | `"/tmp/orchard.json.log"` |
| `-log-level` | value | One of `debug`, `info`, `warn`, `error`. | — |

## Examples

```bash
# Start in a project dir with a config file and a specific model
orchard-tui -C ~/projects/demo -c config.yaml -model gpt-5

# Allow two tools, require confirmation for destructive ones
orchard-tui -tool "read_file,search" -require-confirm "write_file,delete"

# Run a hook after every tool call
orchard-tui --toolhook "all:make lint"

# Aggressive context compression for long sessions
orchard-tui -autocompress 4000 -autocompress-tool 500 -autocompress-n 20
```