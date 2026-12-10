# Orchard TUI Flags

Use the following flags when running `bin/orchard-tui` to configure the behavior of the application.

| Flag | Description |
| :--- | :--- |
| `-C <value>` | Switch directory first |
| `-add-system <value>` | Add a file to the sticky system prompt |
| `-bot-name <string>` | Bot name used in some places (default "Orchard") |
| `-compact-at-length <int>` | Compress conversation after it grows to $n$ messages (0 disable) |
| `-compact-toolout-size <int>` | Compact all tool outputs that are larger than $n$ characters (0 disable) (default 1000) |
| `-db <string>` | Path to sqlite db file (optional, for persistence. in-memory usage: `file::memory:?cache=shared`) |
| `-delete-thread <value>` | Rename current auto-thread to new uuid/name |
| `-e <string>` | Use a different env file (or 'none') instead of `~/.config/orchard/env` |
| `-guardian-allow <value>` | Additional text to help bash guardian identify allowed commands, may be used multiple times |
| `-hide-think` | Hide thinking when thinking is enabled |
| `-hide-tools <int>` | For printing, truncate tool output to this many chars. negative = infinite, zero = hidden (default -1) |
| `-hide-usage` | Hide usage when usage is enabled |
| `-host <string>` | Host URL (ONLY if no env var) |
| `-keep-alive <int>` | Keep-alive (default 0 does not send to api, use -1 for infinite) (default -1) |
| `-limit-history <int>` | Limit history (convo) given to llm (default 1000) |
| `-limit-rounds <int>` | Limit rounds (turns) in the loop (-1 infinite) (default -1) |
| `-llm-ctx <int>` | llm num_ctx (0 does not send to api) |
| `-llm-seed <int>` | llm seed if necessary (0 does not send to api. omitted or -1 is likely 'random') (default -1) |
| `-log-level <value>` | debug, info, warn, error |
| `-mode <int>` | Start mode (0, 1) |
| `-model <string>` | Model (ONLY if no env var) |
| `-no-bash` | Remove bash tool, only use toolboxes |
| `-no-run` | Experimental: for external tool runner, use `--tool-fd` |
| `-now` | Don't perform startup check |
| `-placeholder <string>` | Placeholder on new conversation |
| `-plain` | Start with rendering off, making it easier to copy to clipboard (as if you pressed shift+tab) |
| `-rename-thread <value>` | Rename current auto-thread to new uuid/name |
| `-require-confirm <value>` | Add one or comma/space-separated list of tools to be allowed but confirmation is needed. May be used multiple times. |
| `-slow <duration>` | Sleep between turns (default 0 disabled) |
| `-smoke` | Say hello, list tools available, and exit (no tool calling) |
| `-temperature <float>` | Temperature, negative will use model default (default 1) |
| `-think <value>` | Think value, such as 'low' or 'none' or 'false', this is **not validated** before sending to llm |
| `-thread <value>` | Conversation thread ID (if applicable) |
| `-tool <value>` | Add one or comma/space-separated list of tools to be allowed. May be used multiple times. |
| `-toolhook <value>` | Add tool hook, a shell cmdline for after running tool by name. (Can be used multiple times) in format `toolname:commandline`. Use quotes. For example: `--toolhook "apply_patch_id:make lint"` or `--toolhook "all:make lint"` |
| `-ui-fps <value>` | Max frames per second (UI) see also ui-stream (default 30) |
| `-ui-stream <value>` | Frames per second (STREAM) |
| `-user-name <string>` | User name used in some places |
| `-version` | Show version info |
