import { mkdir, readFile, writeFile } from 'node:fs/promises';
import { FORMAT_VERSION } from '@freshcoat-js/coatfile';
import { createTemplateRenderer } from '@freshcoat-js/coatfile/node';
import { svgToElements } from '@freshcoat-js/coatfile/svg';

const publicDir = new URL('../web/public/', import.meta.url);
const icons = new URL('icons/', publicDir);
const source = await readFile(new URL('./webdavao-mark.svg', import.meta.url), 'utf8');
const mark = source.slice(source.indexOf('>') + 1, source.lastIndexOf('</svg>')).trim();
const background = '#F0FFEF';

function iconSvg(size, markFraction, cornerRadius = 0) {
  const scale = size * markFraction / 107;
  const x = (size - 96 * scale) / 2;
  const y = (size - 107 * scale) / 2;
  return `<svg xmlns="http://www.w3.org/2000/svg" width="${size}" height="${size}" viewBox="0 0 ${size} ${size}">
  <rect width="${size}" height="${size}" rx="${cornerRadius}" fill="${background}"/>
  <g transform="translate(${x} ${y}) scale(${scale})">
    ${mark}
  </g>
</svg>
`;
}

// ICO supports embedded PNGs. The directory lets browsers pick the nearest size.
function encodeIco(images) {
  const header = Buffer.alloc(6 + images.length * 16);
  header.writeUInt16LE(1, 2);
  header.writeUInt16LE(images.length, 4);
  let offset = header.length;
  for (const [index, { size, bytes }] of images.entries()) {
    const entry = 6 + index * 16;
    header[entry] = size;
    header[entry + 1] = size;
    header.writeUInt16LE(1, entry + 4);
    header.writeUInt16LE(32, entry + 6);
    header.writeUInt32LE(bytes.length, entry + 8);
    header.writeUInt32LE(offset, entry + 12);
    offset += bytes.length;
  }
  return Buffer.concat([header, ...images.map(({ bytes }) => bytes)]);
}

const renderer = await createTemplateRenderer();

async function renderPng(size, markFraction, cornerRadius) {
  const { element, warnings } = svgToElements(iconSvg(size, markFraction, cornerRadius));
  if (warnings.length > 0) throw new Error(JSON.stringify(warnings));

  const [image] = await renderer.render({
    format_version: FORMAT_VERSION,
    version: '1.0.0',
    id: 'webdavao-icon',
    name: 'webDavao icon',
    width: size,
    height: size,
    fields: { type: 'object', properties: {} },
    template_data: [{
      name: 'front',
      background: { id: 'bg', type: 'rect', properties: { fill: '#00000000' } },
      elements: [element],
    }],
  }, {});
  return Buffer.from(image.bytes);
}

try {
  await mkdir(icons, { recursive: true });
  await writeFile(new URL('favicon.svg', publicDir), iconSvg(64, 0.86, 12));

  const icoImages = [];
  for (const size of [16, 32, 48]) {
    icoImages.push({ size, bytes: await renderPng(size, 0.86, size * 12 / 64) });
  }
  await writeFile(new URL('favicon.ico', publicDir), encodeIco(icoImages));

  for (const [name, size, markFraction] of [
    ['apple-touch-icon.png', 180, 0.75],
    ['icon-192.png', 192, 0.78],
    ['icon-512.png', 512, 0.78],
    ['maskable-512.png', 512, 0.56],
  ]) {
    await writeFile(new URL(name, icons), await renderPng(size, markFraction));
  }
} finally {
  renderer.dispose();
}
