import { h, chip, temp, dist } from './ui.js';
import { api } from './api.js';
import { ymd } from './calendarfill.js';

// the half hours from 5:00 am to 4:00 pm, as "05:00" and "5:00 am"
const LEAVES = Array.from({ length: 23 }, (_, i) => { const m = 300 + i * 30, hh = Math.floor(m / 60), mm = m % 60; return [`${String(hh).padStart(2, '0')}:${mm ? '30' : '00'}`, `${((hh - 1) % 12) + 1}:${mm ? '30' : '00'} ${hh >= 12 ? 'pm' : 'am'}`]; });
const hours = (m) => (m < 90 ? 'an hour' : `${Math.round(m / 60)} hours`);
const dayName = (d, i) => (i === 0 ? 'Today' : i === 1 ? 'Tomorrow' : d.toLocaleDateString([], { weekday: 'long', month: 'short', day: 'numeric' }));
const weatherLine = (d) => [temp(d.tempC), d.popPct >= 0 ? `${Math.round(d.popPct)}% chance of ${d.snowCm > 0 ? 'snow' : 'rain'}` : d.rainMm >= 0.3 ? 'rain' : 'dry', d.sunWm2 >= 450 ? 'sunny' : d.sunWm2 >= 150 ? 'some sun' : 'overcast'].join(' · ');

// what to go and see: sent to the place lookup as these exact words
const INTERESTS = ['state park', 'beach', 'lake', 'small town', 'zoo', 'aquarium', 'museum', 'waterfall', 'national park', 'historic site', 'amusement park'];
const cap = (t) => t.charAt(0).toUpperCase() + t.slice(1);
const keep = (k, v, d) => { try { return JSON.parse(localStorage.getItem(k)) ?? d; } catch { return d; } };
const save = (k, v) => { try { localStorage.setItem(k, JSON.stringify(v)); } catch { /* not kept */ } };

const STATUS = { CLOSED_TEMPORARILY: 'Temporarily closed', CLOSED_PERMANENTLY: 'Permanently closed' };

// What to look at before going: what else is near, whether it is open that day (Google, your key, one billed lookup) and a national park's
// alerts (National Park Service, free key). Each is asked only when tapped.
function extras(x, date) {
  const out = h('div', { style: 'margin-top:8px' });
  const q = (o) => new URLSearchParams(o).toString();
  const run = (label, path, show) => h('button', { class: 'sec', type: 'button', onclick: async (e) => {
    e.target.disabled = true; out.replaceChildren(h('p', { class: 'muted' }, 'Looking…'));
    try { out.replaceChildren(...show(await api(path))); } catch (err) { out.replaceChildren(h('p', { class: 'banner' }, err.message)); }
    e.target.disabled = false;
  } }, label);
  const near = run('What else is near?', `/api/day-trips/nearby?${q({ lat: x.lat, lon: x.lon, skip: x.kind || '' })}`, (d) => {
    const rows = d.places.map((p) => h('div', { class: 'row', style: 'padding:4px 0' }, h('span', { class: 'grow' }, p.name), h('span', { class: 'muted' }, p.kind)));
    const towns = d.towns.length ? [h('div', { class: 'muted', style: 'margin-top:6px' }, 'Small towns around'), h('p', { style: 'margin:0' }, d.towns.map((t) => t.name).join(' · '))] : [];
    return rows.length || towns.length ? [h('div', { class: 'muted' }, 'Also near here'), ...rows, ...towns] : [h('p', { class: 'muted' }, 'Nothing else known near here.')];
  });
  const open = run('Is it open?', `/api/day-trips/open?${q({ name: x.name, lat: x.lat, lon: x.lon, date })}`, (d) => {
    if (!d.found) return [h('p', { class: 'muted' }, 'Google has no place by that name near there.')];
    return [h('p', { style: 'margin:0' }, d.status && STATUS[d.status] ? chip('bad', STATUS[d.status]) : null, ' ', d.hours || 'No hours listed.', d.openNow === true ? ' Open now.' : d.openNow === false ? ' Closed now.' : ''),
      h('p', { class: 'muted', style: 'margin:2px 0 0' }, 'Hours come from Google and can be out of date, and a place that closes for the season may not say so. Check before a long drive.'),
      d.mapsLink ? h('a', { href: d.mapsLink, target: '_blank', rel: 'noopener' }, 'See it on Google Maps') : null];
  });
  const park = /national/i.test(x.kind || x.name) ? run('Park alerts', `/api/day-trips/park?${q({ name: x.name })}`, (d) => {
    if (!d.found) return [h('p', { class: 'muted' }, 'The National Park Service has no park by that name.')];
    return d.alerts.length ? d.alerts.map((a) => h('p', { style: 'margin:4px 0' }, chip(/closure|danger/i.test(a.category) ? 'bad' : 'work', a.category), ' ', h('b', {}, a.title), h('span', { class: 'muted' }, ` ${a.description}`)))
      : [h('p', { class: 'muted' }, `No current alerts for ${d.park.name}.`)];
  }) : null;
  const web = x.kind && x.kind !== 'small town' ? h('a', { class: 'btn sec', href: `https://www.google.com/search?${q({ q: `${x.name} closures advisories` })}`, target: '_blank', rel: 'noopener' }, 'Look up closures') : null;
  return h('div', {}, h('p', { class: 'seg', style: 'margin:6px 0 0' }, near, open, park, web), out);
}

