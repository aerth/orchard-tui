# Orchard CLI Flags Reference

All flags below are taken from `orchard --help` output (`flags.txt`). Flags accept single-dash form; most repeatable flags can be passed multiple times.

> **Note:** `-C`, `-c`, `-add-system`, `-delete-thread`, `-guardian-allow`, `-rename-thread`, `-require-confirm`, `-system-template`, `-thread`, `-tool`, `-toolhook`, `-ui-fps`, `-ui-stream` take values of various types (path, string, or list); treat the *Type* column as indicative of the value shape.

## Sessions & Threads

| Flag | Type | Description | Default |
|------|------|-------------|---------|
| `-thread value` | string | Conversation thread ID (if applicable) | — |
| `-rename-thread value` | string | Rename current auto-thread to new uuid/name | — |
| `-delete-thread value` | string | Delete/rename current auto-thread to new uuid/name | — |
| `-db string` | string | Path to SQLite DB file (optional, for persistence). In-memory usage: `file::memory:?cache=shared` | — |
| `-placeholder string` | string | Placeholder text on new conversation | — |
| `-now` | bool | Skip the startup check | off |

## Model & API

| Flag | Type | Description | Default |
|------|------|-------------|---------|
| `-model string` | string | Model (use **only if no env var** is set) | — |
| `-host string` | string | Host URL (use **only if no env var** is set) | — |
| `-temperature float` | float | Sampling temperature; negative uses the model default | `1` |
| `-llm-ctx int` | int | `num_ctx` (0 does not send to API) | — |
| `-llm-seed int` | int | Seed (0 does not send; omitted or `-1` is likely random) | `-1` |
| `-keep-alive int` | int | Keep-alive (0 does not send to API; `-1` for infinite) | `-1` |
| `-mode int` | int | Start mode (`0`, `1`) | — |
| `-bot-name string` | string | Bot name used in some places | `"Orchard"` |
| `-user-name string` | string | User name used in some places | — |

## Conversation History & Compression

| Flag | Type | Description | Default |
|------|------|-------------|---------|
| `-limit-history int` | int | Limit conversation history (number of messages) sent to the LLM | `1000` |
| `-limit-db int` | int | Limit messages loaded from DB at startup (0 = use limit-history) | — |
| `-limit-rounds int` | int | Limit rounds (turns) in the Run loop (`-1` infinite) | `-1` |
| `-autocompress int` | int | Compress conversation after it grows to *n* tokens (0 disables) | `0` |
| `-autocompress-n int` | int | Compress conversation after it grows to *n* messages (0 disables) | `0` |
| `-autocompress-tool int` | int | Compact all tool outputs larger than *n* characters (0 disables; see also `--tool-ephemeral`) | `1000` |
| `-compression-chunk int` | int | Number of messages compressed per chunk | `20` |

## Tools & Permissions

| Flag | Type | Description | Default |
|------|------|-------------|---------|
| `-tool value` | list | Allow tools; comma/space-separated list, repeatable | — |
| `-require-confirm value` | list | Tools allowed but requiring confirmation (comma/space-separated, repeatable) | — |
| `-no-bash` | bool | Remove the bash tool; use toolboxes only | off |
| `-no-run` | bool | Experimental: for external tool runner, use `--fd-tool` | off |
| `-guardian-allow value` | text | Additional text to help the bash guardian identify allowed commands (repeatable) | — |
| `-toolhook value` | string | Shell command line to run after a tool, format `toolname:commandline` (repeatable, quote it). Example: `--toolhook "apply_patch_id:make lint"` or `--toolhook "all:make lint"` | — |
| `-perm value` | string | Session permission mode: `read` (read-only) or `write` (writable). Defaults to `ORCHARD_PERM` env or `write` | `write` |
| `-system-template value` | path | Path to a Go `text/template` file replacing the embedded `system.v1.md` prompt | embedded |
| `-add-system value` | path | Add a file to the sticky system prompt | — |
| `-think value` | string | Thinking level, e.g. `low`, `none`, `false` — **not validated** before sending to the LLM | — |
| `-slow duration` | duration | Sleep between turns (`0` disables) | `0` |

## UI & Rendering

| Flag | Type | Description | Default |
|------|------|-------------|---------|
| `-plain` | bool | Start with rendering off (easier to copy to clipboard; as if Shift+Tab was pressed) | off |
| `-ui-fps value` | int | Max frames per second (UI); see also `--ui-stream` | `30` |
| `-ui-stream value` | value | Frames per second (stream) | — |
| `-hide-think` | bool | Hide thinking output when thinking is enabled | off |
| `-hide-tools int` | int | Truncate tool output to this many chars for printing (`-1` infinite, `0` hidden) | `-1` |
| `-hide-usage` | bool | Hide usage stats when usage is enabled | off |

## Config & Environment

| Flag | Type | Description | Default |
|------|------|-------------|---------|
| `-c value` | path | Config file path (YAML) | — |
| `-e string` | string | Use a different env file (or `none`) instead of `~/.config/orchard/env` | `~/.config/orchard/env` |
| `-C value` | path | Switch directory first | — |

## Logging & Diagnostics

| Flag | Type | Description | Default |
|------|------|-------------|---------|
| `-log-file string` | path | Path for writing JSON log file | `/tmp/orchard.json.log` |
| `-log-level value` | level | One of `debug`, `info`, `warn`, `error` | — |
| `-smoke` | bool | Say hello, list available tools, and exit (no tool calling) | off |
| `-version` | bool | Show version info | off |

---

*Generated from `flags.txt` (92 lines). Flags marked `(repeatable)` or `(list)` may be specified multiple times on the command line.*