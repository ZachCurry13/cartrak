import { h, dist, isMetric } from './ui.js';
import { api } from './api.js';

// "Which tire pressure gives you the best range?" From your own trips: each trip's pressure (read before it started, as it would read
// at 68 F) against the energy it used, set against other trips at the same temperature and speed. Only pressures you have driven at can
// be compared, so it says what to try next when there is too little variety.

const KPA = 6.894757;
const unit = () => (isMetric() ? 'kPa' : 'psi');
const show = (psi) => (isMetric() ? Math.round(psi * KPA) : Math.round(psi));
const label = (b) => `${show(b.fromPsi)}–${show(b.toPsi)} ${unit()}`;
const pct = (v) => `${v > 0 ? '+' : ''}${v.toFixed(1)}%`;

function bandRow(b, best) {
  return h('div', { class: 'row', style: b.eligible ? '' : 'opacity:.6' },
    h('div', { class: 'grow' }, h('b', {}, label(b)), best ? h('span', { class: 'chip', style: 'margin-left:6px' }, 'best so far') : null,
      h('div', { class: 'muted' }, `${dist(b.km, 0)} in ${b.trips} trip${b.trips === 1 ? '' : 's'}${b.eligible ? '' : ' (too little to count)'}`)),
    b.eligible ? h('b', { class: b.relPct > 0.5 ? 'bad' : '' }, pct(b.relPct)) : h('span', { class: 'muted' }, 'more driving needed'));
}

export async function tirePressureCard() {
  const d = await api('/api/tire-pressure/range').catch(() => null);
  if (!d) return null;
  const r = d.result, body = [];
  body.push(h('p', { class: 'muted', style: 'margin:0 0 8px' }, `Pressures are what the car read before each trip, as they would read at 68°F, so a summer fill and a winter fill can be compared.${d.set ? ` Only trips on ${d.set}, the tires on the car now.` : ''}`));
  if (r.verdict === 'none') {
    body.push(h('p', {}, h('b', {}, 'Not enough variety yet. '), r.usedKm > 0
      ? `So far you have driven ${dist(r.usedKm, 0)} at ${show(r.minPsi)}–${show(r.maxPsi)} ${unit()}. `
      : 'There are not enough trips with a tire reading yet. ',
      'To find your best pressure, drive a few weeks at a different pressure (a few psi higher or lower than now, never above the maximum printed on the tire) and CarTrak compares them at the same temperatures.'));
    if (r.bands.length) body.push(h('details', { class: 'curvebox' }, h('summary', { class: 'muted' }, 'What it has so far'), ...r.bands.map((b) => bandRow(b, false))));
  } else {
    const best = r.bands[r.best], edgeLo = r.best === 0, edgeHi = r.best === r.bands.length - 1;
    body.push(h('p', { style: 'font-size:var(--t-title-m);margin:0 0 4px' }, h('b', {}, `${label(best)} uses the least energy`), ` so far: about ${Math.abs(best.relPct).toFixed(1)}% ${best.relPct <= 0 ? 'less than' : 'more than'} your average at the same temperatures.`));
    if (edgeLo || edgeHi) body.push(h('p', { class: 'banner' }, `That is the ${edgeHi ? 'highest' : 'lowest'} pressure you have tried, so something ${edgeHi ? 'higher' : 'lower'} may be better still. Try it a little at a time.`));
    if (Math.abs(r.perPsiPct) >= 0.05) body.push(h('p', {}, `Over all your driving, each extra ${isMetric() ? '7 kPa' : 'psi'} changes energy use by about ${pct(r.perPsiPct)}.`));
    body.push(h('div', {}, ...r.bands.map((b, i) => bandRow(b, i === r.best))),
      h('p', { class: 'muted' }, `Based on ${dist(r.usedKm, 0)} of driving: ${r.verdict === 'good' ? 'plenty' : 'a fair amount'}.${r.verdict === 'fair' ? ' It firms up with more miles at each pressure.' : ''}`));
  }
  body.push(h('p', { class: 'muted' }, 'Higher pressure usually rolls easier but rides harder and wears the middle of the tire sooner; lower grips and rides softer but costs range. Stay between the factory pressure and the maximum on the tire, and check them cold. Wet roads are left out; load, wind and route still add some noise.'));
  return h('section', { class: 'card' }, h('h2', {}, 'Which tire pressure gives you the best range?'), ...body);
}
