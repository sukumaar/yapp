---
title: Toolchains and catalog
description: Supported tools and how YAPP gets its catalog.
---

The [catalog repository](https://github.com/sukumaar/yapp-catalog) maintains tool versions, download URLs, and SHA-256 checksums.

| Tool | App ID | Selected commands |
| --- | --- | --- |
| Go | `go@1` or `go` | `go`, `gofmt` |
| Node.js | `node@24` | `node`, `npm`, `npx`, `corepack` |
| Python | `python-standalone@3` | `python3`, `pip3` |
| Eclipse Temurin JDK | `jdk@25` | `java`, `javac`, `jar` |
| Rust | `rust@1` or `rust` | `rustc`, `cargo` |
| Apache Maven | `maven@3` | `mvn` |
| sbt | `sbt@2` | `sbt` |
| Scala | `scala@3` | `scala`, `scalac`, `scaladoc` |

Run `yapp info <app>` to see the exact version and full command list in your local catalog.

## Two repositories

The [YAPP repository](https://github.com/sukumaar/yapp) owns the CLI, installation logic, validation, and this website. The catalog repository owns its root `catalog.yaml`.

Run `yapp update` to fetch the catalog's `main` branch over HTTPS. Published tool version and checksum changes can reach users independently of a CLI release.

## Downloads and dependencies

YAPP verifies archives against catalog checksums before extracting them. It keeps verified downloads in `~/.yapp/cache` for reuse.

Runtime dependencies are advice only. For example, installing Maven does not automatically install Java.

Catalog downloads trust HTTPS and the configured GitHub repository. Catalog signatures and rollback protection are not implemented.
