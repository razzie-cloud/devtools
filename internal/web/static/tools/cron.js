import {bounded, outputLimit, convertTime} from '../tools.js';
import {Cron} from '../vendor/croner/croner.js';
import cronstrue from '../vendor/cronstrue/cronstrue.js';
import '../vendor/cronstrue/hu.js';

export const sample = {
 input: '0 9 * * MON-FRI',
 zone: 'Europe/Budapest',
 reference: '2026-12-09T08:00:00Z',
};

const dialect = 'Vixie-style, 5 fields; Sunday = 0 or 7; day fields use OR.';
const dst = 'Croner DST policy: fixed clock times run once in a repeated hour and at the first valid time after a gap; interval schedules repeat the folded hour and skip missing times.';
const budget = 'Preview shows at most 10 runs within 10 years. Nothing is scheduled.';
const copy = {
 en: {
  description: 'Schedule', timezone: 'Time zone', after: 'Preview after (UTC)',
  next: 'Next runs (UTC | selected time zone)', none: 'No matching run within 10 years.', or: 'OR', dialect,
 },
 hu: {
  description: 'Ütemezés', timezone: 'Időzóna', after: 'Előnézet kezdete (UTC)',
  next: 'Következő futások (UTC | kiválasztott időzóna)', none: '10 éven belül nincs egyező futási időpont.', or: 'VAGY',
  dialect: 'Vixie-jellegű, 5 mező; vasárnap = 0 vagy 7; a napmezők között VAGY kapcsolat van.',
 },
};

export function run(fields) {
 const expression = bounded(fields.input || '', 512).trim();
 const parts = expression.split(/\s+/);
 // Gate the supported dialect; Croner performs all parsing and scheduling.
 if(parts.length !== 5 || parts.slice(0, 3).some(s => !/^[\d*,/\-]+$/.test(s)) ||
    parts.slice(3).some(s => !/^[a-z\d*,/\-]+$/i.test(s)) ||
    (parts[3].match(/[a-z]+/gi) || []).some(s => !['JAN','FEB','MAR','APR','MAY','JUN','JUL','AUG','SEP','OCT','NOV','DEC'].includes(s.toUpperCase())) ||
    (parts[4].match(/[a-z]+/gi) || []).some(s => !['SUN','MON','TUE','WED','THU','FRI','SAT'].includes(s.toUpperCase()))) {
  throw Error('Use five cron fields: minute hour day-of-month month day-of-week. Supported syntax: numbers, names, *, lists, ranges and steps.');
 }
 const zone = bounded(fields.zone || '', 100).trim();
 if(!zone) throw Error('Enter an IANA time zone, such as UTC or Europe/Budapest.');
 const locale = fields._language === 'hu' ? 'hu' : 'en';
 let formatter;
 try {
  formatter = new Intl.DateTimeFormat(locale === 'hu' ? 'hu-HU' : 'en-GB', {
   timeZone: zone, year: 'numeric', month: '2-digit', day: '2-digit',
   hour: '2-digit', minute: '2-digit', second: '2-digit', timeZoneName: 'longOffset', hourCycle: 'h23',
  });
 } catch {
  throw Error('Unknown IANA time zone.');
 }
 const reference = bounded(fields.reference || '', 100).trim();
 if(reference) convertTime(reference, 'ISO 8601', 'UTC');
 const after = reference ? new Date(reference) : new Date();
 if(after.getUTCFullYear() < 1970 || after.getUTCFullYear() > 2199) {
  throw Error('Choose a preview start between 1970 and 2199.');
 }
 const end = new Date(after); end.setUTCFullYear(end.getUTCFullYear() + 10);
 let schedule;
 try {
  schedule = new Cron(expression, {
   mode: '5-part', timezone: zone, domAndDow: false, fixedTimeRule: 'single-value',
   paused: true, stopAt: end,
  });
  const dates = schedule.nextRuns(10, after);
  const labels = copy[locale];
  const describe = pattern => cronstrue.toString(pattern, {
   locale, use24HourTimeFormat: true, dayOfWeekStartIndexZero: true,
   logicalAndDayFields: false, throwExceptionOnParseError: true,
  });
  // cRonstrue's default OR description says 'and on'; make both alternatives explicit.
  const description = parts[2] !== '*' && parts[4] !== '*'
   ? describe([parts[0],parts[1],parts[2],parts[3],'*'].join(' ')) + '\n' + labels.or + '\n' + describe([parts[0],parts[1],'*',parts[3],parts[4]].join(' '))
   : describe(expression);
  const lines = dates.map(date => date.toISOString() + ' | ' + formatter.format(date));
  return {
   text: outputLimit(description + '\n\n' + labels.next + '\n' + (lines.join('\n') || labels.none)),
   rows: [[labels.timezone, zone], [labels.after, after.toISOString()], ['Dialect', labels.dialect]],
   warning: budget + ' ' + dst,
  };
 } catch(error) {
  if(error instanceof RangeError) throw Error('Cron expression exceeds the scheduling limits.');
  throw Error('Invalid or unsupported cron expression. Check field values, ranges and steps.');
 } finally {
  schedule?.stop();
 }
}
