import { h, isMetric, dist } from './ui.js';
import { api } from './api.js';
import { money } from './format.js';
import { effSpan } from './energy.js';

const KM = 1.609344;

// What driving cost for each kind of trip (work, personal, a long trip...) over the last 90 days: cost per distance and efficiency.
export async function costTypeCard() {
  const d = await api('/api/cost-by-type').catch(() => null);
  if (!d || !d.rows.length || !d.kwhPrice) return null;
  const per = isMetric() ? 'km' : 'mile';
  const rows = d.rows.map((r) => h('div', { class: 'row' },
    h('div', { class: 'grow' }, h('b', {}, r.label), h('div', { class: 'muted' }, `${r.trips} ${r.trips === 1 ? 'trip' : 'trips'} · ${dist(r.km, 0)} · `, effSpan(r.km, r.kwh))),
    h('b', {}, `${money(d.currency, r.costPerKm * (isMetric() ? 1 : KM), 3)} / ${per}`)));
  return h('section', { class: 'card' }, h('h2', {}, 'Cost by kind of trip'), ...rows,
    h('p', { class: 'muted' }, `Last ${d.days} days, battery energy at ${money(d.currency, d.kwhPrice, 3)} per kWh (what charging has cost lately). It leaves out charging losses and kinds of trip with under 10 miles.`));
}
