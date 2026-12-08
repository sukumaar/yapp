import { getCollection } from 'astro:content';
import type { APIRoute } from 'astro';

// Publish the existing Markdown guides without duplicating their content.
export async function getStaticPaths() {
  const pages = await getCollection('docs');

  return pages
    .filter((page) => page.id.startsWith('docs/'))
    .map((page) => ({
      params: { slug: page.id.slice('docs/'.length) },
      props: { title: page.data.title, body: page.body },
    }));
}

export const GET: APIRoute = ({ props }) => {
  return new Response(`# ${props.title}\n\n${props.body}`, {
    headers: { 'Content-Type': 'text/markdown; charset=utf-8' },
  });
};
