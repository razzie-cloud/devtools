package app

import (
	"github.com/razzie-cloud/devtools/tests/browser"
	"testing"
)

func TestToolColors(t *testing.T) {
	testToolBrowser(t, "colors", `const messages=`+string(browser.Read("internal/web/static/hu.json"))+`;

const check=(input,background='#ffffff',canvas='#ffffff')=>tool.run({input,background,canvas});
const hu=tool.run({input:'#000',background:'#fff',canvas:'#fff',_language:'hu',_messages:messages});assert(hu.text.includes('Előtér')&&hu.text.includes('Háttér')&&hu.text.includes('Alap'),'Hungarian labels from catalog');assert(hu.rows.some(row=>row[1]==='Megfelel'),'Hungarian result from catalog');
const near=(actual,expected,epsilon=1e-8)=>Math.abs(actual-expected)<epsilon;
const row=(result,key)=>result.rows.find(item=>item[0]===key)?.[1];
assert(near(check('#000').ratio,21)&&near(check('#fff','#000').ratio,21),'black/white vector');
assert(near(check('#000','#000').ratio,1),'same color vector');
assert(near(check('#ff0000').ratio,3.9984767707539985),'red/white WCAG vector');
const red=check('hsl(360 100% 50% / 25%)');assert(red.text.includes('#ff000040')&&red.text.includes('rgb(255 0 0 / 0.25)'),'HSL conversion and hex alpha rounding');
for(const hue of ['-120deg','240deg','266.666666666667grad','4.188790204786391rad','0.666666666666667turn']) {
 const color=check('hsl('+hue+' 100% 50%)').colors.foreground;
 assert(near(color[0],0)&&near(color[1],0)&&near(color[2],1),'angle units '+hue);
}
const gray=check('rgb(50% 50% 50% / 0.5)');assert(gray.colors.foreground[0]===0.5&&gray.text.includes('rgb(127.5 127.5 127.5 / 0.5)'),'percentage channels retain precision');
const alpha=check('#0008');assert(near(alpha.colors.foreground[3],8/15),'hex alpha retains exact fraction');
assert(near(check('rgba(0,0,0,0.5)').ratio,3.976653024912438),'foreground alpha composite');
const background=check('#000','rgba(255,255,255,0.5)','#000');assert(near(background.ratio,5.280822809644651),'background composited over explicit canvas');
assert(near(check('rgba(0,0,0,0)','#fff').ratio,1),'invisible foreground has no contrast');
assert(check('rgb(118.65 118.65 118.65)').ratio>4.5&&row(check('rgb(118.65 118.65 118.65)'),'AA normal text (4.5:1)')==='Pass','fractional channels are not rounded before WCAG decision');
assert(check('rgb(118.66 118.66 118.66)').ratio<4.5&&row(check('rgb(118.66 118.66 118.66)'),'AA normal text (4.5:1)')==='Fail','threshold decisions use unrounded ratio');
assert(row(check('#777'),'AA large text (3:1)')==='Pass'&&row(check('#777'),'AA normal text (4.5:1)')==='Fail','normal and large thresholds differ');
assert(check('#fff').warning.includes('does not evaluate overall accessibility'),'scope explained');
assert(!/NaN|Infinity/.test(check('rgb(1e-300 0 0)').text),'very small channels keep finite format conversion');
const clamped=check('rgb(300 -20 0)');assert(clamped.text.includes('#ff0000'),'sRGB channels clamp');
for(const input of ['', 'red','transparent','currentColor','inherit','var(--pico-color)','rgb(from red r g b)','color(display-p3 1 0 0)','oklch(50% .2 30)','url(https://example.test/)','<img src=x>','#12','#12345','rgb(1 2)','hsl(0 50 50)','rgb(calc(1 + 2) 0 0)','rgb(1e999 0 0)','x'.repeat(257)]) {
 let failed=false;try{check(input)}catch{failed=true}assert(failed,'unsupported or malformed color rejected '+input.slice(0,40));
}
let opaque=false;try{check('#000','#fff','#fff8')}catch{opaque=true}assert(opaque,'opaque canvas required');
el('#load-sample').click();await wait(()=>el('#input').value==='#202e50');el('[data-action="convert"]').click();
await wait(()=>!!document.querySelector('[data-color-preview]'));
assert(!el('#feedback').classList.contains('error'),'production conversion succeeds');
assert(el('#result').textContent.includes('#202e50')&&el('#result').textContent.includes('AA normal'),'converted output and threshold results');
const preview=el('[data-color-preview]');assert(getComputedStyle(preview).backgroundColor==='rgb(255, 203, 103)'&&getComputedStyle(preview).color==='rgb(32, 46, 80)','preview reflects explicit colors');
assert(getComputedStyle(preview.querySelector('p')).fontSize==='16px','preview text retains readable fixed CSS size');
assert(!document.querySelector('#extra script'),'no untrusted markup');
el('#clear').click();assert(!el('#input').value&&!el('#background').value&&!el('#canvas').value&&!document.querySelector('[data-color-preview]')&&!!document.querySelector('.output-empty'),'Clear removes all color inputs and preview');
`)
}
