import {bounded, outputLimit} from '../tools.js';
import ipaddr from '../vendor/ipaddr/ipaddr.js';

export const sample = {input: '192.0.2.130/24', candidate: '192.0.2.42', prefix: '26'};

function address(source) {
 const text = bounded(source, 128).trim();
 if (!text || !/^[a-f\d:.]+$/i.test(text)) throw Error('Enter an IPv4 or IPv6 address without brackets, ports or zone IDs.');
 const tail = text.slice(text.lastIndexOf(':') + 1);
 if ((!text.includes(':') || text.includes('.')) && !ipaddr.IPv4.isValidFourPartDecimal(tail)) {
  throw Error('IPv4 must contain four decimal octets without leading zeros.');
 }
 try { return ipaddr.parse(text); }
 catch { throw Error('Invalid IPv4 or IPv6 address.'); }
}
function integer(addr) {
 return addr.toByteArray().reduce((n, byte) => n << 8n | BigInt(byte), 0n);
}
function format(n, bits) {
 const bytes = Array(bits / 8);
 for (let i = bytes.length - 1; i >= 0; i--) { bytes[i] = Number(n & 255n); n >>= 8n; }
 return ipaddr.fromByteArray(bytes).toString();
}
function network(source) {
 const text = bounded(source, 256).trim();
 const parts = text.split('/');
 if (parts.length > 2) throw Error('Use an IP address with at most one CIDR prefix.');
 const addr = address(parts[0]), bits = addr.kind() === 'ipv4' ? 32 : 128;
 const prefix = parts.length === 2 ? parts[1] : String(bits);
 if (!/^(?:0|[1-9]\d{0,2})$/.test(prefix) || Number(prefix) > bits) throw Error('CIDR prefix is outside the address family range.');
 const length = Number(prefix), hostBits = BigInt(bits - length), count = 1n << hostBits;
 const mask = ((1n << BigInt(bits)) - 1n) ^ (count - 1n);
 const start = integer(addr) & mask, end = start + count - 1n;
 return {addr, bits, length, count, mask, start, end, cidr: format(start, bits) + '/' + length};
}
function note(net) {
 if (net.bits === 128) return 'IPv6 has no broadcast address. Address counts do not imply that every address can be assigned.';
 if (net.length === 31) return 'A /31 has two usable addresses on a point-to-point link (RFC 3021).';
 if (net.length === 32) return 'A /32 denotes one IPv4 address.';
 return 'IPv4 usable-host counts exclude network and broadcast only; special-use addresses may still apply.';
}

export function run(fields, action = 'inspect') {
 const net = network(fields.input || '');
 if (action === 'membership') {
  const candidate = address(fields.candidate || ''), value = integer(candidate);
  const sameFamily = candidate.kind() === net.addr.kind();
  const inside = sameFamily && value >= net.start && value <= net.end;
  return {
   text: inside ? 'In network.' : 'Not in network.',
   rows: [['Address', candidate.toString()], ['Network', net.cidr], ['Address family', candidate.kind() === 'ipv4' ? 'IPv4' : 'IPv6']],
   warning: sameFamily ? '' : 'The address and network use different IP versions. IPv4-mapped IPv6 addresses remain IPv6.',
  };
 }
 if (action === 'split') {
  const source = bounded(fields.prefix || '', 8).trim();
  if (!/^(?:0|[1-9]\d{0,2})$/.test(source)) throw Error('Enter a decimal prefix length for the new subnets.');
  const prefix = Number(source);
  if (prefix < net.length || prefix > net.bits) throw Error('The new prefix must be between the parent prefix and the address width.');
  const count = 1n << BigInt(prefix - net.length);
  if (count > 256n) throw Error('Splitting is limited to 256 subnets. Choose a shorter new prefix.');
  const size = 1n << BigInt(net.bits - prefix), lines = [];
  for (let i = 0n; i < count; i++) lines.push(format(net.start + i * size, net.bits) + '/' + prefix);
  return {text: outputLimit(lines.join('\n')), rows: [['Parent network', net.cidr], ['Subnets', String(count)], ['Addresses per subnet', String(size)]]};
 }
 if (action !== 'inspect') throw Error('Choose Inspect, Check membership or Split subnets.');
 const rows = [
  ['Address family', net.bits === 32 ? 'IPv4' : 'IPv6'],
  ['Normalized address', net.addr.toString()], ['Range classification', net.addr.range()],
  ['Network', net.cidr], ['Prefix length', String(net.length)],
  ['First address', format(net.start, net.bits)], ['Last address', format(net.end, net.bits)], ['Total addresses', String(net.count)],
 ];
 if (net.bits === 32) {
  const hosts = net.length < 31 ? net.count - 2n : net.count;
  rows.push(['Subnet mask', format(net.mask, 32)], ['Wildcard mask', format(net.count - 1n, 32)],
   ['Broadcast', net.length < 31 ? format(net.end, 32) : 'Not applicable for /31 or /32'],
   ['Usable hosts', String(hosts)], ['First usable host', format(net.start + (net.length < 31 ? 1n : 0n), 32)],
   ['Last usable host', format(net.end - (net.length < 31 ? 1n : 0n), 32)]);
 } else if (net.addr.isIPv4MappedAddress()) rows.push(['Mapped IPv4 address', net.addr.toIPv4Address().toString()]);
 return {text: net.cidr, rows, warning: note(net)};
}
