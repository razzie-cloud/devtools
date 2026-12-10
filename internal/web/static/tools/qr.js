import {bounded, bytes, outputLimit} from '../tools.js';
import qrcode from '../vendor/qrcode-generator/index.js';

// The library's default byte converter is Latin-1; QR payloads here are UTF-8.
qrcode.stringToBytes = text => Array.from(bytes(text));

export const sample = {input: 'https://example.com/development', correction: 'M', size: '512'};

export function run(fields, action = 'generate') {
  const input = fields.input || '';
  if (!input.length) throw Error('Enter text or a URL to encode.');
  if (!input.isWellFormed()) throw Error('QR input contains an unpaired Unicode surrogate.');
  bounded(input, 2048);
  if (action !== 'generate') throw Error('Choose Generate for QR codes.');
  const correction = fields.correction || 'M';
  if (!['L', 'M', 'Q', 'H'].includes(correction)) throw Error('Choose a supported error correction level.');
  const selectedSize = fields.size || '512';
  if (!['256', '512', '1024'].includes(selectedSize)) throw Error('Choose an image size of 256, 512 or 1024 pixels.');
  const size = Number(selectedSize);
  let qr;
  try {
    qr = qrcode(0, correction);
    qr.addData(input, 'Byte');
    qr.make();
  } catch {
    throw Error('Text is too large for this error correction level. Reduce it or choose a lower level.');
  }
  const count = qr.getModuleCount();
  const scale = Math.floor(size / (count + 8));
  const margin = Math.floor((size - count * scale) / 2);
  const matrix = Array.from({length: count}, (_, row) => Array.from({length: count}, (_, col) => qr.isDark(row, col) ? 1 : 0));
  // SVG coordinates contain only bounded integers from the trusted QR matrix.
  const path = [];
  for (let row = 0; row < count; row++) {
    for (let col = 0; col < count; col++) {
      if (matrix[row][col]) path.push(`M${margin + col * scale},${margin + row * scale}h${scale}v${scale}h-${scale}z`);
    }
  }
  const svg = outputLimit(`<svg xmlns="http://www.w3.org/2000/svg" width="${size}" height="${size}" viewBox="0 0 ${size} ${size}" shape-rendering="crispEdges"><rect width="${size}" height="${size}" fill="white"/><path d="${path.join('')}" fill="black"/></svg>`);
  return {text: '', svg, matrix, size, scale, margin, count, byteLength: bytes(input).length, correction};
}

export function render(result, {extra, node, t}) {
  const output = extra.previousElementSibling;
  const source = node('pre');
  source.hidden = true;
  source.append(node('code', result.svg));
  const canvas = node('canvas');
  canvas.width = canvas.height = result.size;
  canvas.setAttribute('role', 'img');
  canvas.setAttribute('aria-label', t('Generated QR code'));
  const context = canvas.getContext('2d');
  if (!context) throw Error('QR preview is unavailable in this browser.');
  context.fillStyle = '#fff';
  context.fillRect(0, 0, result.size, result.size);
  context.fillStyle = '#000';
  for (let row = 0; row < result.count; row++) {
    for (let col = 0; col < result.count; col++) {
      if (result.matrix[row][col]) context.fillRect(result.margin + col * result.scale, result.margin + row * result.scale, result.scale, result.scale);
    }
  }
  output.copyText = result.svg;
  output.replaceChildren(source, canvas);
  const controls = node('div', undefined, 'tool-actions');
  const svg = node('a', t('Download SVG'));
  svg.href = 'data:image/svg+xml;charset=utf-8,' + encodeURIComponent(result.svg);
  svg.download = 'qr-code.svg';
  const png = node('a', t('Download PNG'));
  png.href = canvas.toDataURL('image/png');
  png.download = 'qr-code.png';
  controls.append(svg, png);
  const description = node('p', `${result.size} × ${result.size} px · ${result.byteLength} UTF-8 ${t('bytes')} · ${t('Error correction')} ${result.correction}`, 'muted');
  const note = node('p', t('Copy output copies the SVG source. QR codes contain UTF-8 text; scanner support may vary.'), 'status-note');
  extra.append(description, controls, note);
}
