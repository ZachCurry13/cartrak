import { h, chip, num, pct, ago } from './ui.js';
import { api } from './api.js';
import { chargeEtaBox } from './chargecard.js';
import { chargeWord, isCharging, isPlugged } from './chargestate.js';

// "Right now" at the top of the Charging page: whether the car is plugged in, whether it is taking charge, and how
// fast, with the time to a target when it is. It refreshes on its own while the page is open.
export function chargeNow() {
  const el = h('section', { class: 'card' }, h('h2', {}, 'Right now'), h('p', { class: 'muted' }, 'Checking the car…'));
  let timer = 0, drawn = false;
  const say = (text) => { if (!drawn) el.replaceChildren(h('h2', {}, 'Right now'), h('p', { class: 'muted' }, text)); }; // never "Checking…" for ever
  async function load() {
    let x;
    try { x = await api('/api/latest?summary=1'); } catch (e) { say('Could not check the car right now.'); return; }
    if (!x) { say('No readings yet. Data appears after the first successful sync.'); return; }
    drawn = true;
    const plugged = isPlugged(x), taking = isCharging(x);
    el.replaceChildren(...[
      h('h2', {}, 'Right now'),
      h('p', { class: 'tags' }, chip(taking ? 'ok' : 'work', chargeWord(x)), chip(plugged ? 'ok' : 'work', plugged ? 'Plugged in' : 'Not plugged in')),
      x.ts ? h('p', { class: 'muted' }, `Reading from ${ago(x.ts)}`) : null,
      h('div', { class: 'grid' },
        h('div', { class: 'stat' }, h('div', { class: 'v' }, pct(x.socPct)), h('div', { class: 'l' }, 'Battery')),
        taking && x.chargeKw != null ? h('div', { class: 'stat' }, h('div', { class: 'v' }, num(x.chargeKw, 1, ' kW')), h('div', { class: 'l' }, 'Power')) : null,
        x.energyKwh != null ? h('div', { class: 'stat' }, h('div', { class: 'v' }, num(x.energyKwh, 1, ' kWh')), h('div', { class: 'l' }, 'Energy left')) : null,
        taking && x.chargerKwh > 0 ? h('div', { class: 'stat' }, h('div', { class: 'v' }, num(x.chargerKwh, 1, ' kWh')), h('div', { class: 'l' }, 'Added (by the car)')) : null),
      taking ? chargeEtaBox(x, x.timeToFullMin) : null,
    ].filter(Boolean));
  }
  load();
  timer = setInterval(load, 30000);
  return { el, stop: () => clearInterval(timer) };
}
