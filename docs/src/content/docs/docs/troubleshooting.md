---
title: Troubleshooting
description: Resolve common setup and installation issues.
---

## The catalog is missing

Run `yapp update` before using install or info. This requires access to the catalog repository on GitHub.

If an update fails, check your network connection and try again. An existing saved catalog is preserved when a download or validation fails.

## The shell cannot find a command

Open a new terminal or load YAPP's environment:

```sh
. "$HOME/.yapp/yapp-env.sh"
```

Commands are linked under `~/.yapp/bin`. Environment-variable changes such as `JAVA_HOME` also require a shell reload.

## A command link already exists

YAPP preserves existing files and links owned by another tool. Inspect the reported path and resolve the conflict, then rerun the install command to repair YAPP's links.

## A different version is already installed

Automatic upgrades are not implemented. Uninstall the tool and install it again using the refreshed catalog. See [Commands](/docs/commands/) for the sequence.

## A project still uses an older sbt

Check `project/build.properties` in that project. Its `sbt.version` setting chooses the build's sbt version independently of the installed launcher.
