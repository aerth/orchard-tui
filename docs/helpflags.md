# Usage of `bin/orchard-tui`

Use the following flags to configure `orchard-tui` behavior.

### General Settings
| Flag | Description |
| :--- | :--- |
| `-C <value>` | Switch directory first. |
| `-db <string>` | Path to sqlite db file (optional, for persistence. In-memory usage: `file::memory:?cache=shared`). |
| `-e <string>` | Use a different env file (or `none`) instead of `~/.config/orchard/env`. |
| `-now` | Do not perform startup check. |
| `-host <string>` | Host URL (ONLY if no env var). |
| `-model <string>` | Model (ONLY if no env var). |
| `-bot-name <string>` | Bot name used in some places (default: `"Orchard"`). |
| `-user-name <string>` | User name used in some places. |
| `-version` | Show version info. |
| `-mode <int>` | Start mode (0, 1). |

### Interaction & Behavior
| Flag | Description |
| :--- | :--- |
| `-thread <value>` | Conversation thread ID (if applicable). |
| `-rename-thread <value>` | Rename current auto-thread to new uuid/name. |
| `-delete-thread <value>` | Rename current auto-thread to new uuid/name. |
| `-limit-rounds <int>` | Limit rounds (turns) in the loop (-1 infinite) (default: `-1`). |
| `-limit-history <int>` | Limit history (convo) given to llm (default: `1000`). |
| `-llm-ctx <int>` | LLM `num_ctx` (0 does not send to api). |
| `-llm-seed <int>` | LLM seed if necessary (0 does not send to api. omitted or -1 is likely 'random') (default: `-1`). |
| `-temperature <float>` | Temperature, negative will use model default (default: `1`). |
| `-keep-alive <int>` | Keep-alive (default 0 does not send to api, use -1 for infinite) (default: `-1`). |
| `-slow <duration>` | Sleep between turns (default 0 disabled). |
| `-smoke` | Say hello, list tools available, and exit (no tool calling). |
| `-placeholder <string>` | Placeholder on new conversation. |
| `-plain` | Start with rendering off, making it easier to copy to clipboard (as if you pressed shift+tab). |

### Tool Configuration
| Flag | Description |
| :--- | :--- |
| `-tool <value>` | Add one or comma/space-separated list of tools to be allowed. May be used multiple times. |
| `-guardian-allow <value>` | Additional text to help bash guardian identify allowed commands, may be used multiple times. |
| `-require-confirm <value>` | Add one or comma/space-separated list of tools to be allowed but confirmation is needed. May be used multiple times. |
| `-no-bash` | Remove bash tool, only use toolboxes. |
| `-no-run` | Experimental: for external tool runner, use `--tool-fd`. |
| `-tool-ephemeral <int>` | Forget tool outputs after this many messages, 0 to disable (default: `20`). |
| `-tool-autocompress-tool <int>` | Compact all tool outputs that are larger than n characters (0 disable, see also `--tool-ephemeral`) (default: `1000`). |
| `-toolhook <value>` | Add tool hook, a shell cmdline for after running tool by name. (Can be used multiple times) in format `toolname:commandline`. Use quotes. Example: `--toolhook "apply_patch_id:make lint"` or `--toolhook "all:make lint"`. |

### Logging & Output
| Flag | Description |
| :--- | :--- |
| `-log-file <string>` | Path for writing JSON log file (default: `"/tmp/orchard.json.log"`). |
| `-log-level <value>` | `debug`, `info`, `warn`, `error`. |
| `-hide-think` | Hide thinking when thinking is enabled. |
| `-hide-usage` | Hide usage when usage is enabled. |
| `-hide-tools <int>` | For printing, truncate tool output to this many chars. Negative = infinite, zero = hidden (default: `-1`). |
| `-think <value>` | Think value, such as 'low' or 'none' or 'false', this is **not validated** before sending to llm. |

### Compression & Performance
| Flag | Description |
| :--- | :--- |
| `-autocompress <int>` | Compress conversation after it grows to n tokens (default 0 disable). |
| `-autocompress-n <int>` | Compress conversation after it grows to n messages (default 0 disable). |
| `-ui-fps <value>` | Max frames per second (UI) see also ui-stream (default: `30`). |
| `-ui-stream <value>` | Frames per second (STREAM). |

### Miscellaneous
| Flag | Description |
| :--- | :--- |
| `-add-system <value>` | Add a file to the sticky system prompt. |