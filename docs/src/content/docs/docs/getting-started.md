---
title: Getting started
description: Install YAPP and your first developer toolchain.
---

YAPP installs developer toolchains under `~/.yapp`. Setup supports Bash and Zsh on Linux and macOS. The current catalog provides Linux amd64, Linux arm64, and macOS arm64 archives.

## Install from source

Clone the CLI repository and run its source installer:

```sh
git clone https://github.com/sukumaar/yapp.git
cd yapp
bash scripts/install.sh
```

The installer uses a compatible Go compiler from PATH, or asks before downloading a verified temporary toolchain. It also asks before replacing an existing YAPP binary.

The installer adds YAPP's environment file to your shell startup file. Open a new terminal, or load it now:

```sh
. "$HOME/.yapp/yapp-env.sh"
```

## Install your first tool

Refresh the catalog before your first installation:

```sh
yapp update
yapp info go
yapp install go
go version
```

For tools that introduce environment variables, such as Java's `JAVA_HOME`, reload the environment after installation:

```sh
yapp install jdk@25
. "$HOME/.yapp/yapp-env.sh"
java -version
```

YAPP reports missing runtime dependencies. Install those separately if you need them.
