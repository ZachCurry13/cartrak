import { h, dist } from './ui.js';
import { api } from './api.js';
import { money, plural } from './format.js';
import { effSpan } from './energy.js';
import { perDistance } from './savingscard.js';

// What driving cost for each kind of trip (work, personal, a long trip...) over the last 90 days: cost per distance and efficiency.
export async function costTypeCard() {
  const d = await api('/api/cost-by-type').catch(() => null);
  if (!d || !d.rows.length || !d.kwhPrice) return null;
  const rows = d.rows.map((r) => h('div', { class: 'row' },
    h('div', { class: 'grow' }, h('b', {}, r.label), h('div', { class: 'muted' }, `${plural(r.trips, 'trip')} · ${dist(r.km, 0)} · `, effSpan(r.km, r.kwh))),
    h('b', {}, perDistance(d.currency, r.costPerKm))));
  return h('section', { class: 'card' }, h('h2', {}, 'Cost by kind of trip'), ...rows,
    h('p', { class: 'muted' }, `Last ${d.days} days, battery energy at ${money(d.currency, d.kwhPrice, 3)} per kWh: what charging has cost lately, with what is lost on the way into the battery. Kinds of trip with under ${dist(16, 0)} are left out. For other dates, see the totals on Trips.`));
}
