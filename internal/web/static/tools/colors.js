import {bounded, outputLimit} from '../tools.js';

export const sample = {input:'#202e50', background:'#ffcb67', canvas:'#ffffff'};
const note = 'Use hex, numeric rgb()/rgba() or hsl()/hsla() with percentage saturation/lightness. Colors are clamped to sRGB. Alpha uses sRGB source-over: background over the opaque canvas, then foreground over the background. HEX output rounds channels and alpha to 8 bits. Contrast decisions use unrounded values, not the displayed ratio.';
const thresholdNote = 'WCAG 2.2 text contrast thresholds only: AA normal 4.5:1, AA large 3:1, AAA normal 7:1, AAA large 4.5:1. Large text means at least 18 pt, or 14 pt bold. This does not evaluate overall accessibility.';
const number = /^[-+]?(?:\d+(?:\.\d*)?|\.\d+)(?:e[-+]?\d+)?(%|deg|grad|rad|turn)?$/i;
const clamp = value => Math.max(0, Math.min(1, value));
const decimal = value => String(Number(value.toFixed(8)));

export function mount({root, node, t}) {
 const help = node('p', t(note), 'status-note');
 root.querySelector('.panel').append(help);
 return () => help.remove();
}

function component(token, scale, unit = '') {
 const match = number.exec(token);
 if (!match || !Number.isFinite(Number.parseFloat(token))) throw Error('Use finite numeric color components.');
 const suffix = (match[1] || '').toLowerCase();
 if (suffix !== '' && suffix !== '%' || unit === '%' && suffix !== '%') throw Error('Use percentage saturation and lightness for HSL.');
 return clamp(Number.parseFloat(token) / (suffix === '%' ? 100 : scale));
}

function parse(source) {
 const text = bounded(source || '', 256).trim();
 if (!text) throw Error('Enter foreground, background and canvas colors.');
 const hex = /^#(?:[\da-f]{3}|[\da-f]{4}|[\da-f]{6}|[\da-f]{8})$/i.test(text);
 const fn = /^(rgba?|hsla?)\(([^()]*)\)$/i.exec(text);
 if (!hex && (!fn || !/^[\d+\-.,%/\sadeglnrtu]+$/i.test(fn[2])) || !CSS.supports('color', text)) {
  throw Error('Use an sRGB hex, numeric RGB or HSL color. Names, variables, relative colors and other color spaces are not supported.');
 }
 if (hex) {
  let digits = text.slice(1);
  if (digits.length <= 4) digits = [...digits].map(digit => digit + digit).join('');
  if (digits.length === 6) digits += 'ff';
  return digits.match(/../g).map(pair => Number.parseInt(pair,16) / 255);
 }
 const tokens = fn[2].trim().split(/[,/\s]+/);
 if (tokens.length < 3 || tokens.length > 4) throw Error('Use three color components and an optional alpha value.');
 const alpha = tokens.length === 4 ? component(tokens[3], 1) : 1;
 if (fn[1].toLowerCase().startsWith('rgb')) return [...tokens.slice(0,3).map(token => component(token,255)), alpha];
 const hueMatch = number.exec(tokens[0]);
 if (!hueMatch || hueMatch[1] === '%' || !Number.isFinite(Number.parseFloat(tokens[0]))) throw Error('Use a numeric HSL hue with deg, grad, rad or turn units.');
 const factor = {deg:1,grad:0.9,rad:180/Math.PI,turn:360}[(hueMatch[1] || 'deg').toLowerCase()];
 const angle = (Number.parseFloat(tokens[0]) % (360 / factor)) * factor;
 const hue = ((angle % 360) + 360) % 360 / 60;
 const saturation = component(tokens[1],100,'%'), lightness = component(tokens[2],100,'%');
 const chroma = 2 * Math.min(lightness, 1-lightness) * saturation;
 const cross = chroma * (1 - Math.abs(hue % 2 - 1)), offset = lightness - chroma / 2;
 const sectors = [[chroma,cross,0],[cross,chroma,0],[0,chroma,cross],[0,cross,chroma],[cross,0,chroma],[chroma,0,cross]];
 return [...sectors[Math.floor(hue)].map(value => value + offset), alpha];
}

