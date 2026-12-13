# Usage

This program (orchard-tui) shared many command-line flags with the `orchard` library, and the `mllm` library. Since those flags may change, they are not documented here. [Generated help](./) is available, but the latest flags are always available in the `--help` output.

When first opened, we do a startup test to make sure we can generate a short greeting (skip with `--now` flag). Press ENTER to begin the chat interface, where you can type your demands into the text area.

From the chat you can use `/help` to show useful slash commands and key bindings.

Attach images to the conversation with `[./path/to/image.png]` with path in brackets, or simply paste the image into the chat.
After pasting an image, (or using `/image [path]`), the image is 'pending' and will be sent with the next message. To remove pending image, press ESC key.

## Configuration

Minimally, `LLM_MODEL` and `LLM_HOST` is required. If `LLM_API_KEY` is present, it is added to Authentication header for each llm request.

Without `ORCHARD_TOOLS`, only a basic `run_bash` tool is available to the model.

Without `ORCHARD_DB` (path to sqlite db), there is no persistent storage, and the chat will be lost when the program exits.

Consider creating a `~/.config/orchard/env` file, which is loaded if it exists (unless `-e none` command line).

Currently, the host and model are not easily changed at runtime. In the future, we can consider secret storage for API keys and a list of provider/model combos to easily switch between messages. Until then, with sqlite database, restarting the program resumes the conversation fully.

The orchard env file does not override variables that are already set..

Can use `-e none` or `-e /path/to/other/env-file` to **not** use the default location.

```bash
# env config for orchard (https://github.com/aerth/orchard)
LLM_HOST='https://ollama.home.arpa'
LLM_MODEL=gemma4:12b
LLM_API_KEY=abcdef123456
LLM_THINK=low
# if ORCHARD_TOOLS is used and this directory does not exist, the program will not start.
#ORCHARD_TOOLS=~/src/otools
# if ORCHARD_DB is used, persistence is activated.
#ORCHARD_DB=~/.local/state/orchard/orchard.db
```

You can drop this snippet into ~/.config/orchard/env for reference, useful for hopping between models/providers:

```bash
## orchard paths (disabled if omitted)
#ORCHARD_DB=~/.local/state/orchard/orchard.db
#ORCHARD_TOOLS=~/src/otools
## llama.cpp
#LLM_HOST=http://127.0.0.1:9931
#LLM_API_KEY=foo
## ollama
#LLM_HOST=http://127.0.0.1:11434
## nvidia example
#LLM_HOST=https://integrate.api.nvidia.com
#LLM_API_KEY=foo
#LLM_MODEL=nvidia/nemotron-3.5-lightning-30b-a3b
#LLM_MODEL=nvidia/nemotron-3.5-super-vl-120b-a12b
#LLM_MODEL=nvidia/nemotron-3.5-bolt-e4b
## openai example
#LLM_HOST=https://api.openai.com/v1/chat/completions
#LLM_API_KEY=foo
#LLM_MODEL=gpt-6-luna
#LLM_MODEL=gpt-6-sol
```

### llama.cpp example

```bash
export LLM_MODEL=gemma-4-E2B-it-Q4_K_M LLM_HOST=http://127.0.0.1:9931/v1/chat/completions LLM_API_KEY=keyhere
export ORCHARD_DB=/tmp/orchard.sqlite
cd path/to/some/project
orchard-tui
```

### ollama example

```bash
export LLM_MODEL=gemma4:12b LLM_HOST=http://127.0.0.1:11434/v1/chat/completions
export ORCHARD_DB=/tmp/orchard.sqlite
cd path/to/some/project
# specifying thread allows grouping multi-directory conversations in one thread.
orchard-tui
```

## Persistence (conversation history)

This program reads `$ORCHARD_DB` env to determine whether to use a database (sqlite db file) for persistent conversations.

In the chat, you can `/clear` to clear the conversation history.
From the command-line you can `--delete-thread confirm` to delete the thread from the database, or `--rename-thread [newThreadID]` to move the thread.

Images are not persisted to database.

### thread ID

When using a database for persistent conversations, we use `$PWD` as thread ID (as if thread flag was used, `orchard-tui -thread $PWD`) to automatically create a "thread ID" for each project directory. To specify the conversation thread ID, use the `-thread` flag. If thread argument is not a UUID, then it is hashed. This allows for words such as `-thread foo` to make it easy to generate new deterministic thread ID, shared between multiple project directories.

```bash
cd ./path/to/project
orchard-tui -thread "$PWD" # default
orchard-tui -thread foo
orchard-tui -thread bar
```

## Logs

See `/tmp/orchard.json.log` and run with `--log-level debug` for more logs. The `--log-file` flag can be used to change the log file location (for example, to /dev/null).

## Dynamic Tools

This program reads `$ORCHARD_TOOLS` env to create a dynamic toolbox. There is no default. The env var may be multiple directories separated by `:` (similar to `$PATH`).

When used, this _adds_ to the default tools (`run_bash`). To use **only** the toolboxes _without_ the builtin bash tool, add `--no-bash` flag when opening orchard-tui, or whitelist tools using `-tool` flag.

For a nice starter pack of tools to use, and more information about orchard tools, try [orchard-tools](https://github.com/aerth/orchard-tools) toolbox (master branch).

Refer to the [orchard](https://github.com/aerth/orchard) and [orchard-tools](https://github.com/aerth/orchard-tools) documentation for more information on dynamic tools, including how to easily create your own.

To limit the tools available easily, run with `-tool [name]` flag.
To require confirmation on a certain tool, run with `--require-confirm [name]`. Both of these flags can be repeated or given a comma-separated-list of tool names.
