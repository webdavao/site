const shareCardAlt = {
  homepage: 'webDavao share card with green and gold pipes and the words “A hub for Davao’s web community”',
  newsletter: 'webDavao Newsletter on a forest-green pipe pattern',
  'event-fallback': 'webDavao Events. Meetups and workshops in Davao City.',
};

type ShareImage = keyof typeof shareCardAlt | { url: string; alt: string };

export function pageHead(
  origin: string,
  path: string,
  title: string,
  description: string,
  image: ShareImage = 'homepage',
) {
  const url = new URL(path, origin).href;
  const staticCard = typeof image === 'string';
  const imagePath = staticCard ? `/share/${image}.png` : image.url;
  const imageAlt = staticCard ? shareCardAlt[image] : image.alt;
  return {
    url,
    links: [{ rel: 'canonical', href: url }],
    meta: [
      { title },
      { name: 'description', content: description },
      { property: 'og:url', content: url },
      { property: 'og:title', content: title },
      { property: 'og:description', content: description },
      { property: 'og:image', content: new URL(imagePath, origin).href },
      ...(staticCard ? [
        { property: 'og:image:type', content: 'image/png' },
        { property: 'og:image:width', content: '1200' },
        { property: 'og:image:height', content: '630' },
      ] : []),
      { property: 'og:image:alt', content: imageAlt },
      { name: 'twitter:card', content: 'summary_large_image' },
    ],
  };
}
