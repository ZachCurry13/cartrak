import { h } from './ui.js';
import { api } from './api.js';

const LABEL = { '': 'Ordinary road', snow: 'Snow or ice on the road', rough: 'Gravel or dirt road' };

// "What road was this?" on a trip: tag a drive on snow or ice, or on gravel or dirt, and CarTrak measures what that costs this car
// from the tagged trips and uses it in the route planner. Other people see the tag, only the admin changes it.
export function roadTagBox(id, admin) {
  const box = h('div', { style: 'margin:6px 0 0' });
  async function draw() {
    const d = await api(`/api/trips/${id}/surface`).catch(() => null);
    if (!d || (!admin && !d.tag)) { box.replaceChildren(); return; }
    const fact = d.tag && d[d.tag];
    const note = h('p', { class: 'muted', style: 'margin:4px 0 0', role: 'status' },
      !d.tag ? (admin ? 'Tag trips on snow, ice, gravel or dirt: CarTrak measures what each costs and uses it when planning.' : '')
        : fact && fact.learned ? `Your ${d.tag === 'snow' ? 'snowy' : 'rough'} trips use about ${Math.round(fact.effectPct)}% more energy (${fact.trips} trips).`
          : `${fact ? fact.trips : 1} tagged so far. After 3 trips CarTrak measures what this road costs your car.`);
    const sel = h('select', { 'aria-label': 'The road this trip was on', disabled: !admin, onchange: async () => {
      sel.disabled = true;
      try { await api(`/api/trips/${id}/surface`, { method: 'PUT', body: { tag: sel.value } }); await draw(); } catch (e) { note.textContent = e.message; sel.disabled = false; }
    } }, ...Object.entries(LABEL).map(([v, t]) => h('option', { value: v, selected: (d.tag || '') === v }, t)));
    box.replaceChildren(sel, note);
  }
  draw();
  return box;
}
