package app

import (
	"github.com/razzie-cloud/devtools/tests/browser"
	"testing"
)

func TestToolCron(t *testing.T) {
	testToolBrowser(t, "cron", `const messages=`+string(browser.Read("internal/web/static/hu.json"))+`;

 const preview=(input,reference='2026-01-01T00:00:00Z',zone='UTC',extra={})=>tool.run({input,reference,zone,...extra});
 const first=preview('*/15 * * * *');
 assert(first.text.includes('Every 15 minutes'),'human explanation');
 assert(first.text.includes('2026-01-01T00:15:00.000Z'),'strictly after reference');
 assert((first.text.match(/\.000Z \|/g)||[]).length===10,'ten executions');
 const or=preview('0 9 1 * MON','2026-01-01T08:00:00Z');
 assert(or.text.includes('2026-01-01T09:00:00.000Z')&&or.text.includes('2026-01-05T09:00:00.000Z'),'day fields use OR');
 assert(or.text.toLowerCase().includes('or'),'description agrees with OR semantics');
 assert(preview('0 9 * * 7').text===preview('0 9 * * SUN').text,'Sunday alias');
 const gap=preview('30 2 * * *','2026-03-29T00:00:00Z','Europe/Budapest');
 assert(gap.text.includes('2026-03-29T01:00:00.000Z'),'fixed-time DST gap runs at first valid instant');
 const fold=preview('30 2 * * *','2026-10-24T23:00:00Z','Europe/Budapest');
 assert(fold.text.includes('2026-10-25T00:30:00.000Z')&&!fold.text.includes('2026-10-25T01:30:00.000Z'),'fixed-time fold runs once');
 const interval=preview('*/30 2 * * *','2026-10-24T23:00:00Z','Europe/Budapest');
 for(const iso of ['2026-10-25T00:00:00.000Z','2026-10-25T00:30:00.000Z','2026-10-25T01:00:00.000Z','2026-10-25T01:30:00.000Z'])assert(interval.text.includes(iso),'interval DST fold '+iso);
 assert(preview('0 9 * * MON-FRI','2026-12-09T08:00:00Z','Europe/Budapest',{_language:'hu',_messages:messages}).text.includes('Következő futások'),'Hungarian output');
 for(const input of ['', '* * * *', '* * * * * *', '0 0 L * *', '0 0 * * MON#2', '@daily', '99 * * * *', '*/0 * * * *', 'x'.repeat(513)]){
  let failed=false;try{preview(input)}catch{failed=true}assert(failed,'reject invalid or unsupported '+input);
 }
 for(const [zone,reference]of [['No/SuchZone','2026-01-01T00:00:00Z'],['','2026-01-01T00:00:00Z'],['UTC','2026-02-30T00:00:00Z'],['UTC','2026-01-01T00:00:00'],['UTC','2200-01-01T00:00:00Z']]){
  let failed=false;try{preview('* * * * *',reference,zone)}catch{failed=true}assert(failed,'reject ambiguous timezone/reference');
 }
 assert(preview('0 0 31 FEB *').text.includes('No matching run within 10 years.'),'impossible calendar is bounded');
 el('#input').value='*/15 * * * *';el('#zone').value='UTC';el('#reference').value='2026-01-01T00:00:00Z';
 el('[data-action="preview"]').click();
 await wait(()=>el('#result').textContent.includes('2026-01-01T00:15:00.000Z'));
 assert(!el('#feedback').classList.contains('error'),'production worker action');
 el('#clear').click();assert(!el('#input').value&&!el('#result').textContent.includes('2026-01-01'),'clear discards preview');
 `)
}
