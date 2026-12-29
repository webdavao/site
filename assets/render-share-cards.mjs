import assert from 'node:assert/strict';
import { mkdir, readFile, writeFile } from 'node:fs/promises';
import { FORMAT_VERSION } from '@freshcoat-js/coatfile';
import { createTemplateRenderer } from '@freshcoat-js/coatfile/node';
import { svgToElements } from '@freshcoat-js/coatfile/svg';
import { generatePipeGrid, PIPE_PALETTES, renderPipeSvgString } from '../web/src/lib/pipes.ts';

const width = 1200;
const height = 630;
const logo = await readFile(new URL('../web/public/brand/webdavao.svg', import.meta.url), 'utf8');
const templates = new URL('./templates/', import.meta.url);
const share = new URL('../web/public/share/', import.meta.url);
await mkdir(templates, { recursive: true });
await mkdir(share, { recursive: true });

function vector(svg, id, x, y, maxSize) {
  let layer = 0;
  const { element, warnings } = svgToElements(svg, {
    id,
    maxSize,
    uniqueId: (base) => `${id}-${base}-${++layer}`,
  });
  assert.equal(warnings.length, 0, JSON.stringify(warnings));
  return { ...element, pos: { x, y } };
}

function pipes({ seed, cols, rows, cellSize, palette, x, y }) {
  const grid = generatePipeGrid({ seed, cols, rows, cellSize, density: 0.65 });
  return vector(renderPipeSvgString(grid, palette, { showGrid: false }), 'pipes', x, y);
}

function text(id, value, x, y, width, height, size, color, weight = 700) {
  return {
    id, type: 'text', pos: { x, y }, size: { width, height },
    properties: { value, color, font: { family: 'Alan Sans', size, weight } },
  };
}

const mint = PIPE_PALETTES[0];
const pine = PIPE_PALETTES[1];
const cards = [
  {
    id: 'homepage', background: mint.bg,
    elements: [
      pipes({ seed: 42, cols: 5, rows: 9, cellSize: 70, palette: mint, x: 850, y: 0 }),
      vector(logo, 'brand', 76, 92, { width: 234, height: 70 }),
      text('title', '{{title}}', 76, 250, 740, 200, 72, '#16321D'),
      text('description', '{{description}}', 80, 475, 730, 60, 30, '#2E6F42', 500),
    ],
    fields: { title: "A hub for Davao’s\nweb community", description: 'webdavao.org' },
  },
  {
    id: 'newsletter', background: pine.bg,
    elements: [
      pipes({ seed: 11, cols: 20, rows: 3, cellSize: 60, palette: pine, x: 0, y: 450 }),
      text('title', '{{title}}', 76, 95, 1030, 200, 72, '#F2FAF3'),
      text('description', '{{description}}', 80, 304, 990, 60, 31, '#F9C75C', 500),
    ],
    fields: { title: 'webDavao Newsletter', description: 'Web picks, tech events, and projects from Davao' },
  },
  {
    id: 'event-fallback', background: mint.bg,
    elements: [
      pipes({ seed: 161, cols: 7, rows: 7, cellSize: 90, palette: mint, x: 0, y: 0 }),
      vector(logo, 'brand', 670, 138, { width: 185, height: 60 }),
      text('title', '{{title}}', 670, 250, 470, 70, 48, '#16321D'),
      text('description', '{{description}}', 673, 335, 470, 90, 28, '#2E6F42', 500),
    ],
    fields: { title: 'webDavao Events', description: 'Meetups and workshops\nin Davao City' },
  },
];

const renderer = await createTemplateRenderer({ fontOptions: {} });
try {
  for (const card of cards) {
    const template = {
      format_version: FORMAT_VERSION, version: '1.0.0', id: card.id, name: card.id,
      width, height,
      fields: {
        type: 'object',
        properties: {
          title: { type: 'string', default: card.fields.title },
          description: { type: 'string', default: card.fields.description },
        },
      },
      template_data: [{
        name: 'front',
        background: { id: 'bg', type: 'rect', properties: { fill: card.background } },
        elements: card.elements,
      }],
    };
    await writeFile(new URL(`${card.id}.coat.json`, templates), JSON.stringify(template) + '\n');
    await writePNG(template, card.fields, new URL(`${card.id}.png`, share));
  }

  const masthead = {
    format_version: FORMAT_VERSION, version: '1.0.0', id: 'newsletter-header', name: 'newsletter-header',
    width: 1144, height: 96,
    fields: { type: 'object', properties: {} },
    template_data: [{
      name: 'front',
      background: { id: 'bg', type: 'rect', properties: { fill: mint.bg } },
      elements: [
        vector(logo, 'brand', 0, 5, { width: 320, height: 86 }),
        pipes({ seed: 11, cols: 6, rows: 2, cellSize: 48, palette: mint, x: 856, y: 0 }),
      ],
    }],
  };
  await writeFile(new URL('newsletter-header.coat.json', templates), JSON.stringify(masthead) + '\n');
  await writePNG(masthead, {}, new URL('../web/public/brand/newsletter-header.png', import.meta.url));
} finally {
  renderer.dispose();
}

async function writePNG(template, fields, destination) {
  const [front] = await renderer.render(template, fields);
  const png = Buffer.from(front.bytes);
  assert.equal(png.toString('ascii', 1, 4), 'PNG');
  assert.equal(png.readUInt32BE(16), template.width);
  assert.equal(png.readUInt32BE(20), template.height);
  await writeFile(destination, png);
}
