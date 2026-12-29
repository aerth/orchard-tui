# Orchard-TUI (BETA)

This is the official terminal interface for [Orchard AI Agent](https://github.com/aerth/orchard), complete with dynamic tools and persistence.

Markdown is nicely "rendered" to the terminal window, this can be toggled (for copying to clipboard) with "shift+tab".

From the chat, you can use `/help` to see the latest manual pages.

Before running, `LLM_HOST`, `LLM_MODEL` environment variables are required, and you likely need `LLM_API_KEY`. Use `~/.config/orchard/env` file to set these variables.

>[!NOTE]
>_**DO NOT FORGET** to clone [orchard-tools](https://github.com/aerth/orchard-tools) so you have some basic tools to get started. The orchard-tools repository contains tools for basic agentic use: reading and editing files, using sub-agents, searching the web, and more._

Has built-in bash tool by default, use `--no-bash` (or `-perm read`) to disable it.

Making new tools (and new toolboxes) is extremely easy, see [orchard-tools](https://github.com/aerth/orchard-tools) for examples. The toolbox you provide has a large influence on how the agent behaves. For example, a toolbox containing only Media/DJ related tools (`play_song`, `search_songs`), will act as a DJ. A toolbox that contains only smart home tools (`turn_on_lights`, `turn_off_lights`, `set_light_color`, etc) will act as a smart home assistant.

>[!WARNING]
> **⚠️ Supervision Required**
>
> This agent acts on your behalf and may take irreversible actions.
>
> Do not leave running without active oversight.
>
> You are responsible for all actions it takes.

> Press **Ctrl+C** to halt the run.

## Links

[![GitHub Release](<https://img.shields.io/github/v/release/aerth/orchard-tui?include_prereleases&display_name=release&color=rgba(1%2C1%2C1%2C0.5)>)](https://github.com/aerth/orchard-tui/releases/latest)
[![Tests Status](<https://img.shields.io/github/actions/workflow/status/aerth/orchard-tui/test.yml?label=Tests&color=rgba(1%2C1%2C1%2C0.5)>)](https://github.com/aerth/orchard-tui/actions)
[![Build Status](<https://img.shields.io/github/actions/workflow/status/aerth/orchard-tui/build.yml?label=Build&color=rgba(1%2C1%2C1%2C0.5)>)](https://github.com/aerth/orchard-tui/actions)
[![IRC](https://img.shields.io/badge/IRC-%23orchard-4D9F0C)](https://web.libera.chat/#orchard)

## Installation

### Install from Github Releases

[Releases](https://github.com/aerth/orchard-tui/releases)

After installing the package, see the Post-install instructions below.

### Compile from Source

Get the tools, compile the TUI:

```bash
# install tools
git clone https://github.com/aerth/orchard-tools ~/src/otools
# install tui
git clone https://github.com/aerth/orchard-tui ~/src/orchard-tui
# install to ~/bin/
make -C ~/src/orchard-tui build install
```

### Post-install Configuration

Create a `~/.config/orchard/env` file, loaded by orchard-tui at startup.

```bash
# config
mkdir -p ~/.config/orchard
echo 'ORCHARD_TOOLS=~/src/otools' | tee -a ~/.config/orchard/env
echo 'ORCHARD_DB=~/.local/state/orchard/orchard.db' | tee -a ~/.config/orchard/env
#### you also need LLM_HOST,LLM_MODEL, and possibly LLM_API_KEY
```

See [./docs/USAGE.md](./docs/USAGE.md) for an example env file.

Multiple environment files can be created, use `-e` flag to select a specific one.
(`-e foo` => `~/.config/orchard/env.foo`)

### Go Install

You can use go directly:

```bash
GOBIN=~/bin go install -v github.com/aerth/orchard-tui@latest
~/bin/orchard-tui
```

### Docker

Now available in container form, built by robots (CI).

Image: `ghcr.io/aerth/orchard-tui:latest`

Latest tools are **included** in the docker image (`ORCHARD_TOOLS=/home/username/src/otools`)

To get self-signed LAN LLM to work properly, you may need some volume mounts. Set up an env-file with LLM_HOST, LLM_MODEL, and give it a try in a container to get familiar before installing everywhere!

```bash
docker run -it -v /etc/ssl/certs:/etc/ssl/certs:ro -v /etc/ca-certificates:/etc/ca-certificates:ro --network host --rm --env-file ~/.config/orchard/env ghcr.io/aerth/orchard-tui:latest
```

Example dockerized wrapper script might include `-v ./:/src` volume mount to make the current (host) directory as writable in the container. The `WORKDIR` is `/src`.

## Usage

See [./docs/USAGE.md](./docs/USAGE.md)

## Copyright

Copyright (c) 2026 aerth

See [LICENSE](./LICENSE) file.
