package app

import "testing"

func TestSQLTool(t *testing.T) {
	testToolBrowser(t, "sql", `
const result=tool.run({input:"select id,name from users where id=$1;",dialect:'PostgreSQL',indent:'2 spaces'});
assert(result.text.includes('\n'),'formatted lines');
assert(result.text.includes('$1'),'parameter remains unchanged');
assert(result.text.includes('select')&&!result.text.includes('SELECT'),'keyword case preserved');
const literals=tool.run({input:"SELECT 9007199254740993, 'árvíztűrő <script>', $$a;b$$;",dialect:'PostgreSQL'}).text;
assert(literals.includes('9007199254740993'),'large integer remains exact');
assert(literals.includes("'árvíztűrő <script>'")&&literals.includes('$$a;b$$'),'literal contents preserved');
const quote=String.fromCharCode(96);
assert(tool.run({input:'SELECT '+quote+'odd name'+quote+' FROM '+quote+'users'+quote+';',dialect:'MySQL'}).text.includes(quote+'odd name'+quote),'MySQL quoting');
assert(tool.run({input:'SELECT [odd name] FROM [users];',dialect:'SQL Server'}).text.includes('[odd name]'),'SQL Server quoting');
assert(tool.run({input:'select * from users;',dialect:'SQLite',indent:'Tabs'}).text.includes('\t'),'tab indentation');
for(const fields of [{input:''},{input:'select 1',dialect:'unknown'},{input:"select 'unfinished"},{input:'x'.repeat((256<<10)+1)}]) {
  let failed=false;try{tool.run(fields)}catch{failed=true}assert(failed,'invalid or oversized SQL rejected');
}
el('#load-sample').click();await wait(()=>el('#input').value.includes('sessions'));el('[data-action="format"]').click();
await wait(()=>el('#result').textContent.includes('sessions'));
assert(el('#result').textContent.includes('$1'),'production action preserves placeholders');
assert(!el('#feedback').classList.contains('error'),'production formatter succeeds');
el('#clear').click();assert(!el('#input').value,'clear SQL input');
`)
}