// "How the estimates did": for each planned trip whose day is over, what was estimated and what that day's driving used of the battery.
function resultsBox() {
  const box = h('div');
  const refresh = async () => {
    const rows = await api('/api/day-trips/results').catch(() => []);
    if (!rows.length) { box.replaceChildren(); return; }
    box.replaceChildren(h('div', { class: 'card', style: 'margin:12px 0' }, h('h2', {}, 'How the estimates did'),
      ...rows.slice(0, 6).map((p) => h('div', { class: 'row', style: 'padding:6px 0;flex-wrap:wrap' },
        h('div', { class: 'grow', style: 'flex-basis:12em' }, h('b', {}, p.name), h('div', { class: 'muted' }, p.date)),
        h('span', {}, p.actualPct == null ? `estimated ${Math.round(p.estPct)}%, no driving recorded that day` : `estimated ${Math.round(p.estPct)}%, the day used ${Math.round(p.actualPct)}%`))),
      h('p', { class: 'muted', style: 'margin:6px 0 0' }, 'The day used is all of that day\'s driving, not only the outing, so a busy day reads higher. If the estimate is often short, raise the buffer.')));
  };
  box.refresh = refresh;
  refresh();
  return box;
}

function bufferValue() { try { return Number(localStorage.getItem('cartrak.dtBuffer')) || 15; } catch { return 15; } }

