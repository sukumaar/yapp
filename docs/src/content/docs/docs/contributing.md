---
title: Contributing
description: Where to make CLI, catalog, and documentation changes.
---

## CLI changes

Work in the [YAPP repository](https://github.com/sukumaar/yapp). Read its `AGENTS.md` and `ARCHITECTURE.md`, then run:

```sh
go test ./...
make build
```

Keep changes focused and preserve download verification, safe archive extraction, atomic state updates, and command ownership checks.

## Catalog changes

Work in [yapp-catalog](https://github.com/sukumaar/yapp-catalog). Update the root `catalog.yaml` with upstream archive URLs and verified SHA-256 checksums for every supported platform.

Check the archive layout and executable paths. Publish final stable releases. Changes to the schema or supported install behavior require a compatible CLI change.

## Documentation changes

The site lives in `docs/` inside the CLI repository.

- Edit the homepage in `docs/src/content/docs/index.mdx`.
- Edit documentation in `docs/src/content/docs/docs/`.
- Edit navigation in `docs/astro.config.mjs`.

From `docs/`, run:

```sh
npm ci
npm run dev
```

Before submitting changes, run `npm run build`.
