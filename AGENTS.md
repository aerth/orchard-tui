# Orchard TUI Repository

## Overview
You are working in the Orchard TUI repository. This repository is dedicated specifically to the TUI interface and the minimal hooks required to glue it together. The [Orchard library repo](https://github.com/aerth/orchard), and [Tool scripts](https://github.com/aerth/orchard-tools) repo, is elsewhere.
- [This current directory](https://github.com/aerth/orchard-tui) is related to the chat interface or other session-related features that would not make sense in the Orchard library repo.
If adding features, think first: is this the right repo?
This repo is *only* TUI-related and minimal hooks to glue it together.

## Navigating 

All rendering-markdown message-to-text related code is in ./pkg/tuilite and ./pkg/rendering/
There is not much, but all AI-agentic-tool related code is in ./main.go
All Streaming LLM-to-UI bridge glue is in ./pkg/uistream/uistream.go
Tool Confirmation, Whitelisting in ./prohibition.go
This is a chat interface. The user can use the commands in slashcommands.go

Usually in the development environment, ../orchard-ai is the aerth/orchard repo (ai/agentic), and ../otools is the aerth/orchard-tools repo for dynamic toolboxes.
In ./pkg/ is all feature-related packages for this repo, and the place to make new packages.

- The LLM client library is `mllm` (part of github.com/aerth/mostly) locally may be found in ../mostly/ directory
- The Agentic Loop, Tool Runner implementation, and other orchestration-related code locally may be found in ../orchard-ai/ directory.
- This is a basic TUI chat interface built with the latest [bubbletea](https://github.com/charmbracelet/bubbletea) library to interact with the Orchard AI agent.


---

## Development Guidelines

Building: use `make dev` only, for example `make build` or `make dev`, never `go build`.
leverage go 1.23+ features by utilizing the iter package for standard iterators and the enhanced slices and maps packages for optimized, high-performance collection manipulations. prioritize idiomatic, modern go practices that replace manual loops with these built-in utilities to ensure clean and efficient code.

never run `go build` directly; 
use `make dev` to build the project, and `make lintfix` to check+fix linting issues.

in documentation, types can be referenced by placing in brackets such as `[Foo.Bar]` `[foo.Foo.Bar]` so the user can easily jump around with `gd` in vim.

Use go doc to read documentation for the packages we use, for example:

```bash
# lookup a Type
go doc github.com/aerth/orchard Hooks
# browse a package
go doc charm.land/bubbles/v2/textarea
# show documentation for a symbol
go doc -all -ex charm.land/bubbles/v2/textarea Model
```

When editing files, use the edit tool, and use the smallest patches possible.
When finished editing, use `make dev` to rebuild.
