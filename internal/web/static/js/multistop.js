import { h, chip, dist, speed, temp, num, tempBandLabel } from './ui.js';
import { api } from './api.js';
import { routeUrls } from './maplinks.js';
import { dayTripsCard } from './daytrips.js';
import { linkActions } from './copylink.js';
import { routeSummary } from './routesummary.js';
import { matchDetail } from './placematch.js';
import { hmMin as hm, plural } from './format.js';
import { pasteListCard } from './companylist.js';
import { tripChainCard } from './tripchain.js';
import { savedRoutes } from './savedroutes.js';
import { calendarButtons } from './calendarfill.js';
import { routeWarnings } from './wxalerts.js';
import { liveCheck } from './livechargers.js';
import { stopTimeEditor, stopTimeText, atTs, defaultStay, keepDefaultStay } from './stoptime.js';

const kmBetween = (a, b, c, d) => { const r = (x) => (x * Math.PI) / 180, dl = r(d - b), dp = r(c - a), q = Math.sin(dp / 2) ** 2 + Math.cos(r(a)) * Math.cos(r(c)) * Math.sin(dl / 2) ** 2; return 12742 * Math.asin(Math.sqrt(q)); };
const MAX = 11; // the start and up to ten destinations
const clock = (ts) => new Date(ts * 1000).toLocaleString([], { weekday: 'short', hour: 'numeric', minute: '2-digit' });
const localInput = (d) => new Date(d.getTime() - d.getTimezoneOffset() * 60000).toISOString().slice(0, 16);

