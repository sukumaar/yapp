# YAPP: a focused developer toolchain manager

YAPP installs the language runtimes, SDKs, and build tools developers use to build software. Its curated catalog focuses on development toolchains instead of trying to cover every command-line utility. YAPP installs pinned releases under `~/.yapp`, verifies downloads, and makes selected commands available in your shell.

The project is in early development.

Setup supports Bash and Zsh in macOS and Linux.

## Give your AI coding agent the tools to build

Keep your development setup small and explicit. YAPP gives developers, automation scripts, and AI coding agents a single CLI for installing supported runtimes, SDKs, and build tools.

- **Compiled Go CLI.** YAPP runs as a single binary. New shells source the generated environment file without launching YAPP.
- **Quick tool setup for agents.** A coding agent can install a supported tool with one command, without waiting through a long package-manager dependency setup. The JDK benchmark below measured a 4.20-second cold install on this machine. YAPP's lightweight installer may also help keep setup overhead low, though this benchmark measured install time, not memory use.
- **Your toolchain, in your home.** Tools and cached downloads live under `~/.yapp`, with no sudo required for installation.
- **Versions fixed by the catalog.** The separate catalog pins exact releases and SHA-256 checksums. Run `yapp update` to refresh your local copy.
- **Prebuilt tools and reusable downloads.** YAPP extracts verified release archives without compiling the tools or running package installation hooks. Cached archives are verified and reused on later installs.
- **You choose the dependencies.** YAPP reports runtime requirements and leaves additional installations to you or your agent.

### JDK 25 cold-install benchmark

On this Linux x86_64 machine, a cold install took **4.20 seconds with YAPP versus 59.04 seconds with Homebrew**, about **14× faster** for YAPP.[^benchmark]

```text
YAPP      ███                                        4.20s
Homebrew  ██████████████████████████████████████████ 59.04s
```

[^benchmark]: One successful cold-cache run. Homebrew installed 32 dependencies, included in its time; both cold-cache runs installed the same dependencies. An earlier attempt upgraded seven packages and then exited on a Python link conflict after installing the JDK, so it is not shown in the graph. This compares complete installs of different JDK distributions and does not isolate Go's contribution. [Earlier attempt and logs](benchmark/earlier-attempt.json).

See the [results](benchmark/results.md), [runner](benchmark/run_benchmark.py), [YAPP log](benchmark/yapp.log), [Homebrew log](benchmark/brew.log), and [cleanup log](benchmark/cleanup.log).

With YAPP installed and on PATH, an agent with shell access can inspect and install a tool:

```sh
yapp update
yapp info go
yapp install go
. "$HOME/.yapp/yapp-env.sh"
go version
```

Load the generated environment in the shell that runs your build. Available tools and versions are limited to YAPP's local catalog.

## CLI and catalog repositories

