# Working on YAPP

YAPP is a Go CLI that installs pinned developer toolchains under `~/.yapp`. These instructions apply throughout the repository and can be followed with any editor or coding agent. See the [README](README.md) for user-facing behavior and [ARCHITECTURE.md](ARCHITECTURE.md) for the catalog schema, installation flow, and security boundaries.

## Build and test from a checkout

Use the Go version specified in [go.mod](go.mod) or newer. Run these commands from the repository root:

```sh
go test ./...
make build
./build/yapp help
```

This builds a local binary. The separate `bash scripts/install.sh` command installs into your home directory and edits shell startup files. Use a disposable account or container when testing that flow. For changes to the installer's Go version check, also run `bash scripts/install_test.sh`.

## Find the code

Start in `cmd/yapp` for the executable and `internal/cli` for command behavior. The catalog lives in `internal/catalog`. Downloads and archive extraction live in `internal/installer`. For changes to what appears on PATH, read `internal/commandlinks` and `internal/shellenv` together with the installation records in `internal/state`.

Read the affected code, its callers, and nearby tests before editing. Keep changes focused, format changed Go files with `gofmt`, and cover behavior changes with tests in the owning package.

## Update a toolchain

1. Edit [the separate catalog](https://github.com/sukumaar/yapp-catalog/blob/main/catalog.yaml). Choose a final stable release consistent with the tool's release policy in the README. Verify each platform's archive URL and SHA-256 against upstream release data.
2. Check the archive layout against the entry's extraction settings, executable paths, and command links. Preserve existing app IDs and aliases so users can still address their installed tools.
3. Update the README's version table and any tests that assert the old pin. When raising the minimum Go version, also check the bootstrap version and platform checksums in [the source installer](scripts/install.sh).
4. Run the tests, rebuild, and inspect the entry with `./build/yapp info <app-id>`. Publish the catalog and run `./build/yapp update` before inspecting it. For unpublished changes, use a disposable home with a local catalog copy.

## Preserve installer guarantees

Keep catalog entries declarative. Verify downloads before extraction and reject paths or links that escape the installation directory. Installation must never execute archive contents or catalog-supplied commands. Report missing runtime dependencies and let the user decide whether to install them.

Preserve atomic state updates and command ownership checks. On uninstall, remove only recorded, YAPP-managed files and links. Exercise filesystem changes in temporary directories so tests leave the contributor's installed tools and shell configuration intact.
