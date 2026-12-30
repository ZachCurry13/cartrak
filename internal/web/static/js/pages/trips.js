import { h, emptyState, stat, catChip, chip, dist, when, duration, pct, isMetric } from '../ui.js';
import { api } from '../api.js';
import { categoryList, catLabel } from '../categories.js';
import { tripCard, colorKey } from '../tripcard.js';
import { withDayBreaks } from '../tripdays.js';
import { isSaver } from '../mode.js';
import { createMap, mapConfig } from '../map.js';
import { effSpan, kwhText } from '../energy.js';
import { monthsCard } from '../rangeband.js';
import { tripSelect } from '../tripselect.js';
import { categoryShare } from '../categoryshare.js';
import { routeEstimateBar } from '../routeestimatebar.js';
import { dayShort, plural } from '../format.js';
import { PAGE, olderButton } from '../older.js';
import { perDistance } from '../savingscard.js';

const RANGES = { week: 7, month: 30, year: 365, all: 0 };

export default async function trips(root, _a, session) {
  const mc = await mapConfig();
  const admin = session && session.me.role === 'admin';
  let lastTs = [], more = false, since = 0, turn = 0; // turn: an answer for a range that was left must not draw over the new one
  const journeys = h('div');
  const sel = tripSelect(paintList, (id) => { location.hash = `#/journey/${id}`; });
  let cat = '', range = 'month', view = 'list';
  const list = h('div', { class: 'cols' }), sum = h('div', { class: 'card' });
  // One row of filters instead of three bars: the category and the range are pickers, the view (List or Map) stays two buttons.
  const segCat = h('select', { 'aria-label': 'Category', onchange: (e) => { cat = e.target.value; draw(); } });
  const segRange = h('select', { 'aria-label': 'How far back', onchange: (e) => { range = e.target.value; draw(); } });
  const segView = h('div', { class: 'seg' }), mapBox = h('div');
  const fill = (el, items, value) => el.replaceChildren(...items.map(([k, label]) => h('option', { value: k, selected: k === value }, label)));
  const q = () => {
    const p = new URLSearchParams();
    if (cat) p.set('category', cat);
    if (RANGES[range]) p.set('from', Math.floor(Date.now() / 1000) - RANGES[range] * 86400);
    return p.toString();
  };
  function seg(el, items, get, set) {
    el.replaceChildren(...items.map(([k, label]) => h('button', { class: get() === k ? 'on' : '', onclick: () => { set(k); draw(); } }, label)));
  }
  // The dates the totals cover: the range picked, or from the first recorded trip for All time.
  function rangeLine(first) {
    const now = new Date(), days = RANGES[range];
    if (days) return `${dayShort(new Date(now - days * 86400000))} to ${dayShort(now)}`;
    return first ? `Since ${dayShort(new Date(first * 1000))}, the first recorded trip` : 'All time';
  }
  function paintSummary(s) {
    const keys = categoryList().map((c) => c.key).filter((k) => k === 'work' || k === 'personal' || (s[k] && s[k].trips > 0));
    const picked = cat ? [s[cat]].filter(Boolean) : Object.values(s), add = (k) => picked.reduce((n, x) => n + (x[k] || 0), 0); // energy and cost follow the kind picked
    const kwh = add('kwh'), costKm = add('costKm'), named = (word) => (cat ? `${catLabel(cat)} ${word.toLowerCase()}` : word);
    sum.replaceChildren(h('p', { class: 'muted', style: 'margin:0 0 8px' }, rangeLine(since)), h('div', { class: 'grid' }, ...keys.map((k) => stat(catLabel(k), dist(s[k] ? s[k].distanceKm : 0, 0))), ...keys.map((k) => stat(`${catLabel(k)} trips`, s[k] ? s[k].trips : 0)),
      ...(kwh > 0 ? [stat(named('Energy used'), kwhText(kwh)), stat(named('Efficiency'), effSpan(add('energyKm'), kwh))] : []),
      ...(costKm >= 1.6 ? [stat(named(isMetric() ? 'Cost per km' : 'Cost per mile'), `≈ ${perDistance(picked.find((x) => x.currency).currency, add('cost') / costKm)}`)] : [])),
    categoryShare(s),
    h('p', {}, h('a', { class: 'btn sec', href: `/api/export/trips.csv?${q()}` }, 'Export CSV')));
  }
  async function draw() {
    const my = ++turn;
    fill(segCat, [['', 'All trips'], ...categoryList().map((c) => [c.key, c.label])], cat);
    fill(segRange, [['week', 'Last 7 days'], ['month', 'Last 30 days'], ['year', 'Last year'], ['all', 'All time']], range);
    if (mc.enabled) seg(segView, [['list', 'List'], ['map', 'Map']], () => view, (v) => { view = v; });
    const [ts, s, first] = await Promise.all([api(`/api/trips?${q()}`), api(`/api/summary?${q().replace(/category=[\w-]+&?/, '')}`),
      RANGES[range] ? null : api('/api/trips/first').catch(() => null)]);
    if (my !== turn) return;
    since = first && first.ts;
    paintSummary(s);
    lastTs = ts;
    more = ts.length >= PAGE;
    paintReview();
    paintList();
    pictures(ts);
    list.hidden = olderRow.hidden = selectRow.hidden = view === 'map';
    mapBox.hidden = view !== 'map';
    if (view === 'map') {
      const routes = await api(`/api/trips/routes?${q()}&limit=100`);
      if (my === turn) mapBox.replaceChildren(overview(routes));
    }
  }
  // The little route pictures arrive a moment later, a hundred trips at a time, so the list is there at once.
  async function pictures(ts) {
    const my = turn;
    for (let i = 0; i < ts.length && !isSaver(); i += 100) {
      const rs = await api(`/api/trips/routes?${q()}&to=${ts[i].startTs + 1}&limit=100`).catch(() => []);
      if (my !== turn) return;
      for (const r of rs) thumbs.set(r.id, r);
      paintList();
    }
  }
  async function older(before) {
    const my = turn, ts = await api(`/api/trips?${q()}&to=${before}`);
    if (my !== turn) return;
    lastTs = lastTs.concat(ts);
    more = ts.length >= PAGE;
    paintList();
    pictures(ts);
  }
  const paintReview = () => admin && api('/api/trips?unlabeled=1&limit=1000').then((ts) => review.replaceChildren(...(ts.length ? [h('a', { class: 'banner notice', href: '#/review', style: 'display:block' }, `${ts.length} trip${ts.length === 1 ? '' : 's'} to review. Tap to label them.`)] : []))).catch(() => {});
  function paintList() {
    sel.state.shown = lastTs;
    const usual = avgEfficiency();
    const row = (x) => tripCard(x, { sel, admin, thumbs, avgKmPerKwh: usual, onChange: () => { paintList(); paintReview(); api(`/api/summary?${q().replace(/category=[\w-]+&?/, '')}`).then(paintSummary).catch(() => {}); } });
    list.replaceChildren(...(lastTs.length ? withDayBreaks(lastTs, row) : [emptyState('No trips in this range', 'Try a wider range. Trips appear after the car drives and Ford reports the trip.')]));
    olderRow.replaceChildren(more ? olderButton('trips', lastTs, older) : '');
    selectRow.replaceChildren(sel.button(admin && lastTs.length > 1) || '');
    sel.paintBar();
  }
  async function paintJourneys() {
    const js = await api('/api/journeys').catch(() => []);
    journeys.replaceChildren(...(js.length ? [h('h2', {}, 'Journeys'), h('div', { class: 'cols' }, ...js.map((j) => h('a', { class: 'card cardlink', href: `#/journey/${j.id}` },
      h('div', { class: 'row', style: 'border:0;padding:0' }, h('b', { class: 'grow' }, j.name), chip('work', plural(j.trips, 'trip'))),
      h('div', { class: 'muted' }, `${dist(j.distanceKm, 0)} · ${when(j.startTs, j.tz)}`))))] : []));
  }
  // The trips in the range on one map, each in its category's color. Tap a route to open the trip.
  const COLOR = { work: '#b45309', personal: '#1b5fc4' };
  const routeColor = (key) => (categoryList().find((c) => c.key === key) || {}).color || COLOR[key] || COLOR.personal;
  function overview(routes) {
    if (!routes.length) return h('p', { class: 'muted' }, 'No trips with a GPS route in this range.');
    const m = createMap(mc, { height: 420 });
    m.show({ routes: routes.map((r) => ({ points: r.points, color: routeColor(r.category), width: 4, opacity: 0.85, onClick: () => { location.hash = `#/trip/${r.id}`; } })) });
    return h('div', {}, m.el, h('p', { class: 'muted' }, ...[...new Set(routes.map((r) => r.category))].flatMap((k) => [catChip({ category: k }), ' ']), ` ${lastTs.length > 100 ? 'The newest 100 trips are drawn. ' : ''}Tap a route to open the trip.`));
  }
  const thumbs = new Map();
  const avgEfficiency = () => { let km = 0, kwh = 0; for (const x of lastTs) if (x.energyKwh > 0 && x.distanceKm > 1) { km += x.distanceKm; kwh += x.energyKwh; } return kwh > 0 ? km / kwh : null; };
  const selectRow = h('p'), olderRow = h('p');
  const review = h('div');
  const estBar = h('div');
  if (admin) routeEstimateBar().then((b) => { if (b) estBar.append(b); }).catch(() => {});
  root.append(h('div', { class: 'page-title' }, h('h2', {}, 'Trips')), estBar, h('nav', { class: 'linkrow', 'aria-label': 'More about trips' }, h('a', { href: '#/day' }, 'Day view'), h('a', { href: '#/history' }, 'History'), h('a', { href: '#/stats' }, 'Statistics'), h('a', { href: '#/reports' }, 'Reports'), h('a', { href: '#/plan' }, 'Plan a trip'), admin ? h('a', { href: '#/rules' }, 'Trip rules') : null), review, journeys, h('div', { class: 'filters' }, segCat, segRange, ...(mc.enabled ? [segView] : [])), sum, colorKey(), selectRow, sel.bar, list, olderRow, mapBox, monthsCard());
  paintJourneys();
  await draw();
}
