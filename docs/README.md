# YAPP website

A static Astro site using Starlight and the [Starlight Theme Black](https://github.com/adrian-ub/starlight-theme-black).

## Run locally

Use Node.js 22.23.4 or newer, as required by the installed Astro release.

```sh
cd docs
npm ci
npm run dev
```

## Edit the site

- Landing page: `src/content/docs/index.mdx`
- Documentation: Markdown files in `src/content/docs/docs/`
- Navigation: `astro.config.mjs`
- Homepage layout: `src/styles/home.css`
- Homepage heading, actions, and status label: `src/components/Hero.astro`
- Theme and header links: the `starlightThemeBlack()` options in `astro.config.mjs`

## Build

```sh
npm run build
npm run preview
```

The static output is in `dist/`. The site is hosted at `https://yapp.sukumaar.com/` using GitHub Pages and serves from the domain root without an Astro `base` prefix. The workflow in `../.github/workflows/deploy.yml` publishes changes pushed to `main`.

In the repository's Settings → Pages, select GitHub Actions as the publishing source and set the custom domain to `yapp.sukumaar.com`. At the active DNS provider, create a CNAME record with host `yapp` pointing to `sukumaar.github.io`. Once GitHub validates DNS and provisions the certificate, enable Enforce HTTPS. This Actions deployment does not require a repository `CNAME` file.

The tool table links readers to the live catalog and `yapp info` for exact versions, so routine catalog releases do not require website edits.

Starlight is pinned to 0.42.11 for theme compatibility. Verify theme switching before upgrading it.

## Search and agent discovery

The public URL is `https://yapp.sukumaar.com`. Keep it consistent in `astro.config.mjs`, `public/robots.txt`, and `public/llms.txt` when changing domains. Astro and Starlight use the configured URL for canonical links, social metadata, and the sitemap.

Page titles and descriptions live in each page's frontmatter. The homepage includes SoftwareApplication structured data. `public/llms.txt` links to agent-readable guides. The Markdown endpoints in `src/pages/docs/[...slug].md.ts` reuse the existing guide content at `/docs/<slug>.md`.

When adding a guide, add it to the navigation and `public/llms.txt`. These files help discovery and reading; they do not guarantee search rankings or AI recommendations.
