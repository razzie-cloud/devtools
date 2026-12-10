package app

import "testing"

func TestXMLTool(t *testing.T) {
	testToolBrowser(t, "xml", `
const formatted=tool.run({input:'<root><a>árvíz &amp; tea</a><b id="2"/></root>'},'format');
assert(formatted.text.includes('\n  <a>'),'element indentation');
assert(formatted.text.includes('árvíz &amp; tea'),'UTF-8/entity serialization');
assert(tool.run({input:formatted.text},'minify').text==='<root><a>árvíz &amp; tea</a><b id="2"/></root>','minification');
const mixed='<p>Hello <span><b>there</b></span> world! </p>';
assert(tool.run({input:mixed},'format').text===mixed,'mixed content unchanged');
assert(tool.run({input:mixed},'minify').text===mixed,'mixed content not minified');
const unicodeSpace='<p>\u00a0<a/>\u00a0</p>';assert(tool.run({input:unicodeSpace},'minify').text===unicodeSpace,'non-XML Unicode spaces remain content');
const preserve='<root xml:space="preserve"> <a>  </a> <b/> </root>';
assert(tool.run({input:preserve},'format').text===preserve,'xml:space preserve subtree');
assert(tool.run({input:'<root><a><![CDATA[a < b]]></a><b> </b></root>'},'minify').text.includes('<b> </b>'),'text-only whitespace remains');
const xml='<catalog xmlns="urn:test" xmlns:p="urn:other"><item id="1"/><item id="2">Two</item></catalog>';
const inspected=tool.run({input:xml},'inspect');
assert(inspected.rows.some(r=>r[0]==='Namespaces'&&r[1].includes('(default) = urn:test')),'default namespace inspection');
assert(tool.run({input:xml,xpath:'//d:item[@id="2"]',namespaces:'{"d":"urn:test"}'},'xpath').text.includes('Two'),'namespace-aware XPath');
assert(tool.run({input:xml,xpath:'count(//d:item)',namespaces:'{"d":"urn:test"}'},'xpath').text==='2','XPath scalar count');
assert(tool.run({input:'<root><a id="2">Two</a></root>',xpath:'string(/root/a)'},'xpath').text==='Two','XPath string');
assert(tool.run({input:'<root/>',xpath:'//missing'},'xpath').text==='No XPath matches.','empty XPath');
assert(tool.run({input:'<root>'+('<a/>'.repeat(201))+'</root>',xpath:'//a'},'xpath').warning.includes('truncated'),'result limit explicit');
for(const [fields,action]of [
 [{input:'<root><broken></root>'},'inspect'],
 [{input:'<!DOCTYPE root [<!ENTITY x "boom">]><root>&x;</root>'},'format'],
 [{input:'<!DOCTYPE root SYSTEM "https://example.com/evil.dtd"><root/>'},'format'],
 [{input:'x'.repeat((64<<10)+1)},'format'],
 [{input:'<a>'.repeat(65)+'</a>'.repeat(65)},'format'],
 [{input:'<root>'+('<a/>'.repeat(2001))+'</root>'},'format'],
 [{input:'<root/>',xpath:'//*[//*[//*]]'},'xpath'],
 [{input:'<root/>',xpath:'count(//a)+1'},'xpath'],
 [{input:'<root/>',xpath:'//a',namespaces:'[]'},'xpath'],
 [{input:'<root/>',xpath:'//a',namespaces:'{"xml":"evil"}'},'xpath'],
 [{input:'<root/>',xpath:'//a',namespaces:'{"p":4}'},'xpath'],
]){let failed=false;try{tool.run(fields,action)}catch{failed=true}assert(failed,'malformed/oversized XML or unsafe XPath rejected: '+action+' '+JSON.stringify(fields).slice(0,200));}
assert(tool.run({input:'<root><![CDATA[<!DOCTYPE root>]]></root>'},'inspect').text==='XML is well-formed.','declaration-like CDATA is safe');
assert(tool.run({input:'<root><parsererror>ordinary element</parsererror></root>'},'inspect').text==='XML is well-formed.','ordinary parsererror element remains valid');
el('#load-sample').click();await wait(()=>el('#input').value.includes('urn:example'));el('[data-action="format"]').click();
await wait(()=>el('#result').textContent.includes('Second &amp; final'));
assert(!el('#feedback').classList.contains('error'),'production XML format succeeds');
el('[data-action="xpath"]').click();await wait(()=>el('#result').textContent.includes('At most 200 matching nodes'));
assert(el('#result code').textContent.includes('Second'),'production XPath action');
el('#input').value='<svg xmlns="http://www.w3.org/2000/svg"><script>alert(1)</script></svg>';
el('[data-action="format"]').click();await wait(()=>el('#result code').textContent.includes('<script>'));
assert(!el('#result').querySelector('svg,script'),'XML output is text only');
el('#clear').click();assert(!el('#input').value&&!el('#xpath').value&&!el('#namespaces').value,'clear XML fields');
`)
}
