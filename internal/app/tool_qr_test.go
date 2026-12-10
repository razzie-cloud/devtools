package app

import "testing"

func TestToolQR(t *testing.T) {
	testToolBrowser(t, "qr", `
const generated=tool.run({input:'HELLO WORLD',correction:'L',size:'256'});
assert(generated.count===21&&generated.matrix.length===21,'known version-one size');
assert(generated.scale>=1&&generated.margin>=4*generated.scale,'four-module quiet zone');
assert(generated.svg.includes('width="256"')&&generated.svg.includes('height="256"'),'selected image size');
const finder=['1111111','1000001','1011101','1011101','1011101','1000001','1111111'];
for(let r=0;r<7;r++)assert(generated.matrix[r].slice(0,7).join('')===finder[r],'finder pattern');
// Upstream qrcode-generator MIT reference GIF encodes this UTF-8 fixture.
const unicode=tool.run({input:'http://www.example.com/ążśźęćńół',correction:'M',size:'512'});
const image=new Image();image.src='data:image/gif;base64,R0lGODdhSgBKAIAAAAAAAP///ywAAAAASgBKAAAC/4yPqcvtD6OctNqLs968+w+G4kiWZgKk6roa7ZEiccACco1TeE6r9997uXYsna0xmw0VLyXsyHBCpKijk9qEPh1UrrXYAy4Xu3FtLEmCr9pucP3NGofyN9peBZ7DE3W9Tqd15+fDlxZXiPVlltiGqDb3BpnHRzj4uNgnSHkjZCiZGbXpRVrlyQZINopE9Jc5CdtaeCj7asvIWEvimet4oqkYKDZiCSrMWtobmcW8esfki2exN4XY2cj7aZQtehxIGHwR+41dDg3tdogLCm7N+ZTOOom+irqZGk//DF/vqDiv7cEpTMW4CZxVYSC5gghpOTt46dg4PGxE5aNUkeItje3Drm3zh9DewIytPl7LuBCkHiImpbEjaAvlloTm+DVzJXNftZM89lAz5vLiOZs94YysqZNmtZ8/vQiFeJApmKUPu30qU6mhKola1V0t6g2ZxqcaAK4biraE2axW004LyeNs1loGHfIkGY3uVLV7Ge4rSayvu7WAHQIGGMvn4KqqdLGd2S5xKE2lit2dfIlswJVhU/5VSRmoyEbr9NbdKhqkq156l8GJCFQZ0aRWFcOWGtZ2aN2IN3LlvPv149Kg8UZqi5ElP+JvkyXH+ns4MFnR/+0F/vEw6YDQk//6Dj68+PHky5s/jz69+vULCgAAOw==';await image.decode();
const canvas=document.createElement('canvas');canvas.width=canvas.height=74;const ctx=canvas.getContext('2d');ctx.drawImage(image,0,0);
const pixels=ctx.getImageData(0,0,74,74).data;assert(unicode.count===29,'upstream vector size');
for(let r=0;r<29;r++)for(let c=0;c<29;c++)assert(unicode.matrix[r][c]===(pixels[((r*2+8)*74+c*2+8)*4]<128?1:0),'upstream UTF-8 QR matrix '+r+','+c+' expected '+pixels[((r*2+8)*74+c*2+8)*4]+' actual '+unicode.matrix[r][c]);
assert(tool.run({input:'🙂',correction:'H',size:'1024'}).byteLength===4,'UTF-8 byte count');
for(const correction of ['L','M','Q','H'])assert(tool.run({input:'abc',correction,size:'512'}).count===21,'all correction levels');
const malicious=tool.run({input:'<svg onload="alert(1)"><script>evil()</script>',size:'512'});
assert(!malicious.svg.includes('onload')&&!malicious.svg.includes('script'),'payload never interpolated into SVG');
for(const fields of [{input:''},{input:'x',size:'100000'},{input:'x',correction:'bad'},{input:'x'.repeat(2049)},{input:'x'.repeat(2048),correction:'H'},{input:'\ud800'}]){
 let failed=false;try{tool.run(fields)}catch{failed=true}assert(failed,'invalid or oversized QR rejected');
}
el('#load-sample').click();await wait(()=>el('#input').value.includes('example.com'));el('[data-action="generate"]').click();
await wait(()=>!!document.querySelector('#result canvas'));
assert(!el('#feedback').classList.contains('error'),'production QR succeeds');
assert(el('#result canvas').width===512,'production PNG size');
assert(el('#extra a[download="qr-code.svg"]').href.startsWith('data:image/svg+xml'),'local SVG download');
assert(el('#extra a[download="qr-code.png"]').href.startsWith('data:image/png;base64,'),'local PNG download');
assert(el('#result code').textContent.startsWith('<svg'),'Copy output has SVG source');
assert(!document.querySelector('#result script'),'no payload execution');
el('#clear').click();assert(!el('#input').value&&!document.querySelector('#result canvas')&&!document.querySelector('#extra a'),'Clear drops QR and downloads');
`)
}
