import { h, chip } from './ui.js';
import { api } from './api.js';
import { getTarget } from './charge.js';

// "Ready to go?": the charge against the target, and anything the car's health page flags (12 V battery, tires, codes), in one place.
export async function pretripCard(latest) {
  const hv = await api('/api/vehicle-health').catch(() => null);
  const line = (state, text) => h('div', { class: 'row' }, h('span', { class: 'grow' }, text),
    state === 'ok' ? h('span', { class: 'muted' }, 'OK') : chip(state === 'bad' ? 'bad' : 'work', state === 'bad' ? 'Act' : 'Check'));
  const rows = [];
  const soc = latest && latest.socPct, goal = getTarget();
  if (soc != null) rows.push(line(soc >= goal - 5 ? 'ok' : 'warn', `Charge ${Math.round(soc)}% (your target is ${goal}%)`));
  if (hv && hv.ready) {
    const flagged = [];
    for (const s of hv.report.sections) for (const r of s.rows) if (r.state === 'warn' || r.state === 'bad') flagged.push({ s, r });
    if (!flagged.length) rows.push(line('ok', 'Nothing flagged on the Health page'));
    for (const { s, r } of flagged) rows.push(line(r.state, `${s.title}: ${r.label}${r.text ? ` (${r.text})` : ''}`));
  }
  if (!rows.length) return null;
  return h('section', { class: 'card' }, h('h2', {}, 'Ready to go?'), ...rows,
    h('p', { class: 'muted' }, 'Weather and the route are not part of this check. The numbers are what the car last reported.'));
}
