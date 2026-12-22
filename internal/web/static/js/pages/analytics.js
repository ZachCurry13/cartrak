import { h, dist } from '../ui.js';
import { api } from '../api.js';
import { createMap, mapConfig } from '../map.js';
import { flowChart, dayRing, ringKey, badgeGrid } from '../funcharts.js';
import { periodTitle, clockText } from '../funwords.js';
import { isFuelCar } from '../navlayout.js';
import { lifetimeCard } from '../lifetimecard.js';
import { categoryShare } from '../categoryshare.js';
import { money, plural } from '../format.js';

// Insights: Wrapped for a month or the year, everywhere you have driven, achievements, where the energy goes and a typical day.
// Under them, the detailed charts (#/analytics/charging, driving, records, battery).

const ALL_TABS = [['fuel', 'Fuel', 'fuel'], ['charging', 'Charging', 'plug'], ['driving', 'Driving'], ['records', 'Records'], ['battery', 'Battery', 'plug']];
// A gas or hybrid car has a Fuel tab; Charging and Battery are for a car that plugs in.
const tabsFor = (session) => ALL_TABS.filter(([, , need]) => need === 'fuel' ? isFuelCar(session) : need === 'plug' ? !session.vehicle || session.vehicle.plug !== false : true).map(([k, name]) => [k, name]);
const card = (title, ...kids) => h('section', { class: 'card' }, h('h2', {}, title), ...kids);

// A row of choices that redraws a part of the page.
function choices(list, value, onpick) {
  const seg = h('div', { class: 'seg', style: 'margin-bottom:10px' });
  const draw = (v) => seg.replaceChildren(...list.map(([k, t]) => h('button', { type: 'button', class: k === v ? 'on' : '', 'aria-pressed': String(k === v), onclick: () => { draw(k); onpick(k); } }, t)));
  draw(value);
  return seg;
}

function wrappedCards() {
  const now = new Date();
  const last = new Date(now.getFullYear(), now.getMonth() - 1, 1);
  const key = (d) => `${d.getFullYear()}-${String(d.getMonth() + 1).padStart(2, '0')}`;
  const months = Array.from({ length: 12 }, (_, i) => new Date(now.getFullYear(), now.getMonth() - i, 1));
  const pick = h('select', { 'aria-label': 'Another month', onchange: (e) => { if (e.target.value) location.hash = `#/wrapped/${e.target.value}`; } },
    h('option', { value: '' }, 'Another month…'), ...months.map((d) => h('option', { value: key(d) }, periodTitle(key(d)))));
  const teaser = (href, kick, title, cls) => h('a', { class: `wteaser ${cls}`, href }, h('span', { class: 'kick' }, kick), h('b', {}, title), h('span', {}, 'Tap to play ▶'));
  return h('section', {}, h('div', { class: 'wteasers' }, teaser(`#/wrapped/${key(last)}`, 'Wrapped', periodTitle(key(last)), 'w-teal'), teaser(`#/wrapped/${now.getFullYear()}`, 'Wrapped so far', String(now.getFullYear()), 'w-violet')),
    h('p', {}, pick));
}

// The part of the map where most of the driving is: the middle 90% of the points each way, so one long trip does not shrink
// everyday driving to a dot. Zooming out shows the rest.
function mostOf(routes) {
  const pts = routes.flat();
  if (pts.length < 20) return null;
  const q = (arr, f) => arr[Math.floor(f * (arr.length - 1))];
  const lats = pts.map((p) => p[0]).sort((a, b) => a - b), lons = pts.map((p) => p[1]).sort((a, b) => a - b);
  return [[q(lats, 0.05), q(lons, 0.05)], [q(lats, 0.95), q(lons, 0.95)]];
}

async function glowCard() {
  const cfg = await mapConfig();
  if (!cfg.enabled) return null;
  const map = createMap(cfg, { height: 320, glow: true });
  const note = h('p', { class: 'muted', style: 'margin-top:8px' });
  const load = async (days) => {
    note.textContent = 'Drawing…';
    const d = await api(`/api/analytics/everywhere?days=${days}`);
    map.show({ routes: d.routes.map((points) => ({ points, color: '#5eead4', width: 2.2, opacity: 0.28 })), fit: mostOf(d.routes) });
    note.textContent = `${plural(d.trips, 'trip')} · ${dist(d.km, 0)} · brightest where you drive most. Drag and pinch to explore.`;
  };
  const c = card('Everywhere you’ve been', choices([['90', '90 days'], ['365', 'Year'], ['0', 'All time']], '365', load), map.el, note);
  load(365);
  return c;
}

async function badgesCard() {
  const list = await api('/api/analytics/badges').catch(() => []);
  if (!list.length) return null;
  const earned = list.filter((b) => b.earned).length;
  const box = h('div', {}, badgeGrid(list, '$', 6));
  return card(`Trophies · ${earned} of ${list.length}`, box, h('p', { class: 'seg', style: 'margin-top:12px' }, h('a', { class: 'btn sec sm', href: '#/trophies' }, `See the whole collection (${list.length})`)));
}

