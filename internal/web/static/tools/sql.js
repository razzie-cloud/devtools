import {bytes, outputLimit} from '../tools.js';
import {format} from '../vendor/sql-formatter/index.js';

export const sample = {
  input: "select u.id,u.name,count(*) as total from users u join sessions s on s.user_id=u.id where s.created_at >= $1 group by u.id,u.name order by total desc;",
  dialect: 'PostgreSQL',
  indent: '2 spaces',
};

const dialects = new Map([
  ['PostgreSQL', 'postgresql'], ['MySQL', 'mysql'], ['SQLite', 'sqlite'],
  ['SQL Server', 'transactsql'], ['Standard SQL', 'sql'],
]);

export function run(fields, action = 'format') {
  const input = fields.input || '';
  if (bytes(input).length > 256 << 10) throw Error('SQL input exceeds 256 KiB.');
  if (!input.trim()) throw Error('Enter a SQL query.');
  const language = dialects.get(fields.dialect || 'PostgreSQL');
  if (!language) throw Error('Choose a supported SQL dialect.');
  if (action !== 'format') throw Error('Choose Format for SQL.');
  const indent = fields.indent || '2 spaces';
  if (!['2 spaces', '4 spaces', 'Tabs'].includes(indent)) throw Error('Choose a supported indentation.');
  let text;
  try {
    text = format(input, {
      language,
      tabWidth: indent === '4 spaces' ? 4 : 2,
      useTabs: indent === 'Tabs',
      keywordCase: 'preserve',
      dataTypeCase: 'preserve',
      functionCase: 'preserve',
    });
  } catch {
    throw Error('SQL could not be formatted. Check the dialect and query syntax; stored procedures and custom delimiters are unsupported.');
  }
  return {
    text: outputLimit(text),
    warning: 'Formatting does not validate SQL or execute it. Stored procedures and custom delimiters are unsupported.',
  };
}
