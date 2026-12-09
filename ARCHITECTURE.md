# YAPP Architecture

This document is for contributors and maintainers. It records the current design and implementation status; proposed behavior is identified as such.

## Go project structure

YAPP is implemented in Go as a single CLI binary. The repository uses a small `cmd/` and `internal/` layout:

```text
cmd/yapp/                 # Executable entry point and process lifecycle
internal/cli/             # Command parsing and user-facing CLI behavior
internal/buildinfo/       # Version metadata embedded at build time
internal/catalog/         # Validated local YAML app catalog
internal/installer/       # HTTPS download, checksum verification, safe extraction
internal/commandlinks/    # Shared-bin links, collision checks, ownership cleanup
internal/state/           # Local installation registry
internal/shellenv/        # Bash/Zsh PATH integration
Makefile                  # Local build with linker-injected version metadata
```

Keep application packages under `internal/` until there is a concrete, stable API that other Go modules need to import. Add focused packages as real responsibilities are implemented; avoid placeholder packages and unnecessary abstraction layers. The module path is `github.com/sukumaar/yapp`.

The module requires Go 1.27.5 or newer, including the certificate validation and build-time code execution security fixes. Release builds should embed version, commit, and build-time metadata using linker flags. The CLI implements help, version, install, uninstall, and info for the Linux amd64, Linux arm64, and Darwin arm64 catalog artifacts. Other package-management commands and platforms remain unimplemented.

## Goals

- Install and manage developer tools, initially including Java, Scala, and Maven.
- Keep YAPP-managed files and metadata under `~/.yapp`.
- Use a community-maintained GitHub catalog to describe available apps and their downloadable artifacts.
- Track local installations and artifact hashes so YAPP can report and verify managed tools.
- Install apps independently without resolving, installing, or requiring their runtime dependencies.
- Make installed app commands available through `PATH`.
- Provide a familiar CLI, with command names influenced by Homebrew.

## High-level model

YAPP has two sources of configuration:

1. The **app catalog** is shared and version controlled in GitHub. It describes app versions and the platform-specific artifacts needed to install them.
2. The **local state** is generated and maintained on the user's machine. It records YAPP-managed installations and the hash of each installed artifact.

The CLI reads the catalog to select an app version and matching artifact, downloads and verifies it, installs it under the YAPP home directory, exposes its commands through `PATH`, and records the result in local state. It does not resolve or install runtime dependencies for that app.

```text
yapp-catalog repository/
└── catalog.yaml          # Published catalog source

~/.yapp/
├── catalog.yaml          # Validated catalog downloaded by yapp update
├── .yapp_config           # Local install state (JSON)
├── yapp-env.sh            # Generated environment variables and PATH
├── apps/                  # YAPP-managed installations
└── cache/                 # Verified downloads named by checksum, app ID, version, and platform
```

