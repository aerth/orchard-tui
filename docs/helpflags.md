# Orchard TUI — Command-Line Flags

Reference for Orchard TUI command-line options. Flags may use a single dash (`-`) prefix unless noted otherwise.

## Quick Reference

| Flag | Type | Default | Description |
|------|------|---------|-------------|
| `-version` | — | — | Show version info |
| `-c` | value | — | Config file path (yaml) |
| `-C` | value | — | Switch directory first |
| `-now` | — | — | Don't perform startup check |
| `-smoke` | — | — | Say hello, list tools available, and exit (no tool calling) |
| `-plain` | — | — | Start with rendering off, making it easier to copy to clipboard |

---

## General & Lifecycle

| Flag | Description |
|------|-------------|
| `-version` | Show version info |
| `-c value` | Config file path (yaml) |
| `-C value` | Switch directory first |
| `-now` | Don't perform startup check |
| `-smoke` | Say hello, list tools available, and exit (no tool calling) |
| `-plain` | Start with rendering off, making it easier to copy to clipboard (as if you pressed `Shift`+`Tab`) |

---

## Configuration & Environment

| Flag | Description |
|------|-------------|
| `-e string` | Use a different env file (or `'none'`) instead of `~/.config/orchard/env` |
| `-host string` | Host URL (**ONLY if no env var**) |
| `-model string` | Model (**ONLY if no env var**) |
| `-perm value` | Session permission mode: `read` (read-only) or `write` (writable). Defaults to `ORCHARD_PERM` env or `'write'` |

---

## Conversation & Threads

| Flag | Description |
|------|-------------|
| `-thread value` | Conversation thread ID (if applicable) |
| `-rename-thread value` | Rename current auto-thread to new uuid/name |
| `-delete-thread value` | Rename current auto-thread to new uuid/name |
| `-placeholder string` | Placeholder on new conversation |
| `-bot-name string` | Bot name used in some places (default `"Orchard"`) |
| `-user-name string` | User name used in some places |

---

## LLM Settings

| Flag | Type | Default | Description |
|------|------|---------|-------------|
| `-llm-ctx` | int | — | LLM `num_ctx` (0 does not send to API) |
| `-llm-seed` | int | `-1` | LLM seed if necessary (0 does not send to API. Omitted or `-1` is likely 'random') |
| `-temperature` | float | `1` | Temperature, negative will use model default |
| `-think` | value | — | Think value, such as `'low'` or `'none'` or `'false'`. This is **not validated** before sending to LLM |
| `-limit-history` | int | `1000` | Limit convo history (number of messages) when sending to LLM |
| `-limit-rounds` | int | `-1` | Limit rounds (turns) in the Run loop (`-1` infinite) |
| `-keep-alive` | int | `-1` | Keep-alive (`0` does not send to API, use `-1` for infinite) |

---

## Compression

| Flag | Type | Default | Description |
|------|------|---------|-------------|
| `-autocompress` | int | `0` | Compress conversation after it grows to n tokens (`0` disable) |
| `-autocompress-n` | int | `0` | Compress conversation after it grows to n messages (`0` disable) |
| `-autocompress-tool` | int | `1000` | Compact all tool outputs that are larger than n characters (`0` disable, see also `--tool-ephemeral`) |
| `-compression-chunk` | int | `20` | Number of messages compressed per chunk |

---

## UI / Display

| Flag | Type | Default | Description |
|------|------|---------|-------------|
| `-ui-fps` | value | `30` | Max frames per second (UI). See also `ui-stream` |
| `-ui-stream` | value | — | Frames per second (STREAM) |
| `-hide-think` | — | — | Hide thinking when thinking is enabled |
| `-hide-usage` | — | — | Hide usage when usage is enabled |
| `-hide-tools` | int | `-1` | For printing, truncate tool output to this many chars. Negative = infinite, zero = hidden |
| `-slow` | duration | `0` | Sleep between turns (`0` disabled) |
| `-mode` | int | — | Start mode (`0`, `1`) |

---

## Tools & Permissions

| Flag | Description |
|------|-------------|
| `-no-bash` | Remove bash tool, only use toolboxes |
| `-no-run` | Experimental: for external tool runner, use `--fd-tool` |
| `-tool value` | Add one or comma/space-separated list of tools to be allowed. May be used multiple times |
| `-require-confirm value` | Add one or comma/space-separated list of tools to be allowed but confirmation is needed. May be used multiple times |
| `-guardian-allow value` | Additional text to help bash guardian identify allowed commands. May be used multiple times |
| `-toolhook value` | Add tool hook, a shell cmdline for after running tool by name. (Can be used multiple times) in format `toolname:commandline`. Use quotes. Example: `--toolhook "apply_patch_id:make lint"` or `--toolhook "all:make lint"` |
| `-tool-ephemeral` | int | Forget tool outputs after this many messages, `0` to disable |

---

## Logging & Debugging

| Flag | Type | Default | Description |
|------|------|---------|-------------|
| `-log-file` | string | `/tmp/orchard.json.log` | Path for writing JSON log file |
| `-log-level` | value | — | `debug`, `info`, `warn`, `error` |
| `-db` | string | — | Path to sqlite db file (optional, for persistence. In-memory usage: `"file::memory:?cache=shared"`) |

---

### Notes

- Flags marked **ONLY if no env var** should not be set if the corresponding environment variable is already present.
- Boolean-style flags (`-no-bash`, `-hide-think`, `-hide-usage`, `-now`, `-plain`, `-smoke`, `-version`) do not take a value.
- Repeatable flags (`-tool`, `-require-confirm`, `-guardian-allow`, `-toolhook`) can be specified multiple times.
- Default values shown are as listed in the source flag definitions; behavior may vary based on build configuration.