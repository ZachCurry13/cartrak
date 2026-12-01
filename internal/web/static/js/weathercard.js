import { h, chip, temp, speed, pressure } from './ui.js';
import { api } from './api.js';

const clock = (ts) => new Date(ts * 1000).toLocaleTimeString([], { hour: 'numeric' });

// One hour of the strip: the time, the temperature and either the chance of rain or snow or what the sky is doing.
function hourBox(x) {
  const wet = x.popPct != null && x.popPct >= 30;
  return h('div', { class: 'stat', style: 'flex:1 1 4.5em;min-width:4.5em;text-align:center' },
    h('div', { class: 'l' }, clock(x.ts)), h('div', { class: 'v' }, temp(x.tempC)),
    h('div', { class: wet ? 'work' : 'muted', style: 'font-size:var(--t-label-s)' }, wet ? `${Math.round(x.popPct)}% ${x.snowCm > 0 ? 'snow' : 'rain'}` : x.label || ''));
}

// Home's "Weather where the car is": the next twelve hours, what the cold costs in range by the car's own trips, and a heads-up when a
// cold night is coming (warm up the car while plugged in, and tires lose pressure in the cold). Nothing when the weather lookup is off.
export function weatherCard() {
  const box = h('div');
  (async () => {
    const d = await api('/api/weather/now').catch(() => null);
    if (!d || !d.on || !d.hours || d.hours.length < 3) return;
    const now = d.hours[0];
    const kids = [h('h2', {}, 'Weather where the car is'),
      h('p', { style: 'margin:0 0 8px' }, h('b', {}, temp(now.tempC)), ` ${(now.label || '').toLowerCase()}`, h('span', { class: 'muted' }, ` · wind ${speed(now.windKph)}, gusts ${speed(now.gustKph)}`))];
    if (d.rangeLossPct != null && Math.abs(d.rangeLossPct) >= 3) {
      kids.push(h('p', { style: 'margin:0 0 8px' }, chip(d.rangeLossPct > 0 ? 'work' : 'ok', `${d.rangeLossPct > 0 ? '−' : '+'}${Math.abs(Math.round(d.rangeLossPct))}% range`),
        h('span', { class: 'muted' }, ` compared with a mild day, by your own trips at this temperature.`)));
    }
    kids.push(h('div', { style: 'display:flex;flex-wrap:wrap;gap:6px' }, ...d.hours.map(hourBox)));
    if (d.cold) {
      const when = new Date(d.cold.lowTs * 1000).toLocaleTimeString([], { hour: 'numeric' });
      kids.push(h('p', { class: 'banner', style: 'margin:8px 0 0' }, `Down to ${temp(d.cold.lowC)} around ${when}. Warm the car while it is plugged in so the battery starts warm, and check the tires: they will read about ${pressure(d.cold.tirePsi / 0.145038)} lower than now.`));
    }
    box.replaceChildren(h('section', { class: 'card' }, ...kids));
  })().catch(() => box.replaceChildren());
  return box;
}