The catalog is published separately in [yapp-catalog](https://github.com/sukumaar/yapp-catalog). `yapp update` downloads its main-branch YAML over HTTPS, validates it, and atomically replaces `~/.yapp/catalog.yaml`. Commands read that local copy and report a missing catalog with instructions to run update. Updates have a 30-second timeout and a 4 MiB size limit. Failed downloads and invalid data preserve the saved catalog. Current entries support Linux amd64, Linux arm64, and Darwin arm64. Node.js 24.23.0 bundles npm 11.21.3, so both tools install together. Scala 3.9.0 is the current Scala LTS; Python, sbt, Go, and Rust do not designate an LTS release line.

For Python, catalog exactly one release: the newest available version overall, across all minor lines. If Python 3.14.6, 3.14.7, and 3.14.8 are available, catalog only 3.14.8. If the choices are 3.13.3, 3.12.10, and 3.14.8, catalog only 3.14.8. Do not add older releases as parallel catalog entries.

Catalog final stable releases only. Never select alpha, beta, or release-candidate (RC) builds.

## Shared app catalog

The catalog lives in the root `catalog.yaml` of the separate yapp-catalog repository. Contributors publish tool definitions there. The parser and an offline test fixture live in this CLI repository. YAML is used because catalog entries are reviewed and edited by people; the schema is strict and unknown fields are rejected.

Aliases are declared in the root `aliases` map, separately from `apps`. Each alias points directly to a catalog ID and is accepted by install, info, and uninstall. For example:

```yaml
aliases:
  go: go@1
  rust: rust@1
```

### Configuration must remain declarative

All YAPP configuration, including the shared catalog and local state, must contain data only. Configuration must never define shell commands, scripts, executable expressions, command arguments for execution, or install/uninstall hooks. Do not add command-based version probes, build steps, or pre/post-install actions to the schema. Configuration values must never be passed to a shell, evaluated, or executed as code.

Entries such as `executables: [bin/java]` and `install_mode.binaries` identify relative file paths to validate or expose through links; they are not instructions to run those files. Dependency suggestions are generated by YAPP and printed for the user, never executed automatically. Environment settings must remain validated variable names and installation-relative paths, without shell expansion or interpolation supplied by configuration.

The generated shell environment file is a YAPP-owned output built from fixed templates and validated data, not a mechanism for accepting shell code from configuration. Unknown fields and invalid values must be rejected. Any new installation behavior must be implemented and reviewed in Go code rather than introduced as executable configuration.

An illustrative entry:

```yaml
apps:
  jdk@25:
    name: Eclipse Temurin JDK 25
    version: 25.0.5.1+2
    semantic_version: "25.0.5"
    release_url: https://github.com/adoptium/temurin25-binaries/releases/tag/jdk-25.0.5.1%2B2
    artifacts:
      - os: linux
        arch: amd64
        format: tar.gz
        url: https://github.com/adoptium/temurin25-binaries/releases/download/jdk-25.0.5.1%2B2/OpenJDK25U-jdk_x64_linux_hotspot_25.0.5.1_2.tar.gz
        sha256: 760f91b22c3efc9bd1b64ff950598231be82928cc807e30691a0e7a2995a62c0
        strip_components: 1
    install_path: apps/jdk/25.0.5.1+2
    executables:
      - bin/java
    environment:
      variables:
        JAVA_HOME: .
      paths:
        - bin
```

Dependencies name a package family and use npm-style semantic version constraints to select a versioned catalog entry:

```yaml
depends_on:
  - name: jdk
    version: ">=17"
```

Matching uses `github.com/Masterminds/semver/v3`. Supported forms include exact versions (`3.9.16`), comparisons (`>=17`, `<26`), caret (`^3.9.0`), tilde (`~3.9.0`), wildcards (`17.x`), hyphen ranges, space/comma-separated AND, and `||` OR. Partial versions such as `17` describe the 17.x range; a full three-part version pins a semantic version. Prereleases are excluded by default unless the constraint opts into them, but catalog entries must still use final stable releases only. SemVer build metadata does not affect matching. This is npm-style range support, not a guarantee of equivalence with every node-semver edge case or npm package-spec syntax (tags, Git URLs, etc.).

Artifact `version` remains the exact upstream release identifier. An optional `semantic_version` explicitly supplies a full SemVer compatibility version for non-SemVer releases. For example, JDK release `25.0.5.1+2` declares `semantic_version: "25.0.5"`; its fourth component and build distinguish artifacts, not compatibility ranges. No implicit truncation occurs. Exact dependency pins use the semantic version, while the catalog version, URL, and checksum pin the full artifact.

Catalog validation resolves each dependency family and requires exactly one matching provider version to satisfy its range; unknown providers, ambiguous matches, and cycles are rejected. For example, `name: jdk` with `version: "25.x"` selects catalog entry `jdk@25`. At installation time, matching uses the recorded semantic version (or a valid recorded SemVer release). An old registry can reuse a catalog mapping only when its release, artifact URL, and checksum still match. System executables found through PATH or environment variables have unverified versions; their presence is not treated as proof of compatibility. Requirements are checked per dependency edge, including transitive requirements.

Dependency order is retained for legacy per-app PATH entries. Isolated apps share one bin directory, where command ownership replaces per-app PATH precedence. Missing, incompatible, or unverified installed dependencies produce advice only; YAPP never installs them automatically or blocks an app installation because they are absent. Catalog entries should use upstream artifact URLs and verified hashes.

### Install mode and command exposure

```yaml
install_mode:
  symlink: true
  binaries:
    - [bin/java]
    - [bin/javac]
    - [bin/javap]
    - [bin/jar]
    - [bin/jshell]
```

Each binary entry is `[relative/path]` or `[relative/path, link-name]`. The path identifies an executable within the installation; the optional second value names its symlink in `~/.yapp/bin`. Without it, YAPP uses the path's basename. For example, `[lib/node_modules/corepack/dist/corepack.js, corepack]` creates `~/.yapp/bin/corepack`. Paths and names must be safe, and command names unique within the app. Linking verifies executable targets remain inside the installation and checks the entire command set for collisions before adding links. Existing entries are never overwritten; a collision reports the path and existing target while leaving the package installed. Identical links are accepted on retries. Failed link creation rolls back newly created links.

With `symlink: false`, no commands are linked. Whenever `install_mode` is present, `environment.paths` is ignored so it cannot bypass the explicit binary list. Apps without this section retain legacy PATH behavior. Environment variables are still applied independently.

Local state records `linkedBinaries` for cleanup independently of future catalog edits. Uninstall removes only symlinks whose targets match those recorded paths, preserving other owners and regular files. Re-running install repairs links for existing installations and records the selected binaries. The shared PATH entry needs activation once; environment-variable changes still require shell reload. Symlink compatibility is the catalog maintainer's responsibility for launchers that inspect their own location.

## Local state

The local state file will be `~/.yapp/.yapp_config`. It should record enough information for YAPP to list, verify, upgrade, and uninstall managed apps. Suggested fields include:

- App name and installed version
- Installation path
- Artifact URL and SHA-256 hash
- Platform and architecture
- Install time

JSON is used because this file is generated by YAPP and Go includes JSON support in its standard library. The local state is machine-specific and must not be committed to the shared catalog repository. Writes are atomic so an interrupted install does not leave a partially written state file.

Example shape (illustrative):

```json
{
  "schemaVersion": 1,
  "apps": {
    "jdk@25": {
      "name": "Eclipse Temurin JDK 25",
      "version": "25.0.5.1+2",
      "path": "apps/jdk/25.0.5.1+2",
      "artifactUrl": "https://github.com/adoptium/temurin25-binaries/releases/download/jdk-25.0.5.1%2B2/OpenJDK25U-jdk_x64_linux_hotspot_25.0.5.1_2.tar.gz",
      "sha256": "760f91b22c3efc9bd1b64ff950598231be82928cc807e30691a0e7a2995a62c0",
      "os": "linux",
      "arch": "amd64",
      "installedAt": "2026-10-01T00:00:00Z"
    }
  }
}
```

## Install and PATH flow

The proposed install flow is:

1. Load the catalog and validate the requested app and version.
2. Select the artifact matching the host operating system and architecture.
3. Download to a temporary file, verify its checksum, and cache it as `<sha256>--<app-id>--<version>.<arch>_<os>.<format>` before extraction. Use catalog values, with `amd64` rendered as `x86_64`.
4. Install under `~/.yapp` and update `.yapp_config` only after successful installation.
5. Expose the app's commands through a YAPP-managed directory on `PATH`.

YAPP does not install an app's dependencies or reject an app because those apps are absent. After installation, YAPP may check dependency executables and print a `yapp install <app>` suggestion for any missing dependency. It never runs that command itself.

YAPP writes `~/.yapp/yapp-env.sh` from the installed apps' catalog settings after each install or uninstall. The shell startup file sources it directly, so opening a shell does not start YAPP. The file contains catalog-provided environment variables such as `JAVA_HOME`, the shared `~/.yapp/bin` entry, and any legacy per-app PATH entries in dependency order. Existing PATH entries are preserved. Environment-file updates are serialized and atomically replaced.

## CLI direction

Command names are intended to feel familiar to Homebrew users. The current public command proposal is listed in the [README](README.md). The main command responsibilities are:

- `install`: select the app artifact, fetch, verify, install, expose its commands on `PATH`, and record state. It does not install dependencies.
- `uninstall`: remove the recorded app directory under `~/.yapp/apps`, update local state, and regenerate the shell environment for remaining apps. It refuses unsafe paths and symlinked install directories.
- `list`, `info`, and `search`: inspect installed apps and the shared catalog.
- `update`: refresh the local catalog copy.
- `outdated` and `upgrade`: compare installed versions with catalog versions and apply selected updates.
- `doctor`: diagnose local configuration and installation problems.
- `cleanup`: remove unused cached downloads without touching installed apps.

Command syntax and exact behavior are not finalized.

## Integrity and catalog maintenance

Each artifact should have a SHA-256 checksum in the catalog. YAPP should verify the downloaded file before extracting or installing it, and retain the checksum in local state for later inspection. Catalog changes should include the upstream URL, version, supported platform/architecture, and a verified checksum.

Because the URL and checksum are both distributed through the catalog, a checksum verifies artifact consistency against the catalog but does not independently authenticate a compromised catalog or upstream account. Catalog review and a future signing or provenance mechanism may be considered as the project matures.

Installer code must also:

- Create YAPP-owned directories with restrictive permissions and never follow paths outside `~/.yapp` when installing or uninstalling.
- Apply download timeouts and a reasonable maximum artifact size.
- Reject archive entries with absolute paths, `..` traversal, or symlinks that escape the install directory.
- Stage installs separately and publish them only after verification and extraction succeed.
- Update local state atomically, and only remove files that the local state identifies as YAPP-managed.
- Never execute scripts bundled with downloaded apps during installation, or execute commands supplied by configuration.

## Contributor workflow

See the [README](README.md) for user-facing behavior. The project structure above identifies the owning packages. For changes to what appears on PATH, read `internal/commandlinks` and `internal/shellenv` together with the installation records in `internal/state`.

Read the affected code, its callers, and nearby tests before editing. Keep changes focused, format changed Go files with `gofmt`, and cover behavior changes with tests in the owning package.

### Build and test from a checkout

Use the Go version specified in [go.mod](go.mod) or newer. Run these commands from the repository root:

```sh
go test ./...
make build
./build/yapp help
```

This builds a local binary. The separate `bash scripts/install.sh` command installs into your home directory and edits shell startup files. Use a disposable account or container when testing that flow. For changes to the installer's Go version check, also run `bash scripts/install_test.sh`.

### Update a toolchain

1. Edit [the separate catalog](https://github.com/sukumaar/yapp-catalog/blob/main/catalog.yaml). Choose a final stable release consistent with the tool's release policy in the README. Verify each platform's archive URL and SHA-256 against upstream release data.
2. Check the archive layout against the entry's extraction settings, executable paths, and command links. Preserve existing app IDs and aliases so users can still address their installed tools.
3. Update the README's version table and any tests that assert the old pin. When raising the minimum Go version, also check the bootstrap version and platform checksums in [the source installer](scripts/install.sh).
4. Run the tests, rebuild, and inspect the entry with `./build/yapp info <app-id>`. Publish the catalog and run `./build/yapp update` before inspecting it. For unpublished changes, use a disposable home with a local catalog copy.

Preserve the declarative configuration, download verification, safe extraction, atomic state updates, and command ownership guarantees described above. Report missing runtime dependencies and let the user decide whether to install them. On uninstall, remove only recorded, YAPP-managed files and links. Exercise filesystem changes in temporary directories so tests leave the contributor's installed tools and shell configuration intact.

## Open design decisions

- Final catalog filename, format, and schema
- Final local state schema and migration policy
- How YAPP adds and removes its command directory from `PATH`
- How YAPP handles command-name collisions and multiple installed versions
- Whether to support project-local version selection or lockfiles
- Catalog caching and update behavior
- Supported operating systems and architectures for the first release
- Artifact signature or catalog signing strategy
