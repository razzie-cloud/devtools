import {bounded, bytes, outputLimit} from '../tools.js';

export const sample = {
  input: '<catalog xmlns:p="urn:example"><p:item id="1"><p:name>First</p:name></p:item><p:item id="2"><p:name>Second &amp; final</p:name></p:item></catalog>',
  xpath: '//p:item[@id="2"]/p:name',
  namespaces: '{"p":"urn:example"}',
  indent: '2 spaces',
};

const XML = 'http://www.w3.org/XML/1998/namespace';
const XMLNS = 'http://www.w3.org/2000/xmlns/';
const NORMALIZATION = 'XML serialization normalizes entities, quotes and empty tags, and omits the XML declaration. Element-only whitespace may change; mixed content and xml:space="preserve" remain intact.';
const PATH_HELP = 'XPath supports up to 16 path steps, numeric or attribute-equality predicates, and one count/string/boolean/name/local-name/namespace-uri wrapper. Bind a prefix for default namespaces. At most 200 matching nodes are shown.';

function parse(input) {
  bounded(input, 64 << 10);
  if (!input.trim()) throw Error('Enter XML to inspect.');
  const declarations = input.replace(/<!--[\s\S]*?-->|<!\[CDATA\[[\s\S]*?\]\]>/g, '');
  if (/<!\s*(?:DOCTYPE|ENTITY)\b/i.test(declarations)) throw Error('DTD and entity declarations are not supported.');
  const doc = new DOMParser().parseFromString(input, 'application/xml');
  const parserError = [...doc.getElementsByTagName('parsererror')].find(node => ['http://www.mozilla.org/newlayout/xml/parsererror.xml', 'http://www.w3.org/1999/xhtml'].includes(node.namespaceURI));
  if (parserError) {
    const message = parserError.textContent.replace(/This page contains the following errors:|Below is a rendering of the page up to the first error\./g, '').trim().slice(0, 500);
    throw Error('XML syntax error: ' + message);
  }
  if (!doc.documentElement) throw Error('Enter a complete XML document.');
  let count = 0, elements = 0;
  const namespaces = new Set();
  const stack = [[doc, 0]];
  while (stack.length) {
    const [current, depth] = stack.pop();
    if (++count > 2000) throw Error('XML is limited to 2,000 nodes and attributes.');
    if (depth > 64) throw Error('XML nesting exceeds 64 levels.');
    if (current.nodeType === 1) {
      elements++;
      count += current.attributes.length;
      if (count > 2000) throw Error('XML is limited to 2,000 nodes and attributes.');
      for (const attr of current.attributes) {
        if (attr.namespaceURI === XMLNS) namespaces.add((attr.localName === 'xmlns' ? '(default)' : attr.localName) + ' = ' + attr.value);
      }
    }
    for (const child of current.childNodes) stack.push([child, depth + (child.nodeType === 1 ? 1 : 0)]);
  }
  return {doc, count, elements, namespaces: [...namespaces]};
}

// Native serialization preserves mixed content; only element-only layout is adjusted.
function layout(element, action, indent, depth = 0) {
  const children = [...element.childNodes];
  if (element.getAttributeNS(XML, 'space') === 'preserve' || children.some(n => n.nodeType === 4 || n.nodeType === 3 && !/^[\t\n\r ]*$/.test(n.nodeValue))) return;
  if (!children.some(n => n.nodeType === 1)) return;
  for (const child of children) {
    if (child.nodeType === 1) layout(child, action, indent, depth + 1);
    if (child.nodeType === 3 && /^[\t\n\r ]*$/.test(child.nodeValue)) child.remove();
  }
  if (action !== 'format') return;
  for (const child of [...element.childNodes]) element.insertBefore(element.ownerDocument.createTextNode('\n' + indent.repeat(depth + 1)), child);
  element.append(element.ownerDocument.createTextNode('\n' + indent.repeat(depth)));
}