// A route with up to ten destinations: where the battery will be at each stop, the forecast on each leg and how your car
// usually drives in that weather, and where a charge is needed. `get()` gives the starting charge, reserve, target and charging power.
export async function multiStopCard(get, latest, startTab) {
  const named = (await api('/api/named-places').catch(() => [])) || [];
  const stops = [{ name: '', label: '', lat: null, lon: null }, { name: '', label: '', lat: null, lon: null }];
  if (latest && latest.lat != null && latest.lon != null) {
    // Where the car is, by the name of the place it is at (Home, a friend's house) when it is at one of the saved places
    const at = named.find((p) => kmBetween(p.lat, p.lon, latest.lat, latest.lon) * 1000 <= Math.max(p.radiusM || 150, 100));
    Object.assign(stops[0], { name: at ? at.name : 'Where the car is', label: at ? `${at.name} (where the car is)` : 'Where the car is', lat: latest.lat, lon: latest.lon });
  }
  // "Return to the start" goes back to where the route began, which is where the car is when it is planned: from a work stop that is not
  // Home. When a place named Home exists and the start is somewhere else, offer to end at Home instead.
  const homePlace = named.find((p) => p.name.trim().toLowerCase() === 'home');
  const homeBack = h('input', { type: 'checkbox', id: 'ms-homeback', checked: true });
  const homeTick = h('div', { hidden: true }); // a wrapper: hidden does not beat the label's own display
  const when = h('input', { type: 'datetime-local', id: 'ms-when', value: localInput(new Date()), 'aria-label': 'Leaving at' });
  const list = h('div'), out = h('div'), msg = h('p', { class: 'muted', role: 'status' });
  const best = h('input', { type: 'checkbox', id: 'ms-best', checked: true });
  const back = h('input', { type: 'checkbox', id: 'ms-back', checked: true });
  const last = h('input', { type: 'checkbox', id: 'ms-last' });
  const backRoads = h('input', { type: 'checkbox', id: 'ms-back-roads' }); // Google Maps is asked to avoid highways
  const elsewhere = h('input', { type: 'checkbox', id: 'ms-elsewhere' }); // the start is not where the car is when the link is tapped
  const stayAll = h('input', { type: 'number', id: 'ms-stay', min: 0, max: 600, step: 5, value: defaultStay(), style: 'width:6em', onchange: () => keepDefaultStay(Math.max(0, Math.min(600, Number(stayAll.value) || 0))) });
  const tick = (box, id, text) => h('label', { for: id, style: 'display:flex;gap:8px;align-items:center;margin:4px 0;min-height:44px' }, box, text);

  // What a search found for a stop, and how to search for it, kept by stop: choosing a match for one stop draws the list again, and that must
  // not clear what was typed or found for the others.
  const results = new WeakMap(), finders = new WeakMap();

  const rowFor = (s, i) => {
    const q = h('input', { value: s.label, placeholder: i === 0 ? 'Starting point' : 'Business or address', maxlength: 200, 'aria-label': i === 0 ? 'Start' : `Stop ${i}` });
    const found = results.get(s) || h('div', { role: 'status' });
    results.set(s, found);
    const set = (name, label, lat, lon) => { Object.assign(s, { name, label, lat, lon }); found.replaceChildren(); draw(); };
    const find = async () => {
      found.replaceChildren(h('p', { class: 'muted' }, 'Searching...'));
      const asked = s.label, stale = () => s.label !== asked || s.lat != null; // changed or chosen since: this answer is for the old text
      try {
        const r = await api(`/api/named-places/search?q=${encodeURIComponent(q.value.trim())}`);
        if (stale()) return;
        found.replaceChildren(...(r.length ? r.map((m) => h('button', { class: 'sec', style: 'display:block;width:100%;text-align:left;margin:4px 0;white-space:normal', onclick: () => set(m.name, m.address && m.address !== m.name ? `${m.name}, ${m.address}` : m.name, m.lat, m.lon) },
          h('b', {}, m.name), h('div', { class: 'muted' }, matchDetail(m))))
          : [h('p', { class: 'muted' }, 'Not found. Add the town, or type the address.')]));
      } catch (e) { if (!stale()) found.replaceChildren(h('p', { class: 'muted' }, e.message)); }
    };
    q.addEventListener('keydown', (e) => { if (e.key === 'Enter') find(); });
    finders.set(s, find);
    q.addEventListener('input', () => { s.lat = s.lon = null; s.label = q.value; found.replaceChildren(); }); // what was found belonged to the old text
    const pick = named.length ? h('select', { 'aria-label': 'Or one of your places', onchange: (e) => { const p = named.find((x) => String(x.id) === e.target.value); if (p) set(p.name, p.name, p.lat, p.lon); e.target.value = ''; } },
      h('option', { value: '' }, 'or one of your places'), ...named.map((p) => h('option', { value: String(p.id) }, p.name))) : null;
    const move = (d) => () => { const j = i + d; if (j >= 0 && j < stops.length) { [stops[i], stops[j]] = [stops[j], stops[i]]; draw(); } };
    const icon = (label, text, onclick, disabled) => h('button', { class: 'sec', 'aria-label': label, disabled, onclick, style: 'flex:0 0 44px;min-width:44px;padding:0' }, text);
    const line = 'gap:6px;align-items:center;flex-wrap:nowrap;margin-top:6px';
    const mark = h('b', { style: 'flex:0 0 1.4em;text-align:center' }, i === 0 ? 'A' : String(i));
    // only the buttons that do something: the start stays first, and the first stop cannot move above it
    const tools = [i > 1 ? icon('Move up', '↑', move(-1)) : null, i > 0 && i < stops.length - 1 ? icon('Move down', '↓', move(1)) : null, i > 0 && stops.length > 2 ? icon('Remove this stop', '✕', () => { stops.splice(i, 1); draw(); }) : null].filter(Boolean);
    if (s.lat != null) { // a chosen stop: its name and a way to change it, not a search box that would look the name up again
      // the name, and under it the address if there is one (not the name again); the buttons on their own line so the name has the width
      const title = s.name || s.label;
      const sub = s.label && s.label.startsWith(`${title}, `) ? s.label.slice(title.length + 2) : s.label && s.label !== title && !s.label.startsWith(title) ? s.label : '';
      const timed = i > 0 ? stopTimeEditor(s, draw) : null, timeNote = stopTimeText(s);
      return h('div', { class: 'card', style: 'margin:8px 0;padding:10px' },
        h('div', { class: 'row', style: 'gap:8px;align-items:flex-start;flex-wrap:wrap' }, mark, h('div', { style: 'flex:1 1 6em;min-width:0;overflow-wrap:anywhere' }, h('b', {}, title), sub ? h('div', { class: 'muted' }, sub) : null, timeNote ? h('div', {}, timeNote) : null),
          h('div', { style: 'display:flex;gap:6px;margin-left:auto;flex-wrap:wrap;justify-content:flex-end' }, h('button', { class: 'sec', onclick: () => { Object.assign(s, { name: '', label: '', lat: null, lon: null }); draw(); } }, 'Change'), timed ? timed.button : null, ...tools)),
        timed ? timed.form : null);
    }
    return h('div', { class: 'card', style: 'margin:8px 0;padding:10px' },
      h('div', { class: 'row', style: line.replace('margin-top:6px', 'margin-top:0') }, mark, h('div', { style: 'flex:1 1 auto;min-width:0' }, q), h('button', { class: 'sec', style: 'flex:0 0 auto', onclick: find }, 'Find')),
      pick || tools.length ? h('div', { class: 'row', style: line }, h('div', { style: 'flex:1 1 auto;min-width:0' }, pick || ''), ...tools) : null, found);
  };
  const startIsAway = () => !!homePlace && stops[0].lat != null && kmBetween(stops[0].lat, stops[0].lon, homePlace.lat, homePlace.lon) * 1000 > Math.max(homePlace.radiusM || 150, 300);
  function showHome() {
    const away = startIsAway();
    homeTick.hidden = !(back.checked && away);
    if (away) homeTick.replaceChildren(tick(homeBack, 'ms-homeback', `Return to ${homePlace.name}, not to the start`));
  }
  function draw() {
    showHome();
    list.replaceChildren(...stops.map(rowFor), h('p', {}, h('button', { class: 'sec', disabled: stops.length >= MAX, onclick: () => { stops.push({ name: '', label: '', lat: null, lon: null }); draw(); } }, 'Add a stop'),
      ' ', h('span', { class: 'muted' }, `${stops.length - 1} of 10 stops`)));
  }

  const legRow = (l, at) => {
    const w = l.weather;
    const bits = w.known ? [w.label, w.sun ? w.sun.toLowerCase() : null, w.tempC != null ? temp(w.tempC) : null, Math.abs(w.headKph) >= 5 ? `${speed(Math.abs(w.headKph))} ${w.headKph >= 0 ? 'head' : 'tail'}wind` : null].filter(Boolean).join(' · ') : null;
    const extra = w.known ? Math.round(((1 + w.windPct / 100) * (1 + w.rainPct / 100) - 1) * 100) : 0;
    return h('div', { class: 'card', style: 'margin:8px 0' },
      l.charge ? h('p', { style: 'margin:0 0 6px' }, chip('work', `Charge at ${l.from} from ${Math.round(l.charge.fromPct)}% to ${Math.round(l.charge.toPct)}%`), ' ', h('span', { class: 'muted' }, `about ${hm(l.charge.minutes)}`)) : null,
      h('div', { class: 'row' }, h('div', { class: 'grow' }, h('b', {}, `${l.from} → ${l.to}`), h('div', { class: 'muted' }, `${dist(l.km, 0)}${l.estimated ? ' (straight line)' : ''} · ${hm(l.minutes)} · ${clock(l.departTs)} to ${clock(l.arriveTs)}`)),
        h('b', { class: l.short ? 'bad' : '' }, `${Math.round(l.arrivePct)}%`)),
      bits ? h('div', {}, h('span', {}, bits), extra >= 2 ? h('span', { class: 'muted' }, ` · wind and rain add about ${extra}%`) : null) : null,
      w.roughPct >= 0.5 ? h('div', { class: 'muted' }, `Gravel or dirt on the way to or from a stop adds about ${w.roughPct.toFixed(1)}% to this leg.`) : null,
      h('div', { class: 'muted' }, `${num(l.kwh, 1, ' kWh')} used${w.tempBand ? ` · your usual efficiency at ${tempBandLabel(w.tempBand)}` : ''}${w.learned ? ' · weather costs from your own trips' : ''}`),
      stayLine(l.at),
      l.charge && at && at.lat != null ? liveCheck(at.lat, at.lon, 1500) : null);
  };
  // what happens at a leg's destination: its set time, the wait for it or how late, and the time spent there
  const stayLine = (a) => {
    if (!a || (!a.atTs && !(a.stayMin > 0))) return null;
    return h('div', {}, a.lateMin > 10 ? chip('bad', `${Math.round(a.lateMin)} min late for ${clock(a.atTs)}`) : a.atTs ? chip('ok', `at ${clock(a.atTs)}`) : null,
      ' ', h('span', { class: 'muted' }, [a.waitMin >= 1 ? `wait ${hm(a.waitMin)}` : null, a.stayMin > 0 ? `${hm(a.stayMin)} there` : null].filter(Boolean).join(' · ')));
  };
  async function plan() {
    const bad = stops.filter((s) => s.lat == null), empty = bad.find((s) => !s.label.trim());
    if (bad.length) {
      for (const s of bad) if (s.label.trim() && !results.get(s).firstChild) finders.get(s)(); // typed but never searched
      const i = stops.indexOf(empty);
      msg.textContent = empty ? `${i === 0 ? 'The start' : `Stop ${i}`} is empty: type a business or address, pick one of your places, or remove it.` : 'Pick the right match for each stop above, then plan again. If none is right, change what you typed and tap Find.';
      return;
    }
    const g = get();
    const viaHome = back.checked && homeBack.checked && startIsAway(); // the way back ends at Home: a last stop that stays last
    msg.textContent = 'Planning...'; out.replaceChildren();
    try {
      const leaving = Number.isNaN(new Date(when.value).getTime()) ? new Date() : new Date(when.value);
      const r = await api('/api/route-plan', { method: 'POST', body: { stops: stops.map((s, i) => ({ name: s.name, lat: s.lat, lon: s.lon, atTs: i ? atTs(s, leaving) : 0, stayMin: i && s.stay != null ? s.stay : undefined })).concat(viaHome ? [{ name: homePlace.name, lat: homePlace.lat, lon: homePlace.lon, atTs: 0 }] : []), departTs: Math.floor(leaving.getTime() / 1000), startPct: g.startPct, reservePct: g.reservePct, targetPct: g.targetPct, chargeKw: g.chargeKw, optimize: best.checked, roundTrip: back.checked && !viaHome, endLast: viaHome || (!back.checked && last.checked), stayMin: Math.max(0, Math.min(600, Number(stayAll.value) || 0)) } });
      msg.textContent = '';
      if (best.checked && r.order.some((k, i) => k !== i)) { const was = stops.slice(); stops.splice(0, stops.length, ...r.order.slice(0, was.length).map((i) => was[i])); draw(); } // show the order it chose
      const links = routeUrls(r.stops.map((s) => [s.lat, s.lon]), { fromHere: !elsewhere.checked, avoid: backRoads.checked ? 'highways' : '' });
      const charges = r.legs.filter((l) => l.charge).length;
      out.replaceChildren(h('section', { class: 'card' }, h('h2', {}, 'The route'), routeSummary(r, g.startPct),
        h('p', {}, charges ? chip('work', `${charges} charging stop${charges === 1 ? '' : 's'}`) : chip('ok', 'No charging needed'), ' ', h('span', { class: 'muted' }, `${dist(r.totalKm, 0)} · ${hm(r.drivingMinutes)} driving${r.chargingMinutes ? ` + ${hm(r.chargingMinutes)} charging` : ''} · ${num(r.totalKwh, 0, ' kWh')} · arrive with about ${Math.round(r.arrivePct)}%`)),
        r.savedMinutes > 0 ? h('p', { class: 'muted', style: 'margin:0' }, `Best order saves about ${hm(r.savedMinutes)} of driving.`) : null,
        r.leaveHint ? h('p', { class: 'banner' }, `Leaving about ${hm(Math.abs(r.leaveHint.shiftMin))} ${r.leaveHint.shiftMin < 0 ? 'earlier' : 'later'} would meet less rain and wind: about ${r.leaveHint.savesPct.toFixed(0)}% less energy over the day. Change Leaving at to try it.`) : null,
        h('p', { class: 'seg', style: 'margin:8px 0' }, ...links.flatMap((href, i) => [h('a', { class: 'btn', href, target: '_blank', rel: 'noopener' }, links.length > 1 ? `Open part ${i + 1} of ${links.length} in Google Maps` : 'Open this route in Google Maps'), ...linkActions(href, links.length > 1 ? `part ${i + 1}` : 'link')])),
        links.length > 1 ? h('p', { class: 'muted' }, 'Google takes 10 legs at a time, so a long day is split in parts.') : null,
        ...r.warnings.map((x) => h('p', { class: 'banner' }, x)), routeWarnings(r.stops), ...r.legs.map((l, i) => legRow(l, r.stops[i])), ...r.notes.map((x) => h('p', { class: 'muted' }, x)),
        h('p', { class: 'muted' }, `Each leg uses your car's real efficiency at that speed and temperature, plus the forecast wind and rain. Charging assumes a charger at the stop and ${g.chargeKw} kW. ${r.reservePct}% is kept in reserve. Google does not know the charging stops: add a charger to its route where you plug in.`)));
    } catch (e) { msg.textContent = e.message; }
  }
  const lastTick = h('div', {}, tick(last, 'ms-last', 'Finish at the last stop')); // a wrapper: hidden does not beat the label's own display
  const showLast = () => { lastTick.hidden = back.checked; };
  back.addEventListener('change', showLast);
  back.addEventListener('change', showHome);
  showLast();
  draw();
  const st = { stops, when, best, back, last, draw: () => { out.replaceChildren(); draw(); }, note: (t) => { msg.textContent = t; } };
  const keep = savedRoutes(st);
  const cal = calendarButtons(st);
  const show = (k) => { for (const [id, p] of Object.entries(panels)) p.hidden = id !== k; for (const [id, b] of Object.entries(tabBtn)) { b.classList.toggle('on', id === k); b.setAttribute('aria-pressed', String(id === k)); } };
  const toStops = (note) => { out.replaceChildren(); draw(); msg.textContent = note; show('stops'); };
  const panels = {
    stops: h('div', {}, keep.el, cal, h('p', { class: 'muted' }, 'Up to 10 stops. Search a business or address, or pick a saved place.'),
      list, tick(best, 'ms-best', 'Best order (least driving; set times kept)'), tick(back, 'ms-back', 'Return to the start'), homeTick, lastTick,
      tick(backRoads, 'ms-back-roads', 'Back roads in Google Maps (avoid highways)'),
      tick(elsewhere, 'ms-elsewhere', 'Start from a different place (Google Maps otherwise starts where you are)'),
      h('label', { for: 'ms-stay', style: 'display:flex;gap:8px;align-items:center;margin:4px 0;min-height:44px' }, 'Time at each stop (minutes)', stayAll),
      h('label', { for: 'ms-when' }, 'Leaving at'), when, h('p', { class: 'seg' }, h('button', { onclick: plan }, 'Plan the route'), h('button', { class: 'sec', type: 'button', onclick: keep.save }, 'Save this route')), keep.panel, msg, out),
    trips: dayTripsCard((x, date, buf, leaveAt, kind) => {
      backRoads.checked = kind === 'back';
      stops.splice(1, stops.length - 1, { name: x.name, label: x.name, lat: x.lat, lon: x.lon });
      best.checked = false; back.checked = true;
      const leave = new Date(`${date}T${leaveAt || '09:00'}`);
      if (leave.getTime() > Date.now()) when.value = localInput(leave);
      toStops(`${x.name} is filled in: set the starting charge to ${Math.round(x.chargeTo)}% first. Plan the route for the roads, weather and charging.`);
    }),
    list: pasteListCard((found) => { stops.splice(1, stops.length - 1, ...found); toStops(`${plural(found.length, 'stop')} filled in. Check them, then plan the route.`); }),
    long: tripChainCard(() => ({ ...get(), departTs: Math.floor(new Date(when.value).getTime() / 1000) || 0 }), () => stops[0], (day, i, pct) => { stops.splice(0, stops.length, ...day); best.checked = false; back.checked = false; toStops(`Day ${i + 1} is filled in${i ? `: set the starting charge to about ${Math.round(pct)}% first` : ''}. Plan the route to see the roads, weather and charging.`); }, named),
  };
  const tabBtn = {};
  const tabs = h('div', { class: 'seg', role: 'group', 'aria-label': 'What to plan' },
    ...[['stops', 'Stops'], ['trips', 'Day trips'], ['list', 'Paste a list'], ['long', 'Long trip']].map(([k, t]) => (tabBtn[k] = h('button', { class: 'sec', type: 'button', onclick: () => show(k) }, t))));
  show(startTab || 'stops');
  return h('section', { class: 'card' }, h('h2', {}, 'Plan a route'), tabs, ...Object.values(panels));
}
