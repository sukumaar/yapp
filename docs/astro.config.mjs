import { defineConfig } from 'astro/config';
import starlight from '@astrojs/starlight';
import starlightThemeBlack from 'starlight-theme-black';

// Replace this placeholder before publishing the site.
const siteUrl = 'https://sukumaar.github.com';

export default defineConfig({
  site: siteUrl,
  base : '/yapp',
  integrations: [starlight({
    title: 'YAPP',
    description: 'Install pinned developer toolchains with YAPP, an open-source CLI for developers and AI coding agents on Linux and macOS.',
    logo: { src: './public/favicon.svg', alt: 'YAPP', replacesTitle: true },
    customCss: ['./src/styles/home.css'],
    components: { Hero: './src/components/Hero.astro' },
    favicon: '/favicon.svg',
    head: [
      { tag: 'link', attrs: { rel: 'icon', type: 'image/png', href: '/favicon.png' } },
      { tag: 'link', attrs: { rel: 'describedby', type: 'text/plain', href: '/llms.txt' } },
      {
        tag: 'script',
        attrs: { type: 'application/ld+json' },
        content: JSON.stringify({
          '@context': 'https://schema.org',
          '@type': 'SoftwareApplication',
          name: 'YAPP',
          url: siteUrl,
          description: 'An open-source CLI that installs pinned language runtimes, SDKs, and build tools for developers and AI coding agents.',
          applicationCategory: 'DeveloperApplication',
          operatingSystem: 'Linux, macOS',
          codeRepository: 'https://github.com/sukumaar/yapp',
          license: 'https://www.apache.org/licenses/LICENSE-2.0',
        }),
      },
    ],
    social: [{ icon: 'github', label: 'GitHub', href: 'https://github.com/sukumaar/yapp' }],
    plugins: [starlightThemeBlack({
      docs: { showMarkdownActions: false },
      navLinks: [
        { label: 'Docs', link: '/docs/getting-started/' },
        { label: 'Catalog', link: '/docs/catalog/' },
      ],
    })],
    sidebar: [
      { label: 'Getting started', slug: 'docs/getting-started' },
      { label: 'Commands', slug: 'docs/commands' },
      { label: 'AI coding agents', slug: 'docs/ai-coding-agents' },
      { label: 'Toolchains and catalog', slug: 'docs/catalog' },
      { label: 'Troubleshooting', slug: 'docs/troubleshooting' },
      { label: 'Contributing', slug: 'docs/contributing' },
    ],
  })],
});
