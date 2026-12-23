Here is the new version of `docs/helpflags.md`, built from `flags.txt` (adds the missing `-c` flag, fixes the `-tool-autocompress-tool` → `-autocompress-tool` name, corrects the `-tool-ephemeral` default to `10`, and flags the odd `-delete-thread` help text):

---

# Usage of `bin/orchard-tui`

Use the following flags to configure `orchard-tui` behavior.

> **Value types:** Flags shown as `<value>`, `<int>`, `<string>`, `<float>`, or `<duration>` take an argument; boolean flags (e.g. `-now`, `-plain`, `-smoke`) take no value. Defaults are noted where applicable.

### General Settings
| Flag | Description |
| :--- | :--- |
| `-C <value>` | Switch directory first. |
| `-c <value>` | Config file path (yaml). |
| `-db <string>` | Path to sqlite db file (optional, for persistence. In-memory usage: `file::memory:?cache=shared`). |
| `-e <string>` | Use a different env file (or `none`) instead of `~/.config/orchard/env`. |
| `-host <string>` | Host URL (ONLY if no env var). |
| `-model <string>` | Model (ONLY if no env var). |
| `-bot-name <string>` | Bot name used in some places (default: `"Orchard"`). |
| `-user-name <string>` | User name used in some places. |
| `-mode <int>` | Start mode (0, 1). |
| `-now` | Do not perform startup check. |
| `-version` | Show version info. |

### Conversation & Interaction
| Flag | Description |
| :--- | :--- |
| `-thread <value>` | Conversation thread ID (if applicable). |
| `-rename-thread <value>` | Rename current auto-thread to new uuid/name. |
| `-delete-thread <value>` | Delete current auto-thread (see note ¹). |
| `-placeholder <string>` | Placeholder on new conversation. |
| `-plain` | Start with rendering off, making it easier to copy to clipboard (as if you pressed shift+tab). |
| `-add-system <value>` | Add a file to the sticky system prompt. |
| `-limit-history <int>` | Limit history (convo) given to llm (default: `1000`). |
| `-limit-rounds <int>` | Limit rounds (turns) in the loop (-1 infinite) (default: `-1`). |
| `-slow <duration>` | Sleep between turns (default 0 disabled). |
| `-smoke` | Say hello, list tools available, and exit (no tool calling). |

### Model & Sampling
| Flag | Description |
| :--- | :--- |
| `-llm-ctx <int>` | LLM `num_ctx` (0 does not send to api). |
| `-llm-seed <int>` | LLM seed if necessary (0 does not send to api; omitted or -1 is likely 'random') (default: `-1`). |
| `-temperature <float>` | Temperature, negative will use model default (default: `1`). |
| `-keep-alive <int>` | Keep-alive (default 0 does not send to api; use -1 for infinite) (default: `-1`). |
| `-think <value>` | Think value, such as `low` or `none` or `false`; this is **not validated** before sending to llm. |

### Tool Configuration
| Flag | Description |
| :--- | :--- |
| `-tool <value>` | Add one or comma/space-separated list of tools to be allowed. May be used multiple times. |
| `-guardian-allow <value>` | Additional text to help bash guardian identify allowed commands; may be used multiple times. |
| `-require-confirm <value>` | Add one or comma/space-separated list of tools that are allowed but require confirmation. May be used multiple times. |
| `-no-bash` | Remove bash tool; only use toolboxes. |
| `-no-run` | Experimental: for external tool runner, use `--tool-fd`. |
| `-tool-ephemeral <int>` | Forget tool outputs after this many messages, 0 to disable (default: `10`). |
| `-toolhook <value>` | Add a tool hook — a shell cmdline to run after a named tool. Can be used multiple times, in format `toolname:commandline`. Use quotes. Example: `--toolhook "apply_patch_id:make lint"` or `--toolhook "all:make lint"`. |

### Compression & Performance
| Flag | Description |
| :--- | :--- |
| `-autocompress <int>` | Compress conversation after it grows to n tokens (default 0 disable). |
| `-autocompress-n <int>` | Compress conversation after it grows to n messages (default 0 disable). |
| `-autocompress-tool <int>` | Compact all tool outputs larger than n characters (0 disable; see also `-tool-ephemeral`) (default: `1000`). |
| `-ui-fps <value>` | Max frames per second (UI); see also `-ui-stream` (default: `30`). |
| `-ui-stream <value>` | Frames per second (stream). |

### Logging & Output
| Flag | Description |
| :--- | :--- |
| `-log-file <string>` | Path for writing JSON log file (default: `"/tmp/orchard.json.log"`). |
| `-log-level <value>` | One of `debug`, `info`, `warn`, `error`. |
| `-hide-think` | Hide thinking when thinking is enabled. |
| `-hide-usage` | Hide usage when usage is enabled. |
| `-hide-tools <int>` | For printing, truncate tool output to this many chars. Negative = infinite, zero = hidden (default: `-1`). |

---

¹ **Note:** The `flags.txt` help text for `-delete-thread` currently reads *"rename current auto-thread to new uuid/name"* — identical to `-rename-thread` (likely a copy-paste artifact in the flag help). It is understood to delete/recreate the current auto-thread under a new uuid/name.