function lifeCards() {
  const flow = h('div'), ring = h('div'), sub = h('p', { class: 'muted' });
  const load = async (days) => {
    const d = await api(`/api/analytics/life?days=${days}`);
    flow.replaceChildren(flowChart(d.flow));
    const r = d.ring;
    ring.replaceChildren(dayRing(r), ringKey(), r.leaveAt ? h('p', { class: 'muted', style: 'text-align:center' }, `Out the door around ${clockText(r.leaveAt)} on weekdays${r.plugInAt ? `; plugged in around ${clockText(r.plugInAt)}` : ''}.`) : null);
    const drive = d.flow.cityKwh + d.flow.highwayKwh, km = d.flow.cityKm + d.flow.highwayKm;
    sub.textContent = drive > 0 && km > 0 ? `Highway driving took ${Math.round((d.flow.highwayKwh / drive) * 100)}% of the driving energy for ${Math.round((d.flow.highwayKm / km) * 100)}% of the distance.` : '';
  };
  load(30);
  return [card('Where every kWh went', choices([['30', '30 days'], ['90', '90 days'], ['365', 'Year']], '30', load), flow, sub), card('A day in the life', ring)];
}

// Car care: the last twelve months of service, and what owning the car cost (charging and service).
async function careCard(session) {
  const fuelCar = isFuelCar(session);
  const [svc, ch] = await Promise.all([api('/api/service').catch(() => null), fuelCar ? api('/api/analytics/fuel?days=365').then((f) => ({ cost: f.total.spent })).catch(() => null) : api('/api/analytics/charging?days=365').catch(() => null)]);
  if (!svc || !ch) return null;
  const since = Date.now() / 1000 - 365 * 86400;
  const vs = svc.visits.filter((v) => v.status === 'logged' && v.start >= since);
  const cur = svc.currency || '$', spent = vs.reduce((a, v) => a + (v.cost || 0), 0);
  return card('Car care and running cost', h('div', { class: 'bigfig' }, h('div', {}, h('b', {}, money(cur, ch.cost + spent, 0)), h('span', {}, `${fuelCar ? 'fuel' : 'charging'} and service, 12 months`)),
    h('div', {}, h('b', {}, String(vs.length)), h('span', {}, `service visit${vs.length === 1 ? '' : 's'} · ${money(cur, spent, 0)}`))),
    h('p', { style: 'margin-top:10px' }, h('a', { href: '#/service' }, 'Service history')));
}

// The places this car went to most: the ones you named, and the towns. Name more places to make the first list richer.
async function placesCard() {
  const d = await api('/api/analytics/places?days=365').catch(() => null);
  if (!d || (!d.places.length && !d.towns.length)) return null;
  const body = h('div');
  const draw = (which) => {
    const list = d[which], most = Math.max(1, ...list.map((p) => p.visits));
    body.replaceChildren(...(list.length ? list.map((p) => h('div', { class: 'row', style: 'flex-wrap:nowrap' }, h('span', { class: 'grow', style: 'min-width:0' }, h('b', {}, p.name), h('div', { class: 'bar', style: 'margin-top:4px' }, h('i', { style: `width:${Math.round((p.visits / most) * 100)}%` }))),
      h('span', { style: 'text-align:right;white-space:nowrap' }, h('b', {}, String(p.visits)), h('div', { class: 'muted' }, 'visits'))))
      : [h('p', { class: 'muted' }, which === 'places' ? 'Name the places you go to (More, Places) and the most visited show here.' : 'No towns looked up yet.')]));
  };
  const seg = h('div', { class: 'seg', style: 'margin-bottom:10px' });
  const pick = (which) => { seg.replaceChildren(...[['places', 'Your places'], ['towns', 'Towns']].map(([k, t]) => h('button', { type: 'button', class: k === which ? 'on' : '', 'aria-pressed': String(k === which), onclick: () => pick(k) }, t))); draw(which); };
  pick(d.places.length ? 'places' : 'towns');
  return card('Most visited, last 12 months', seg, body, h('p', { class: 'muted' }, `Counted from the ${plural(d.trips, 'trip')} that ended there.`));
}

// The share of driving by category (work, personal and the rest), the same card as on Trips with its own range.
async function splitCard() {
  const box = h('div');
  const load = async (days) => {
    const s = await api(days === '0' ? '/api/summary' : `/api/summary?from=${Math.floor(Date.now() / 1000) - days * 86400}`);
    box.replaceChildren(categoryShare(s, seg) || card('Where your driving goes', seg, h('p', { class: 'muted' }, 'No driving in this range.')));
  };
  const seg = choices([['30', '30 days'], ['90', '90 days'], ['365', 'Year'], ['0', 'All']], '365', load);
  await load('365').catch(() => {});
  return box;
}

export default async function analytics(root, args, session) {
  const tab = args[0];
  const TABS = tabsFor(session);
  const head = [h('p', {}, h('a', { href: '#/reports' }, '← Reports')), h('div', { class: 'page-title' }, h('h2', {}, 'Insights')),
    h('nav', { class: 'atabs', 'aria-label': 'Insights' }, h('a', { href: '#/analytics', class: tab ? '' : 'on' }, 'Highlights'), ...TABS.map(([k, t]) => h('a', { href: `#/analytics/${k}`, class: tab === k ? 'on' : '' }, t)))];
  if (tab && TABS.some(([k]) => k === tab)) {
    const mod = await import(tab === 'fuel' ? '../insightsfuel.js' : tab === 'charging' || tab === 'driving' ? '../insightsmore.js' : '../insightsmore2.js');
    const body = h('div');
    root.append(...head, body);
    await mod[tab](body, session);
    return;
  }
  root.append(...head, wrappedCards());
  const [split, glow, badges, visited] = await Promise.all([splitCard(), glowCard(), badgesCard(), placesCard()]);
  const plug = !(session.vehicle && session.vehicle.plug === false);
  root.append(...[split, glow, visited, badges, plug ? lifetimeCard() : null, ...(plug ? lifeCards() : []), await careCard(session)].filter(Boolean));
}
