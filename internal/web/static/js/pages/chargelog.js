import { h, when } from '../ui.js';
import { api, AuthError } from '../api.js';
import { currentCar, withCar } from '../car.js';
import { money, plural } from '../format.js';
import { ymd } from '../calendarfill.js';

const WHY = { same: 'already entered', kept: 'a different price is already entered', noprice: 'no price, skipped', nomatch: 'no matching charge, skipped' };

// Import a charging log: download the sheet of the charges CarTrak recorded, type the prices, upload it, look, save.
export default async function chargelog(root, _a, session) {
  if (session.me.role !== 'admin') return root.append(h('p', { class: 'muted' }, 'Only an admin can import prices.'));
  const past = new Date(); past.setDate(past.getDate() - 30);
  const from = h('input', { type: 'date', id: 'lf', value: ymd(past) }), to = h('input', { type: 'date', id: 'lt', value: ymd(new Date()) });
  const link = h('a', { class: 'btn sec', download: '' }, 'Download template');
  const aim = () => { link.href = withCar(`/api/charges/log.xlsx?from=${from.value}&to=${to.value}`); };
  from.addEventListener('change', aim); to.addEventListener('change', aim); aim();
  const file = h('input', { type: 'file', id: 'lx', accept: '.xlsx' });
  const replace = h('input', { type: 'checkbox', class: 'check', id: 'lr' });
  const msg = h('p', { class: 'muted', role: 'status' });
  const out = h('div');

  async function send(apply) {
    const headers = { 'X-Requested-With': 'cartrak', 'Content-Type': 'application/octet-stream' };
    if (currentCar()) headers['X-Car'] = String(currentCar());
    const r = await fetch(`/api/charges/log?replace=${replace.checked ? 1 : 0}${apply ? '&apply=1' : ''}`, { method: 'POST', credentials: 'same-origin', headers, body: file.files[0] });
    if (r.status === 401) throw new AuthError('You are signed out. Reload the page to sign in again.');
    const j = await r.json().catch(() => ({}));
    if (!r.ok) throw new Error(j.error || `HTTP ${r.status}`);
    return j;
  }
  function show(d) {
    const n = d.rows.filter((x) => x.status === 'new' || x.status === 'replace').length;
    const row = (x) => h('div', { class: 'row' },
      h('span', { class: 'grow', style: 'flex-basis:12em;min-width:0;overflow-wrap:anywhere' }, x.ts ? when(x.ts, x.tz) : `Row ${x.line}`, x.place ? h('div', { class: 'muted' }, x.place) : null),
      x.status === 'new' || x.status === 'replace'
        ? h('span', {}, h('b', {}, money(d.currency, x.price)), h('div', { class: 'muted' }, x.status === 'replace' ? `replaces ${money(d.currency, x.old)}` : x.estimated ? 'from the rate' : 'new'))
        : h('span', { class: 'muted' }, x.issue || WHY[x.status]));
    const save = h('button', { type: 'button', disabled: !n, onclick: async () => {
      save.disabled = true;
      try { const done = await send(true); out.replaceChildren(); msg.textContent = `Saved ${plural(done.applied, 'price')}.`; } catch (e) { msg.textContent = e.message; save.disabled = false; }
    } }, n ? `Save ${plural(n, 'price')}` : 'Nothing to save');
    out.replaceChildren(h('section', { class: 'card' }, h('h2', {}, 'What would change'), ...(d.rows.length ? d.rows.map(row) : [h('p', { class: 'muted' }, 'The file has no rows.')]), h('p', {}, save)));
  }
  async function preview() {
    if (!file.files[0]) return;
    msg.textContent = 'Reading the file…';
    out.replaceChildren();
    try { show(await send(false)); msg.textContent = ''; } catch (e) { msg.textContent = e.message; }
  }
  file.addEventListener('change', preview);
  replace.addEventListener('change', preview);

  root.append(h('div', { class: 'page-title' }, h('h2', {}, 'Import a charging log')),
    h('section', { class: 'card' }, h('h2', {}, '1. Get the template'), h('p', { class: 'muted' }, 'It lists the charges CarTrak recorded on these days. Type what each one cost in the yellow columns.'),
      h('label', { for: 'lf' }, 'From'), from, h('label', { for: 'lt' }, 'To'), to, h('p', {}, link)),
    h('section', { class: 'card' }, h('h2', {}, '2. Upload it'), h('p', { class: 'muted' }, 'You see what would change before anything is saved. A sheet of your own works too, with Date, Arrival time and Price paid ($) columns.'),
      h('label', { for: 'lx' }, 'Spreadsheet (.xlsx)'), file, h('p', {}, h('label', { for: 'lr', class: 'row' }, replace, h('span', { class: 'grow' }, 'Replace prices already entered'))), msg),
    out);
}