function hsl([red,green,blue]) {
 const high = Math.max(red,green,blue), low = Math.min(red,green,blue), delta = high - low, lightness = (high + low) / 2;
 let hue = 0;
 if (delta) hue = (high === red ? (green-blue)/delta : high === green ? (blue-red)/delta + 2 : (red-green)/delta + 4) * 60;
 return [((hue % 360) + 360) % 360, delta ? clamp(delta / (lightness <= 0.5 ? high + low : 2 - high - low)) * 100 : 0, lightness * 100];
}
function formats(color) {
 const alpha = color[3], rgb = color.slice(0,3).map(value => decimal(value * 255)), converted = hsl(color).map(decimal);
 const hex = color.slice(0,alpha < 1 ? 4 : 3).map(value => Math.round(value * 255).toString(16).padStart(2,'0')).join('');
 const suffix = alpha < 1 ? ' / ' + decimal(alpha) : '';
 return {hex:'#'+hex, rgb:`rgb(${rgb.join(' ')}${suffix})`, hsl:`hsl(${converted[0]} ${converted[1]}% ${converted[2]}%${suffix})`};
}
// Simple source-over in encoded sRGB; the backdrop is already opaque.
function composite(front, back) { return [...front.slice(0,3).map((value,index) => value * front[3] + back[index] * (1-front[3])), 1]; }
function luminance(color) {
 const linear = color.slice(0,3).map(value => value <= 0.04045 ? value / 12.92 : ((value + 0.055) / 1.055) ** 2.4);
 return linear[0] * 0.2126 + linear[1] * 0.7152 + linear[2] * 0.0722;
}

export function run(fields, action = 'convert') {
 if (action !== 'convert') throw Error('Choose Convert and check for colors.');
 const foreground = parse(fields.input), background = parse(fields.background), canvas = parse(fields.canvas);
 if (canvas[3] !== 1) throw Error('The canvas color must be fully opaque.');
 const renderedBackground = composite(background,canvas), renderedForeground = composite(foreground,renderedBackground);
 const first = luminance(renderedForeground), second = luminance(renderedBackground);
 const ratio = (Math.max(first,second) + 0.05) / (Math.min(first,second) + 0.05);
 const labels = fields._language === 'hu' ? ['Előtér','Háttér','Alap','Megfelel','Nem felel meg'] : ['Foreground','Background','Canvas','Pass','Fail'];
 const original = [foreground,background,canvas].map(formats);
 const text = original.map((color,index) => `${labels[index]}\nHEX: ${color.hex}\nRGB: ${color.rgb}\nHSL: ${color.hsl}`).join('\n\n');
 const rows = [
  ['Rendered foreground', formats(renderedForeground).rgb], ['Rendered background', formats(renderedBackground).rgb],
  ['Contrast ratio (approximate)', ratio.toFixed(4) + ':1'],
  ...[['AA normal text (4.5:1)',4.5],['AA large text (3:1)',3],['AAA normal text (7:1)',7],['AAA large text (4.5:1)',4.5]].map(([label,threshold]) => [label,ratio >= threshold ? labels[3] : labels[4]]),
 ];
 return {text:outputLimit(text), rows, warning:thresholdNote, ratio, colors:{foreground,background,canvas}, preview:{foreground:formats(renderedForeground).rgb,background:formats(renderedBackground).rgb}};
}

export function render(result, {extra, node, t}) {
 const preview = node('div', undefined, 'status-note');
 preview.dataset.colorPreview = 'true';
 preview.setAttribute('role','img'); preview.setAttribute('aria-label',t('Color preview'));
 preview.style.backgroundColor = result.preview.background;
 preview.style.color = result.preview.foreground;
 const normal = node('p',t('Normal text')), large = node('p',t('Large text'));
 normal.style.fontSize = '16px'; normal.style.color = 'inherit';
 large.style.fontSize = '24px'; large.style.fontWeight = '700'; large.style.color = 'inherit'; large.style.marginBottom = '0';
 preview.append(normal,large); extra.append(preview);
}
