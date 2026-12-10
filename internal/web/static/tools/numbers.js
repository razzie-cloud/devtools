import {bounded, outputLimit} from '../tools.js';

export const sample = {mode:'Base conversion', base:'Decimal', width:'8', interpretation:'Unsigned', 'from-unit':'B', 'to-unit':'KiB', input:'9007199254740993'};
const baseNote = 'Choose the input base explicitly. Optional matching 0b, 0o or 0x prefixes are accepted. Hexadecimal digits such as 0beef remain hexadecimal. Integers remain exact; fractions and exponents are not accepted. Input is limited to 4 KiB.';
const bitNote = 'Nonnegative input is a raw bit pattern; signed mode also accepts negative integers. Values must fit the selected width without truncation. Bit 0 is the least significant bit. Signed values use two’s complement.';
const byteNote = 'SI units use powers of 1000; IEC units use powers of 1024. B means bytes. Fractional bytes remain exact, without rounding. Use a nonnegative plain decimal, at most 256 characters and 64 fractional digits.';

export function mount({root, node, t}) {
 const note = node('p', undefined, 'status-note');
 root.querySelector('.panel').append(note);
 const mode = root.querySelector('#mode');
 const update = () => {
  const bits = mode.value === 'Bit inspection', sizes = mode.value === 'Byte sizes';
  for(const id of ['base','width','interpretation','from-unit','to-unit']) {
   root.querySelector('#'+id).parentElement.hidden = id === 'base' ? sizes : ['width','interpretation'].includes(id) ? !bits : !sizes;
  }
  note.textContent = t(sizes ? byteNote : bits ? bitNote : baseNote);
 };
 mode.addEventListener('change', update); update();
 return () => {mode.removeEventListener('change', update);note.remove();};
}

const bases = {Decimal:10, Binary:2, Octal:8, Hexadecimal:16};
function integer(source, name) {
 let text = bounded(source, 4096).trim();
 const base = Object.hasOwn(bases,name) ? bases[name] : null;
 if(!base) throw Error('Choose a supported input base.');
 let negative = false;
 if(/^[+-]/.test(text)) {negative = text[0] === '-';text = text.slice(1);}
 const prefix = {2:'0b',8:'0o',16:'0x'}[base];
 if(prefix && text.toLowerCase().startsWith(prefix)) text = text.slice(2);
 const valid = base === 2 ? /^[01]+$/ : base === 8 ? /^[0-7]+$/ : base === 10 ? /^\d+$/ : /^[\da-f]+$/i;
 if(!valid.test(text)) throw Error('Enter whole-number digits for the selected base; fractions and exponents are unsupported.');
 const value = BigInt((base === 2 ? '0b' : base === 8 ? '0o' : base === 16 ? '0x' : '')+text);
 return negative ? -value : value;
}
function prefixed(value, base, prefix) { return (value < 0n ? '-' : '') + prefix + (value < 0n ? -value : value).toString(base); }
function convertBase(fields) {
 const value = integer(fields.input || '', fields.base || 'Decimal');
 return {text:outputLimit([
  'Binary: ' + prefixed(value,2,'0b'),
  'Octal: ' + prefixed(value,8,'0o'),
  'Decimal: ' + value.toString(),
  'Hexadecimal: ' + prefixed(value,16,'0x'),
 ].join('\n')), warning:baseNote};
}
function inspectBits(fields) {
 const value = integer(fields.input || '', fields.base || 'Decimal');
 const widthText = fields.width || '8';
 if(!['8','16','32','64','128','256'].includes(widthText)) throw Error('Choose a bit width of 8, 16, 32, 64, 128 or 256.');
 const width = Number(widthText), signed = fields.interpretation === "Signed two's complement";
 if(!signed && fields.interpretation && fields.interpretation !== 'Unsigned') throw Error('Choose unsigned or signed two’s-complement interpretation.');
 const maximum = (1n << BigInt(width)) - 1n, minimum = signed ? -(1n << BigInt(width - 1)) : 0n;
 if(value < minimum || value > maximum) throw Error('The value does not fit the selected bit width and interpretation. No bits were truncated.');
 const pattern = BigInt.asUintN(width,value), bitString = pattern.toString(2).padStart(width,'0');
 const set = [];
 for(let bit=0;bit<width;bit++) if(pattern & (1n << BigInt(bit))) set.push(bit);
 return {
  text:outputLimit(bitString.match(/.{1,8}/g).join(' ')),
  rows:[['Bit width',widthText],['Bit interpretation',signed ? "Signed two's complement" : 'Unsigned'],
   ['Interpreted decimal',String(signed ? BigInt.asIntN(width,pattern) : pattern)],
   ['Unsigned decimal',String(pattern)],['Signed decimal',String(BigInt.asIntN(width,pattern))],
   ['Hexadecimal','0x'+pattern.toString(16).padStart(width/4,'0')],
   ['Set bit count',String(set.length)],['Set bit positions (LSB = 0)',set.length ? set.join(', ') : '(none)']],
  warning:bitNote,
 };
}

const units = new Map([['B',1n]]);
for(const [index,name]of ['kB','MB','GB','TB','PB','EB'].entries())units.set(name,1000n ** BigInt(index+1));
for(const [index,name]of ['KiB','MiB','GiB','TiB','PiB','EiB'].entries())units.set(name,1024n ** BigInt(index+1));
function decimal(numerator, denominator) {
 const whole = numerator / denominator;
 let remainder = numerator % denominator, fraction = '';
 // All allowed denominators contain only factors 2 and 5, so decimals terminate.
 while(remainder && fraction.length < 128) {
  remainder *= 10n;fraction += String(remainder / denominator);remainder %= denominator;
 }
 if(remainder) throw Error('The exact decimal exceeds the byte-size conversion limit.');
 return String(whole)+(fraction ? '.'+fraction : '');
}
function byteSizes(fields) {
 const text = bounded(fields.input || '',256).trim();
 if(!/^\d+(?:\.\d+)?$/.test(text)) throw Error('Enter a nonnegative plain decimal byte amount without a sign, exponent or unit suffix.');
 const [whole,fraction=''] = text.split('.');
 if(fraction.length > 64) throw Error('Byte amounts are limited to 64 fractional digits.');
 const from = fields['from-unit'] || 'B', to = fields['to-unit'] || 'KiB';
 if(!units.has(from) || !units.has(to)) throw Error('Choose supported SI or IEC byte units.');
 const numerator = BigInt(whole+fraction)*units.get(from), denominator = 10n ** BigInt(fraction.length);
 return {
  text:outputLimit(decimal(numerator,denominator*units.get(to))+' '+to),
  rows:[...units].map(([name,factor])=>[name,decimal(numerator,denominator*factor)]),
  warning:byteNote,
 };
}
export function run(fields, action='convert') {
 if(action !== 'convert') throw Error('Choose Convert for numbers.');
 switch(fields.mode || 'Base conversion') {
  case 'Base conversion': return convertBase(fields);
  case 'Bit inspection': return inspectBits(fields);
  case 'Byte sizes': return byteSizes(fields);
  default: throw Error('Choose Base conversion, Bit inspection or Byte sizes.');
 }
}
