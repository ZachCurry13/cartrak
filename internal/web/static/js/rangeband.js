import { h, dist, temp, tempBandLabel } from './ui.js';
import { api } from './api.js';
import { getReserve, getTarget } from './charge.js';
import { plural } from './format.js';

// How far the car goes between two battery levels (your reserve and your charging target), worked out
// from how it has really been driven. It follows the season, so it differs from the car's own guess.
const cache = { at: 0, key: '', data: null };

async function band(days) {
  const key = `${getReserve()}-${getTarget()}-${days}`;
  if (cache.key !== key || Date.now() - cache.at > 300000) {
    cache.data = await api(`/api/range-band?low=${getReserve()}&high=${getTarget()}&days=${days}`);
    Object.assign(cache, { at: Date.now(), key });
  }
  return cache.data;
}

// A line under the battery on Home, for example "20 to 80%: 140 mi".
export function bandRow() {
  const row = h('p', { style: 'margin:10px 0 0' });
  row.hidden = true;
  const show = (b) => {
    if (!b || b.bandKm == null) return;
    row.replaceChildren(h('span', { class: 'muted' }, `${b.low} to ${b.high}%: `), h('b', {}, dist(b.bandKm, 0)),
      h('span', { class: 'muted' }, b.source === 'trips' ? ` from your last ${b.days} days of driving` : " from the car's own range figure"));
    // The same stretch of battery in today's weather, when that is noticeably different.
    if (b.nowBand && b.bandKm && Math.abs(b.nowBand.bandKm - b.bandKm) / b.bandKm >= 0.05) {
      row.append(h('span', { class: 'muted', style: 'display:block' }, `At today's ${temp(b.outsideC)}: about `, h('b', {}, dist(b.nowBand.bandKm, 0))));
    }
    row.hidden = false;
  };
  show(cache.data); // the last answer while a new one is fetched, so the page does not jump
  band(30).then(show).catch(() => { /* offline or no data: the line stays as it is */ });
  return row;
}

const monthName = (m) => { const [y, mo] = m.split('-').map(Number); return new Date(y, mo - 1, 1).toLocaleDateString([], { month: 'short', year: 'numeric' }); };

// A table on the Trips page: the same stretch of battery, month by month.
export function monthsCard() {
  const box = h('section', { class: 'card' });
  box.hidden = true;
  band(30).then((b) => {
    const weather = b.byTemp || [];
    if ((!b.months || !b.months.length) && !weather.length) return;
    box.replaceChildren(h('h2', {}, 'Range by month and weather'),
      h('p', { class: 'muted' }, `How far ${b.low} to ${b.high}% of battery went each month, from your driving. Cold weather and highway speeds shorten it.`),
      ...(weather.length ? [h('p', { class: 'muted', style: 'margin-top:12px' }, 'By weather:'), ...weather.map((w) => h('div', { class: 'row' }, h('span', { class: 'grow' }, tempBandLabel(w.name), ' ', h('span', { class: 'muted' }, plural(w.trips, 'trip'))), h('b', {}, dist(w.bandKm, 0))))] : []),
      ...(b.months && b.months.length ? [h('p', { class: 'muted', style: 'margin-top:12px' }, 'By month:')] : []),
      ...(b.months || []).map((m) => h('div', { class: 'row' }, h('span', { class: 'grow' }, monthName(m.month), ' ', h('span', { class: 'muted' }, plural(m.trips, 'trip'))), h('b', {}, dist(m.bandKm, 0)))));
    box.hidden = false;
  }).catch(() => { /* leave it hidden */ });
  return box;
}
