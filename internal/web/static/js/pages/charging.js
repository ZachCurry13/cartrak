import { savingsCard, perDistance } from '../savingscard.js';
import { h, emptyState, num, dist } from '../ui.js';
import { sessionCard } from '../chargesession.js';
import { withDayBreaks } from '../tripdays.js';
import { coachCard } from '../coachcard.js';
import { api } from '../api.js';
import { forecastCard } from '../chargeforecast.js';
import { chargeNow } from '../chargenow.js';
import { chargersCompared, recordsCard } from '../curve.js';
import { nearCarCard } from '../livechargers.js';
import { PAGE, olderButton } from '../older.js';
import { money } from '../format.js';

const monthName = (m) => { const [y, mo] = m.split('-').map(Number); return new Date(y, mo - 1, 1).toLocaleDateString([], { month: 'short', year: 'numeric' }); };

function summaryCard(sum) {
  const cur = sum.currency;
  const first = sum.months[0];
  const rows = sum.months.map((m) => h('div', { class: 'row' },
    h('span', { class: 'grow' }, monthName(m.month), ' ', h('span', { class: 'muted' }, `${m.sessions} session${m.sessions === 1 ? '' : 's'} · ${num(m.kwh, 0, ' kWh')}${m.km > 0 ? ` · ${dist(m.km, 0)} driven` : ''}`)),
    h('span', {}, m.priced ? h('b', {}, money(cur, m.cost)) : '—', m.costPerKm != null ? h('div', { class: 'muted' }, perDistance(cur, m.costPerKm)) : null)));
  return h('section', { class: 'card' }, h('h2', {}, 'Charging cost'),
    sum.priceSet ? null : h('p', { class: 'banner notice' }, 'Add your price per kWh under ', h('a', { href: '#/charging-settings' }, 'Charging settings'), ' to see what charging costs.'),
    sum.thisMonth ? h('p', {}, 'This month so far ', h('b', {}, money(cur, sum.thisMonth.cost)), sum.thisMonth.projected != null ? h('span', { class: 'muted' }, ` · on pace for about ${money(cur, sum.thisMonth.projected)}`) : null) : null,
    first ? h('p', { class: 'muted' }, `By month, from the energy that went into the battery. On a slow charger the cost includes what is lost as heat: ${Math.round((1 - sum.efficiency.value) * 100)}% ${sum.efficiency.source === 'measured' ? `(measured from ${sum.efficiency.samples} sessions where you entered the charger's number)` : sum.efficiency.samples ? `(your setting; ${sum.efficiency.samples} of the 3 sessions needed to measure it have the charger's number)` : "(your setting; enter the charger's kWh on a few sessions below to measure it)"}.`) : null,
    ...rows);
}

export default async function charging(root, _a, session) {
  const admin = session.me.role === 'admin';
  const box = h('div');
  const now = chargeNow();
  const calc = forecastCard();
  const RECENT = 3; // the last few sessions come first; the rest are one tap away, not a long scroll
  root.append(h('div', { class: 'page-title' }, h('h2', {}, 'Charging')), h('nav', { class: 'linkrow', 'aria-label': 'More about charging' }, h('a', { href: '#/charging-settings' }, 'Charging settings'), h('a', { href: '#/stats' }, 'Statistics'), h('a', { href: '#/history' }, 'History'), h('a', { href: '#/plan' }, 'Plan a trip'), admin ? h('a', { href: '#/charge-log' }, 'Import a log') : null), now.el, box);
  async function load() {
    const [cs, sum, savings, tips, latest] = await Promise.all([api('/api/charges'), api('/api/charges/summary'), savingsCard(admin), coachCard(), api('/api/latest?summary=1').catch(() => null)]);
    const near = nearCarCard(latest);
    if (!cs.length) return box.replaceChildren(...[near, calc].filter(Boolean), emptyState('No charging sessions yet', 'Sessions appear on their own after the car charges. Set your electricity price to see what each one costs.', admin ? '#/charging-settings' : null, 'Open Charging settings'));
    const rows = (list) => withDayBreaks(list, (c) => sessionCard(c, sum.currency, admin, load), 'charge');
    const list = h('div', { class: 'cols' }, ...rows(cs.slice(0, RECENT)));
    let shown = cs, more = cs.length >= PAGE;
    const foot = h('p'), speeds = h('div');
    const paint = () => { list.replaceChildren(...rows(shown)); foot.replaceChildren(more ? olderButton('sessions', shown, older) : ''); };
    const older = async (before) => { const next = await api(`/api/charges?to=${before}`); more = next.length >= PAGE; shown = shown.concat(next); paint(); };
    if (cs.length > RECENT) foot.append(h('button', { class: 'outline', type: 'button', onclick: paint }, `Show ${more ? 'the last' : 'all'} ${cs.length} sessions`));
    const speed = (ss) => speeds.replaceChildren(...[recordsCard(ss, more), chargersCompared(ss)].filter(Boolean));
    speed(cs);
    if (more) api('/api/charges?fast=1').then((f) => speed(cs.concat(f.filter((c) => c.startTs < cs[cs.length - 1].startTs)))).catch(() => {}); // the fast chargers from before those
    box.replaceChildren(...[h('h3', {}, 'Recent charging'), list, foot, near, calc, summaryCard(sum), tips, savings, speeds, h('p', {}, h('a', { class: 'btn sec', href: '/api/export/charging.csv' }, 'Export CSV'))].filter(Boolean));
  }
  await load();
  return { cleanup: now.stop };
}