// The route planner's "Day trips" tab: places up to three hours away that suit the weather on a day, with the charge the round trip needs.
// use(idea, date, buffer, leave, roads) fills the planner with the one picked.
export function dayTripsCard(use) {
  const days = Array.from({ length: 8 }, (_, i) => new Date(Date.now() + i * 86400000));
  const sat = days.findIndex((d) => d.getDay() === 6);
  const first = new Date().getDay() === 0 ? 1 : Math.max(0, sat);
  const day = h('select', { id: 'dt-day', 'aria-label': 'Day' }, ...days.map((d, i) => h('option', { value: ymd(d), selected: i === first }, dayName(d, i))));
  const mode = h('select', { id: 'dt-mode', 'aria-label': 'Kind of trip' },
    h('option', { value: 'one' }, 'One charge: there and back'), h('option', { value: 'long' }, 'Longer: charge at the far end'));
  const leave = h('select', { id: 'dt-leave', 'aria-label': 'Leaving at' }, ...LEAVES.map(([v, t]) => h('option', { value: v, selected: v === '09:00' }, t)));
  api('/api/day-trips/options').then((o) => { if (o && o.leave) leave.value = o.leave; }).catch(() => null); // the usual time from More, Settings
  const reach = h('select', { id: 'dt-reach', 'aria-label': 'Furthest to go' }, ...[[1, 'up to 1 hour each way'], [2, 'up to 2 hours each way'], [3, 'up to 3 hours each way']].map(([v, t]) => h('option', { value: v, selected: v === 3 }, t)));
  const buffer = h('input', { id: 'dt-buf', type: 'number', min: 5, max: 35, step: 1, value: bufferValue(), style: 'width:5em', inputmode: 'numeric' });
  const roads = h('select', { id: 'dt-roads', 'aria-label': 'Kind of road' }, ...[['mixed', 'Usual mix of roads'], ['highway', 'Mostly highways'], ['back', 'Back roads']].map(([v, t]) => h('option', { value: v, selected: v === keep('cartrak.dtRoads', 'mixed') }, t)));
  const picked = new Set(keep('cartrak.dtInterests', []));
  const boxes = INTERESTS.map((k) => h('button', { type: 'button', class: `chipbtn${picked.has(k) ? ' on' : ''}`, id: `dt-i-${k.replace(' ', '-')}`, 'aria-pressed': String(picked.has(k)),
    onclick: (e) => { if (picked.has(k)) picked.delete(k); else picked.add(k); e.currentTarget.classList.toggle('on', picked.has(k)); e.currentTarget.setAttribute('aria-pressed', String(picked.has(k))); } }, cap(k)));
  const msg = h('p', { class: 'muted', role: 'status' }), out = h('div'), results = resultsBox();

  async function find() {
    try { localStorage.setItem('cartrak.dtBuffer', String(buffer.value)); } catch { /* not kept */ }
    save('cartrak.dtRoads', roads.value); save('cartrak.dtInterests', [...picked]);
    msg.textContent = 'Checking the forecast around Home and looking for places. The first time can take a minute: what it finds is kept for six months.'; out.replaceChildren();
    try {
      const r = await api(`/api/day-trips?date=${day.value}&mode=${mode.value}&hours=${reach.value}&leave=${leave.value}&roads=${roads.value}&interests=${encodeURIComponent([...picked].join(','))}&buffer=${encodeURIComponent(buffer.value)}`);
      msg.textContent = '';
      const homeWx = h('p', { class: 'muted' }, `${r.home.name === 'Here' ? 'Here' : 'Home'} that day: ${weatherLine(r.home.day)}.`);
      const notes = r.notes.map((n) => h('p', { class: 'banner' }, n));
      const getTowns = r.needs === 'towns' ? h('p', {}, h('button', { class: 'sec', type: 'button', onclick: async (e) => {
        e.currentTarget.disabled = true; msg.textContent = 'Downloading the small-town list (about 14 MB)…';
        try { await api('/api/data-updates/towns/update', { method: 'POST' }); await find(); } catch (err) { msg.textContent = err.message; e.currentTarget.disabled = false; }
      } }, 'Download the small-town list')) : null;
      if (!r.ideas.length) { out.replaceChildren(homeWx, ...notes, getTowns, r.needs ? null : h('p', {}, mode.value === 'one' ? 'Nothing within that reach fits one charge with your buffer, and looks fine for the weather, that day. Try a shorter reach, a smaller buffer, another day, or Longer.' : 'No place with a charger at the far end looks good that day.')); return; }
      // Five at first, best first; Show more brings the next five from the same answer, and Not this one drops a card and brings the next.
      const cardFor = (x) => { const c = h('div', { class: 'card', style: 'margin:8px 0' },
        h('div', { class: 'row', style: 'border:0;padding:0' }, h('div', { class: 'grow' }, h('b', {}, x.name), x.kind && !x.name.toLowerCase().includes(x.kind) ? ` ${x.kind}` : '', h('div', { class: 'muted' }, `${hours(x.driveMin)} ${x.toward}`)), chip(x.score >= 80 ? "ok" : "work", `${Math.round(x.score)}/100`)),
        h('p', { style: 'margin:6px 0' }, weatherLine(x.day)),
        x.backupCharger ? h('p', { class: 'muted', style: 'margin:0 0 6px' }, `Plan B if the range falls short: ${x.backupCharger}, ${dist(x.backupChargerKm)} from there.`) : null,
        x.oneCharge
          ? h('p', { style: 'margin:0 0 6px' }, h('b', {}, `Charge to ${Math.round(x.chargeTo)}%`), h('span', { class: 'muted' }, ` the evening before: the round trip uses about ${Math.round(x.roundTripPct)}%, leaving about ${Math.round(r.buffer)}% (estimate).`))
          : h('p', { style: 'margin:0 0 6px' }, h('b', {}, `Charge at ${x.chargeAt}`), h('span', { class: 'muted' }, ` for about ${Math.round(x.chargeMin)} min on the way home. The round trip is about ${Math.round(x.roundTripPct)}% of the battery.`)),
        h('p', { class: 'seg', style: 'margin:0' }, h('button', { class: 'sec', type: 'button', onclick: () => {
          api('/api/day-trips/planned', { method: 'POST', body: { date: r.date, name: x.name, roundTripPct: x.roundTripPct, chargeTo: x.chargeTo } }).then(() => results.refresh()).catch(() => null); // kept, to be set against what the day used
          use(x, r.date, r.buffer, r.leave, r.roads);
        } }, 'Plan this trip'),
          h('button', { class: 'text', type: 'button', onclick: () => { c.remove(); reveal(1); } }, 'Not this one')), extras(x, r.date)); return c; };
      const cards = r.ideas.map(cardFor), list = h('div');
      let shown = 0;
      const more = h('button', { class: 'sec', type: 'button', onclick: () => reveal(5) }, 'Show more');
      function reveal(n) {
        for (; n > 0 && shown < cards.length; n--) list.append(cards[shown++]);
        more.hidden = shown >= cards.length;
        more.textContent = `Show more (${cards.length - shown} more)`;
      }
      reveal(5);
      out.replaceChildren(homeWx, ...notes, getTowns, list, h('p', {}, more));
    } catch (e) { msg.textContent = e.message; }
  }
  // "What can we do today?": today, leaving from the next half hour (trips always start from where the car is)
  function today() {
    day.value = ymd(new Date());
    const now = new Date(), m = Math.min(16 * 60, Math.max(300, Math.ceil((now.getHours() * 60 + now.getMinutes() + 1) / 30) * 30));
    leave.value = `${String(Math.floor(m / 60)).padStart(2, '0')}:${m % 60 ? '30' : '00'}`;
    find();
  }
  const row = (label, el) => h('div', {}, h('label', { for: el.id }, label), el);
  return h('div', {}, h('p', { class: 'muted' }, 'Somewhere to go for the day, from wherever the car is now (home, a trip away, an errand), whatever the weather: places up to three hours away that look fine on the day (cloudy is fine; rain, snow, storms, and heat or cold are left out), the best first, with the charge to leave with. Distances and energy are estimates until you plan the trip. Back roads reach less far in an hour.'),
    h('p', {}, h('button', { class: 'sec', type: 'button', onclick: today }, 'What can we do today?'), h('span', { class: 'muted' }, ' From where the car is now, leaving from the next half hour.')),
    row('Day', day), row('Leaving at', leave), row('Roads', roads), row('Trip', mode), row('Reach', reach), row('Buffer (%)', buffer), h('div', { style: 'margin:6px 0' }, h('div', { class: 'muted' }, 'Go to (none picked: a park, beach or lake)'), h('div', { class: 'tags' }, ...boxes)), h('p', {}, h('button', { onclick: find }, 'Find day trips')), msg, out, results);
}
