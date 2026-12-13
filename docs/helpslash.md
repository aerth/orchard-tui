# Slash Commands

Use slash commands by prefixing your input with `/` (or `!` for shell/`: ` for VCMD).

## General Commands

| Command | Arguments | Description |
| :--- | :--- | :--- |
| `/help` | | Displays the full help menu. |
| `/version` | | Displays the current version and git commit. |
| `/buildinfo` | | Displays the build time. |
| `/clear` | | Clears the conversation history and resets local state. |
| `/update` | | Downloads and installs the latest version of Orchard TUI in the background. |
| `/tools` | `[update\|install]` | Displays available tools or attempts to update/install them. |
| `/debug` | | Cycles through debug levels (0, 1, 2). |
| `/load` | `[filename]` | Loads the content of a file into the prompt suffix. |
| `/skill` | `[name]` or `-[name]` | Adds or removes a skill. Use `-` to remove (e.g., `/skill -python`). |
| `/compress` | | Compresses the current conversation history. |
| `/hide` | `[think\|calls\|toolout\|usage]` | Toggles the visibility of: |
| | `- think` | Thought processes |
| | `- calls` | Tool calls |
| | `- toolout` | Tool output |
| | `- usage` | Usage statistics |

## Session & Environment

| Command | Arguments | Description |
| :--- | :--- | :--- |
| `/model` | `[model_id]` | Shows or changes the current model. |
| `/host` | `[url]` | Shows or changes the LLM host URL (resets headers). |
| `/role` | `[role_name]` | Shows or changes the current role. |
| `/think` | `[true\|false]` | Toggles the "think" mode. |
| `/cd` | `[path]` | Changes the current working directory. |

## Model & Job Listing

| Command | Arguments | Description |
| :--- | :--- | :--- |
| `/list` | `[models\|roles\|jobs]` | Lists available models, roles, or background jobs. |
| `/list_jobs` | | Lists current background jobs. |

## Media & Approvals

| Command | Arguments | Description |
| :--- | :--- | :--- |
| `/attach` | `[path]` | Attaches an image for the next message. |
| `/image` | `[path]` | Alias for `/attach`. |
| `/img` | `[path]` | Alias for `/attach`. |
| `/approve` | `[uuid]` | Approves a pending request for a specific UUID. |
| `/deny` | `[uuid]` | Denies a pending request for a specific UUID. |

## Shell & VCMD (Executables)

| Prefix | Usage | Description |
| :--- | :--- | :--- |
| `!` | `!ls -la` | Executes the command in **bash**. Output is shown in a code block. |
| `:` | `:q` | Executes a **VCMD**. Use `:q`, `:quit`, or `:x` to exit the TUI. |