function namespaceResolver(doc, source) {
  bounded(source, 4096);
  let bindings;
  try { bindings = JSON.parse(source || '{}'); } catch { throw Error('XPath namespaces must be a JSON object of prefix-to-URI strings.'); }
  if (!bindings || typeof bindings !== 'object' || Array.isArray(bindings) || Object.keys(bindings).length > 16) throw Error('XPath namespaces must contain at most 16 prefix-to-URI strings.');
  for (const [prefix, uri] of Object.entries(bindings)) {
    if (!/^[A-Za-z_][A-Za-z0-9_.-]*$/.test(prefix) || typeof uri !== 'string' || !uri || uri.length > 512 || prefix === 'xmlns' || prefix === 'xml' && uri !== XML) throw Error('Use valid namespace prefixes and nonempty URI strings.');
  }
  return prefix => prefix === 'xml' ? XML : Object.hasOwn(bindings, prefix) ? bindings[prefix] : doc.documentElement.lookupNamespaceURI(prefix);
}

function query(doc, expression, namespaces) {
  bounded(expression, 256);
  if (!expression.trim()) throw Error('Enter an XPath path.');
  const path = expression.trim().replace(/^(?:count|string|boolean|name|local-name|namespace-uri)\(([\s\S]*)\)$/, '$1');
  const name = '[A-Za-z_][A-Za-z0-9_.-]*(?::[A-Za-z_][A-Za-z0-9_.-]*)?';
  const predicate = `\\[(?:[1-9][0-9]{0,3}|@${name}\\s*=\\s*(?:"[^"\\r\\n]*"|'[^'\\r\\n]*'))\\]`;
  const step = `(?:${name}|\\*|@(?:${name}|\\*)|text\\(\\)|comment\\(\\)|node\\(\\))(?:${predicate}){0,2}`;
  // Restrict query shape before native XPath evaluation to avoid nested scans on the UI thread.
  if (!(new RegExp(`^(?:/{1,2})?${step}(?:/{1,2}${step}){0,15}$`)).test(path)) throw Error('Use a bounded XPath path with numeric or attribute-equality predicates.');
  let result;
  try { result = doc.evaluate(expression, doc, namespaceResolver(doc, namespaces), XPathResult.ANY_TYPE, null); }
  catch (error) {
    if (error.message.startsWith('XPath namespaces') || error.message.startsWith('Use valid namespace')) throw error;
    throw Error('XPath could not be evaluated. Check the path and namespace prefixes.');
  }
  if (result.resultType === XPathResult.NUMBER_TYPE) return {text: String(result.numberValue), warning: PATH_HELP};
  if (result.resultType === XPathResult.STRING_TYPE) return {text: outputLimit(result.stringValue), warning: PATH_HELP};
  if (result.resultType === XPathResult.BOOLEAN_TYPE) return {text: String(result.booleanValue), warning: PATH_HELP};
  const serializer = new XMLSerializer(), parts = [];
  let next, size = 0;
  while ((next = result.iterateNext())) {
    if (parts.length >= 200) return {text: outputLimit(parts.join('\n\n')), warning: 'XPath results were truncated to the first 200 nodes. ' + PATH_HELP};
    const text = next.nodeType === 2 ? `${next.name}="${next.value}"` : serializer.serializeToString(next);
    size += bytes(text).length + 2;
    if (size > 4 << 20) throw Error('Output exceeds 4 MiB.');
    parts.push(text);
  }
  return {text: parts.length ? outputLimit(parts.join('\n\n')) : 'No XPath matches.', warning: PATH_HELP};
}

export function run(fields, action = 'format') {
  const {doc, count, elements, namespaces} = parse(fields.input || '');
  if (action === 'xpath') return query(doc, fields.xpath || '', fields.namespaces || '');
  const rows = [['Root element', doc.documentElement.nodeName], ['Elements', String(elements)], ['Nodes and attributes', String(count)], ['Namespaces', namespaces.length ? namespaces.join('\n') : '(none)']];
  if (action === 'inspect') return {text: 'XML is well-formed.', rows, warning: PATH_HELP};
  if (!['format', 'minify'].includes(action)) throw Error('Choose Format, Minify, Inspect or Query XPath.');
  const indentation = fields.indent || '2 spaces';
  if (!['2 spaces', '4 spaces', 'Tabs'].includes(indentation)) throw Error('Choose a supported indentation.');
  layout(doc.documentElement, action, indentation === 'Tabs' ? '\t' : indentation === '4 spaces' ? '    ' : '  ');
  return {text: outputLimit(new XMLSerializer().serializeToString(doc)), rows, warning: NORMALIZATION};
}