[YAPP](https://github.com/sukumaar/yapp) contains the CLI, installer, catalog parser, and tests. [yapp-catalog](https://github.com/sukumaar/yapp-catalog) owns the tool definitions in its root `catalog.yaml`. Publish tool versions, archive URLs, and checksums there, then refresh an installed CLI with:

```sh
yapp update
yapp info go
yapp install go
```

Run `yapp update` before the first install or info command. It downloads `catalog.yaml` from the catalog repository's `main` branch over HTTPS, validates it, and atomically saves it as `~/.yapp/catalog.yaml`. Failed downloads and invalid catalogs preserve the previous copy. Subsequent commands read this local file. Refreshing it does not upgrade installed tools.

Catalog-only changes take effect after they are committed and pushed to the catalog repo's `main` branch and users run `yapp update`. Changes to the parser or supported installation behavior require a CLI release. The CLI's test fixture in `internal/catalog/testdata/catalog.yaml` supports offline tests and is maintained separately from the published catalog.

For local development, keep both repositories alongside each other. To try an unpublished catalog, copy it into a disposable user's `~/.yapp/catalog.yaml` and run the built CLI with that user home. Fork maintainers should change `SourceURL` in `internal/catalog/store.go` to their own catalog endpoint.

Catalog downloads currently trust HTTPS and the configured GitHub repository. Catalog signatures and rollback protection are not implemented.

## A focused toolchain catalog

YAPP is for the tools you use to write, run, compile, test, and package software: language runtimes, SDKs, and build tools. The catalog stays focused on that job. Each entry pins a release and records its upstream archive, checksum, install location, commands, and runtime requirements.

| App ID | Software | Version | Commands |
| --- | --- | --- | --- |
| `jdk@25` | Eclipse Temurin JDK | 25.0.5.1+2 | `java`, `javac`, `javap`, `jar`, `jshell` |
| `maven@3` | Apache Maven | 3.9.16 | `mvn` |
| `node@24` | Node.js | 24.23.0 (includes npm 11.21.3) | `node`, `npm`, `npx`, `corepack`, `npm-cli`, `npx-cli`, `pnpm`, `pnpx`, `yarn`, `yarnpkg` |
| `python-standalone@3` | Python (Astral standalone) | 3.15.2 | `python3`, `python3.15`, `pip3` |
| `sbt@2` | sbt | 2.0.12 | `sbt` |
| `go@1` | Go | 1.27.5 | `go`, `gofmt` |
| `rust@1` | Rust | 1.100.1 | `rustc`, `cargo` |
| `scala@3` | Scala | 3.9.0 LTS | `scala`, `scalac`, `scaladoc` |

Installations live under `~/.yapp`, and selected commands are linked into `~/.yapp/bin`. Installing Maven, for example, does not silently install Java; if no compatible JDK is available, YAPP suggests `yapp install jdk@25` and leaves the choice to you.

Catalog entries use final stable releases only; YAPP does not pin alpha, beta, or release-candidate versions. Scala 3.9.0 is the current Scala LTS. Python, sbt, Go, and Rust do not use an upstream LTS designation; YAPP pins selected stable releases. The Python catalog contains only the newest version available from Astral standalone builds: if the choices are 3.13.3, 3.12.10, and 3.14.8, it includes only 3.14.8. Python is provided by Astral's standalone CPython builds.

### Security review: December 8, 2026

The catalog was checked against upstream release metadata and published advisories. Updated archive hashes come from upstream release checksums or GitHub asset digests.

| Tool | Reviewed pin | Result |
| --- | --- | --- |
| Temurin JDK | 25.0.5.1+2 | Updated for [CVE-2026-114938 and distrusted CA roots](https://adoptium.net/news/2026/11/eclipse-temurin-8u514-110331-170211-210131-25051-27011-available). |
| Node.js | 24.23.0 | Updated past the [October certificate-validation and RCE fixes](https://nodejs.org/en/blog/vulnerability/october-2026-security-releases) and [November security fixes](https://nodejs.org/en/blog/vulnerability/november-2026-security-releases); bundles npm 11.21.3 and Corepack 0.36.0. |
| Python | 3.15.2, Astral build 20261201 | Updated for [CVE-2026-115557 CA distrust and CVE-2026-114583 archive filtering](https://www.python.org/downloads/release/python-3152/); the [Astral build](https://github.com/astral-sh/python-build-standalone/releases/tag/20261201) also updates OpenSSL to 3.5.10. |
| sbt | 2.0.12 | Updated for [GHSA-p8jf-532w-4p65 archive traversal](https://github.com/sbt/sbt/security/advisories/GHSA-p8jf-532w-4p65); also includes the earlier [TCP/BSP RCE fix](https://github.com/sbt/sbt/security/advisories/GHSA-943m-f264-54p4). |
| Go | 1.27.5 | Updated build minimum, bootstrap and catalog; includes the [certificate and toolchain security fixes](https://go.dev/doc/devel/release). |
| Rust | 1.100.1 | Refreshed to the [supported stable release](https://doc.rust-lang.org/releases.html); no additional applicable CA/RCE advisory identified in this review. |
| Maven | 3.9.16 | Retained the [supported 3.9 release](https://maven.apache.org/docs/history.html); no new applicable issue identified in [Maven's security reports](https://maven.apache.org/security.html). Use the patched JDK. |
| Scala | 3.9.0 LTS | Retained the [current LTS](https://www.scala-lang.org/download/); no published [Scala 3 advisories](https://github.com/scala/scala3/security/advisories). Use the patched JDK. |

Node's next [security release is announced for December 9](https://nodejs.org/en/blog/vulnerability/december-2026-security-releases) and needs a follow-up once published. CPython 3.15.3 is released, but the latest published Astral standalone build at review time contains 3.15.2; the catalog uses that available patched build. Moving from Python 3.14 to 3.15 changes the versioned command to `python3.15` and may require rebuilding project virtual environments.

Run `yapp update`, then uninstall and reinstall each affected tool to replace existing installations; catalog changes alone do not upgrade them. Restart processes using old runtimes. For sbt, also update each project's `project/build.properties`: a newer launcher does not override its pinned sbt version. Maven plugins, project dependencies, custom truststores, and OS CA stores are outside this catalog review; this is not a complete audit of every bundled dependency.

## Install YAPP from source

From the repository root, run:

```sh
bash scripts/install.sh
# or show installer options and requirements
bash scripts/install.sh --help
```

The installer:

- Builds YAPP at `~/.yapp/lib/yapp` and links the command from `~/.yapp/bin/yapp`.
- Uses a compatible Go compiler from `PATH`, or asks before downloading the checksum-verified Go 1.27.5 toolchain from the [official Go downloads](https://go.dev/dl/).
- Asks before replacing an existing YAPP binary or command link and leaves other files in `~/.yapp` untouched.
- Creates `~/.yapp/yapp-env.sh` and adds one source line to the shell startup file: `.bashrc` on Linux or `.bash_profile` on macOS for Bash; `.zshrc` on Linux or `.zprofile` on macOS for Zsh.
- Shows colored build stages, Go build output, and curl's download progress.

The temporary Go download supports Linux and macOS on amd64 and arm64. The installer requires `bash`, `curl`, `tar`, and `sha256sum` or `shasum`.

YAPP requires Go 1.27.5 or newer to build with the certificate validation and build-time code execution security fixes. Rebuild and reinstall YAPP with `bash scripts/install.sh` to update an existing binary. If YAPP already manages an older Go release, run `yapp uninstall go` followed by `yapp install go` after rebuilding; automatic upgrades are not implemented.

## Using YAPP

Use these commands:

```sh
yapp install jdk@25
yapp install maven@3
yapp install node@24
yapp install python-standalone@3
yapp install sbt@2
yapp install go@1
yapp install rust@1
yapp install scala@3
yapp info node@24
yapp version
yapp help
```

YAPP checks each download's checksum. The JDK provides `java`, `javac`, `javap`, `jar`, and `jshell` in `~/.yapp/bin`; Maven provides `mvn`; Node.js provides `node`, `npm`, `npx`, `corepack`, `npm-cli`, `npx-cli`, `pnpm`, `pnpx`, `yarn`, and `yarnpkg`; Python provides `python3`, `python3.15`, and `pip3`; Go provides `go` and `gofmt`; Rust provides `rustc` and `cargo`; Scala provides `scala`, `scalac`, and `scaladoc`.

The catalog also defines the short aliases `go` → `go@1` and `rust` → `rust@1`. You can install those tools with `yapp install go` or `yapp install rust`; YAPP records each installation under its versioned catalog ID.

Verified download archives stay in `~/.yapp/cache` as `<sha256>--<app-id>--<version>.<arch>_<os>.<format>`, for example `<sha256>--jdk@25--25.0.5.1+2.x86_64_linux.tar.gz`. Values come from the catalog, with `amd64` written as `x86_64`. Archives are reused on later installs. Before reuse, YAPP hashes the archive contents and compares the result with the catalog SHA-256. If it differs, YAPP deletes the bad archive and downloads it again. After each successful install, YAPP removes cached archives older than 30 days. It skips an archive that an active install is using.

After installing, open a new terminal or load YAPP's environment into the current shell:

```sh
. "${HOME}/.yapp/yapp-env.sh"
yapp
```

Once `~/.yapp/bin` is on your PATH, new commands are available right away. Reload your shell after environment changes such as `JAVA_HOME`.

For installations from an earlier YAPP build, rerun the install commands to add command links without downloading the tools again. Open a new terminal to load the updated PATH.

To remove a tool:

```sh
yapp uninstall maven@3
```

This removes Maven and its command links, then updates the shell setup. Other tools remain installed.

To remove YAPP itself, manual removal is preferred: remove the YAPP source line (`. "${HOME}/.yapp/yapp-env.sh"`) from your Bash or Zsh startup file, then delete YAPP's directory:

```sh
rm -rf "$HOME/.yapp"
```

This deletes YAPP, installed tools, and cached archives. The separate `scripts/uninstall.sh` is available if you prefer an interactive option: it asks before deleting `~/.yapp` and everything inside it, then separately asks whether to remove the source line from Bash or Zsh startup files. A declined prompt cancels the uninstall.

```sh
bash scripts/uninstall.sh
```

If a command name is already taken in `~/.yapp/bin`, YAPP reports the conflict and preserves the existing file or link. The app remains installed. Resolve the conflict, then rerun its install command to create the links.

## Planned commands

| Command | What it does |
| --- | --- |
| `yapp list` | See the tools you have installed. |
| `yapp search <term>` | Find a tool in the catalog. |
| `yapp outdated` | Check which installed tools have updates. |
| `yapp upgrade [app]` | Upgrade one tool or all installed tools. |
| `yapp doctor` | Check for common setup problems. |
| `yapp cleanup` | Remove cached downloads that are no longer needed. |

Commands and behavior may change during development.

## License

YAPP is licensed under the Apache License, Version 2.0. See [LICENSE](LICENSE).

## Documentation website

The landing page and documentation live in [docs/](docs/README.md). To edit or preview them, run `npm ci` and `npm run dev` from that directory. Run `npm run build` to generate the static site.
