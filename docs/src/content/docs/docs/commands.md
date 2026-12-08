---
title: Commands
description: The commands currently supported by YAPP.
---

| Command | Purpose |
| --- | --- |
| `yapp update` | Download and validate the latest catalog. |
| `yapp info <app>` | Show the catalog entry, downloads, commands, and installation state. |
| `yapp install <app>` | Download, verify, and install a catalog tool. |
| `yapp uninstall <app>` | Remove an installed tool and its owned command links. |
| `yapp version` | Show CLI version information. |
| `yapp help` | Show command help. |

## Refresh the catalog

```sh
yapp update
```

Updates are saved to `~/.yapp/catalog.yaml`. Failed downloads or invalid catalogs preserve the saved copy. Updating the catalog does not upgrade installed tools.

## Install or remove a tool

```sh
yapp install maven@3
yapp info maven@3
yapp uninstall maven@3
```

The aliases `go` and `rust` resolve to `go@1` and `rust@1`.

## Replace an older release

Automatic upgrades are not implemented. To replace a release, refresh the catalog, uninstall the tool, and install it again:

```sh
yapp update
yapp uninstall go
yapp install go
```

The commands `list`, `search`, `outdated`, `upgrade`, `doctor`, and `cleanup` are planned.
