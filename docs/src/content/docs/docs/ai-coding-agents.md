---
title: YAPP for AI coding agents
description: Set up developer toolchains for AI coding agents using YAPP's CLI, pinned releases, verified downloads, and shell environment.
---

YAPP gives AI coding agents with shell access a focused CLI for installing language runtimes, SDKs, and build tools on Linux and macOS.

It runs as a compiled Go binary. New shells load the generated environment file without launching YAPP. Verified release archives are extracted directly, and cached downloads are checked before reuse.

## Prepare the environment

[Install YAPP from source](/docs/getting-started/) and make its command available in the agent's shell:

```sh
. "$HOME/.yapp/yapp-env.sh"
yapp update
```

The source installer can ask for confirmation. Complete that setup before starting an unattended agent task.

## Inspect, install, and build

For example, an agent working on a Go project can run:

```sh
yapp info go
yapp install go
. "$HOME/.yapp/yapp-env.sh"
go version
go test ./...
```

Run the test command from the project's root. The environment file must be loaded in the shell that runs the build, especially when an agent starts separate shell sessions.

For other languages, inspect the corresponding catalog entry before installing. YAPP selects exact releases from its saved catalog. It does not select versions from a project's version file.

## Runtime requirements

YAPP reports missing or unverified runtime dependencies. Installing Maven, for example, does not automatically install Java. Review the suggested requirement and install a compatible JDK when needed.

## Refreshing tools

`yapp update` refreshes the catalog. It does not replace installed tools. Automatic upgrades are not implemented. See [Commands](/docs/commands/) for the uninstall and reinstall sequence.

## Documentation for agents

The site's [/llms.txt](/llms.txt) file links to concise documentation. Markdown copies of the guides are also available, including [this guide](/docs/ai-coding-agents.md).
