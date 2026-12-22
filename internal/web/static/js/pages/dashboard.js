import { remoteChip } from '../remotestart.js';
import { tripPlaces } from '../tripplaces.js';
import { homeCards } from '../homecards.js';
import { outingCard } from '../outingcard.js';
import { todayCard } from '../todaycard.js';
import { weatherCard } from '../weathercard.js';
import { h, stat, chip, nice, chargerType, dist, speed, temp, pressure, pct, num, ago, duration, when } from '../ui.js';
import { api } from '../api.js';
import { notices } from '../notice.js';
import { isSaver, effective } from '../mode.js';
import { cachedEx } from '../offline.js';
import { healthStrip } from '../healthstrip.js';
import { doorsCard, healthCard } from '../cards.js';
import { createMap, mapConfig } from '../map.js';
import { reserveKm, getReserve } from '../charge.js';
import { chargeEtaBox } from '../chargecard.js';
import { vacationNote } from '../vacation.js';
import { silentNote } from '../silentnote.js';
import { setupCards } from '../setup.js';
import { serviceCards } from '../servicecard.js';
import { shortOdometer } from '../tripdistance.js';
import { chargeWord, isCharging, isPlugged, plugWord } from '../chargestate.js';
import { bandRow } from '../rangeband.js';
import { batteryRing } from '../ring.js';
import { googleMapsUrl, mapButtons } from '../maplinks.js';
import { effSpan, kwhText } from '../energy.js';
import { greeting } from '../seasons.js';
import { isFuelCar } from '../navlayout.js';
import { pick } from '../pick.js';
import { catLabel } from '../categories.js';
import { chargeAmps, weekCard, placesLine, card, wrappedTeaser, oldNote, kv } from '../homeparts.js';

export { pick };

// Home leads with what is checked every day (the battery, what needs attention, the day, the last trip). The rest of what the car
// reports waits behind one row, which stays open or shut the way it was left.
const MORE_KEY = 'cartrak.homeMore';
function moreDetails(cards) {
  let open = false;
  try { open = localStorage.getItem(MORE_KEY) === '1'; } catch (e) { /* storage blocked: shut */ }
  const d = h('details', { class: 'morehome', open }, h('summary', {}, 'More details'), ...cards);
  d.addEventListener('toggle', () => { try { localStorage.setItem(MORE_KEY, d.open ? '1' : '0'); } catch (e) { /* ignore */ } });
  return d;
}

let homeMap = null; // kept between refreshes
let homeLink = null; // the map is a link: tap it to open the spot in Google Maps

export default async function dashboard(root, _args, session) {
  const mcP = mapConfig(); // asked for together with everything else on this page, not before it
  const box = h('div', { class: 'dash' });
  root.append(box);
  let cache = null; // status, last trip, checklist: refetched every time only in Normal mode
  let full = !isSaver(); // Data saver starts with the small summary until asked for more
  const admin = session.me.role === 'admin';
  // Everything Home shows besides the latest reading, asked for at once. They used to be asked for one after another, which is
  // why Home took so long over a slow connection: each answer had to arrive before the next question was sent.
  const sideData = async () => {
    const [status, trips, ob, health, week, maint, fuelInfo, recent, unlabeled] = await Promise.all([api('/api/status'), api('/api/trips?limit=1'),
      admin ? api('/api/onboarding') : null, api('/api/health').catch(() => null),
      api(`/api/summary?from=${Math.floor(Date.now() / 1000) - 7 * 86400}`).catch(() => null), api('/api/maintenance').catch(() => null),
      isFuelCar(session) ? api('/api/fuel').catch(() => null) : null, // fill-ups found, waiting for the gallons and price
      admin ? api(`/api/trips?from=${Math.floor(Date.now() / 1000) - 30 * 86400}&limit=1000`).catch(() => []) : [], admin ? api('/api/trips?unlabeled=1&limit=1000').catch(() => []) : []]);
    return { status, trips, ob, health, week, maint, fuelPending: (fuelInfo || {}).pending || 0, unlabeled: unlabeled.length, short: recent.filter(shortOdometer) };
  };
  async function load() {
    const fresh = !cache || effective() === 'normal';
    const sideP = fresh ? sideData() : null;
    sideP && sideP.catch(() => null); // when offline the answer is not used; this keeps it from being reported as unhandled
    // the small cards under it, asked for at the same time too (each one is its own request)
    const vacP = vacationNote().catch(() => null);
    const careP = Promise.all([serviceCards(session), setupCards(session)]).catch(() => [[], []]);
    const homeP = full ? (sideP ? sideP.then((d) => homeCards(d.maint)) : homeCards(cache && cache.maint)).catch(() => []) : null;
    homeP && homeP.catch(() => null);
    const { value: latest, staleSince } = await cachedEx(`latest${full ? '' : '-s'}`, () => api(`/api/latest${full ? '' : '?summary=1'}`));
    if (staleSince) cache = cache || { status: { poller: { linked: true }, canLink: false }, trips: [], ob: null }; // offline: nothing to refetch
    else if (sideP) cache = await sideP;
    const { status, trips, ob, health, week, maint, unlabeled, short = [], fuelPending = 0 } = cache;
    const out = [...(staleSince ? [h('div', { class: 'banner' }, h('b', {}, 'You are offline. '), `Showing the last readings saved on this device (${ago(Math.floor(staleSince / 1000))}).`)] : []), ...notices(session)];
    const quiet = staleSince ? null : silentNote(status); // the car has said nothing for a day
    if (quiet) out.push(quiet);
    if (ob) {
      // Only while the one essential step (linking Ford) is missing. The optional steps stay on the Getting started page.
      if (!ob.dismissed && ob.canLink && !ob.linked) out.push(h('a', { class: 'card', href: '#/start', style: 'display:block;text-decoration:none' }, h('b', {}, 'Getting started'), h('div', { class: 'muted' }, 'Connect your Ford account to start seeing your car →')));
    }
    const hi = greeting();
    if (hi) out.push(h('p', { class: 'greeting' }, hi));
    const strip = healthStrip(health, session.me.role === 'admin');
    if (strip) out.push(strip);
    const vac = await vacP;
    if (vac) out.push(vac);
    if (!latest) {
      if (session.me.role === 'admin') out.push(outingCard());
      out.push(h('p', { class: 'muted' }, 'No readings yet. Data appears after the first successful sync.'));
      return box.replaceChildren(...out);
    }
    const x = latest.extra || {};
    const extra = []; // the cards that fold away
    const soc = latest.socPct;
    const veh = session.vehicle || { battery: true, plug: true, engine: true }; // unknown type: show everything the car reports
    // A hybrid that reports no battery level (most do not) leads with its fuel tank instead of an empty battery ring.
    const fuelFirst = veh.engine && latest.fuelPct != null && (!veh.battery || soc == null);
    const t0 = trips[0];
    const driving = (t0 && t0.open) || latest.speedKph > 1;
    const isChargingNow = isCharging(latest);
    const plugged = veh.plug && latest.plug ? isPlugged(latest) : null;
    const chips = h('div', { style: 'display:flex;gap:6px;flex-wrap:wrap;justify-content:center;margin:-4px 0 12px' },
      chip(driving ? 'personal' : isChargingNow ? 'ok' : 'work', driving ? 'Driving' : isChargingNow ? 'Charging' : 'Parked'),
      plugged == null ? null : chip(plugged ? 'ok' : 'work', plugWord(latest)),
      latest.locked == null ? null : chip(latest.locked ? 'ok' : 'work', latest.locked ? 'Locked' : 'Unlocked'),
      remoteChip(latest));
    if (fuelFirst) {
      const ring = batteryRing('Fuel');
      ring.set(latest.fuelPct, pick(x, 'fuelRange') != null ? `${dist(pick(x, 'fuelRange'), 0)} range` : '');
      out.push(card('Fuel', ring.el, chips, h('div', { class: 'grid' }, stat('Oil life left', latest.oilLifePct != null ? pct(latest.oilLifePct) : '—'))));
    } else if (veh.battery) {
      const ring = batteryRing();
      ring.set(soc, latest.rangeKm != null ? `${dist(latest.rangeKm, 0)} range` : '');
      out.push(card('Battery', ring.el, chips,
        h('div', { class: 'grid' }, stat('Energy left', num(latest.energyKwh ?? pick(x, 'XEV_BATTERY_ENERGY_REMAINING'), 1, ' kWh')), // Data saver sends these two, but not x
          stat('Battery temp', temp(latest.batteryTempC ?? pick(x, 'XEV_BATTERY_TEMPERATURE'))),
          pick(x, 'xevBatteryMaximumRange') != null ? stat('Range at 100%', dist(pick(x, 'xevBatteryMaximumRange'), 0)) : null,
          reserveKm(latest) != null ? stat(`Until ${getReserve()}%`, reserveKm(latest) > 0 ? dist(reserveKm(latest), 0) : 'already below') : null),
        bandRow(),
        oldNote(x, 'xevBatteryStateOfCharge')));
    }
    if (session.me.role === 'admin') out.push(outingCard()); // under the battery: the answer comes first
    if (!staleSince) out.push(weatherCard());
    if (!staleSince) out.push(todayCard(session.me.role === 'admin')); // the calendar and the weather warnings, when there are any
    const due = ((maint && maint.items) || []).filter((m) => m.state !== 'ok');
    if (due.length || unlabeled || short.length || fuelPending) {
      out.push(card('Needs attention',
        ...due.map((m) => h('a', { class: 'row', href: '#/maintenance' }, h('span', { class: 'grow' }, m.name), chip(m.state === 'overdue' ? 'bad' : 'work', m.state === 'overdue' ? 'service due' : 'due soon'))),
        fuelPending ? h('a', { class: 'row', href: '#/fuel' }, h('span', { class: 'grow' }, `${fuelPending} fill-up${fuelPending === 1 ? '' : 's'} to complete`), chip('work', 'add gallons')) : null,
        unlabeled ? h('a', { class: 'row', href: '#/review' }, h('span', { class: 'grow' }, `${unlabeled} trip${unlabeled === 1 ? '' : 's'} to label`), chip('work', 'review')) : null,
        ...short.slice(0, 3).map((x) => h('a', { class: 'row', href: `#/trip/${x.id}` }, h('span', { class: 'grow' }, `${when(x.startTs, x.tz)}: the distance looks too short`), chip('work', 'check')))));
    }
    // The cards under the battery (service, setup, the day, the month) arrive on their own and fill their places when they do, so the
    // page is up as soon as the reading is, instead of waiting for the slowest of them.
    const careSlot = h('div');
    if (!staleSince) { out.push(careSlot); careP.then((c) => careSlot.replaceChildren(...c.flat())).catch(() => null); }
    if (!staleSince && new Date().getDate() <= 7) out.push(wrappedTeaser()); // the first week of a month: last month's Wrapped
    if (full) { // the day so far and the month: skipped in Data saver
      const homeSlot = h('div', {}, h('p', { class: 'muted', role: 'status' }, 'Updating the day and the month…'));
      out.push(homeSlot);
      homeP.then((c) => homeSlot.replaceChildren(...c)).catch(() => homeSlot.replaceChildren());
    }
    if (week && Object.values(week).reduce((n, x) => n + x.trips, 0) > 0) out.push(weekCard(week));
    const lastTrip = trips[0];
    if (lastTrip) out.push(card(lastTrip.open ? 'Trip in progress' : 'Last trip', h('a', { href: `#/trip/${lastTrip.id}` }, `${dist(lastTrip.distanceKm)} · ${catLabel(lastTrip.category)}`),
      h('p', { class: 'muted' }, `${placesLine(lastTrip)}${when(lastTrip.startTs, lastTrip.tz)} · ${duration(lastTrip.startTs, lastTrip.endTs)}`),
      session.me.role === 'admin' && !lastTrip.open ? h('p', {}, h('a', { class: 'btn sec', href: `#/trip/${lastTrip.id}/share` }, 'Share this trip')) : null));
    if (veh.engine && latest.fuelPct != null && !fuelFirst) {
      extra.push(card('Fuel and oil', h('div', { class: 'grid' }, stat('Fuel', pct(latest.fuelPct)), stat('Fuel range', dist(pick(x, 'fuelRange'), 0)),
        stat('Oil life left', latest.oilLifePct != null ? pct(latest.oilLifePct) : '—')),
        h('div', { class: 'bar', style: 'margin-top:10px' }, h('i', { style: `width:${Math.max(0, Math.min(100, latest.fuelPct))}%` }))));
    }

    const charging = isCharging(latest), toFull = latest.timeToFullMin ?? pick(x, 'XEV_BATTERY_TIME_TO_FULL_CHARGE');
    if (veh.plug) (charging ? out : extra).push(card('Charging', h('div', { style: 'margin-bottom:8px' }, chip(charging ? 'ok' : 'work', chargeWord(latest)), ' ', plugged == null ? null : chip(plugged ? 'ok' : 'work', plugWord(latest))),
      kv([['Power', latest.chargeKw != null ? num(latest.chargeKw, 1, ' kW') : null],
        ['Voltage', pick(x, 'XEV_BATTERY_CHARGER_VOLTAGE_OUTPUT') > 50 ? num(pick(x, 'XEV_BATTERY_CHARGER_VOLTAGE_OUTPUT'), 0, ' V') : null], // an idle charger reads about 1 V
        ['Current', chargeAmps(latest, x)],
        ['Time to full', toFull != null ? duration(0, toFull * 60) : null],
        ['Station type', chargerType(pick(x, 'XEV_CHARGE_STATION_POWER_TYPE'))]]),
      charging ? chargeEtaBox(latest, toFull) : null));

    extra.push(card('Vehicle',
      kv([['Ignition', nice(latest.ignition) || '—'], ['Gear', nice(pick(x, 'GEAR_LEVER_POSITION'))], ['Odometer', dist(latest.odometerKm, 0)],
        ['Outside', temp(latest.outsideC)], ['Speed', speed(latest.speedKph)], ['12V battery', latest.battery12v != null ? num(latest.battery12v, 1, ' V') : null],
        ['Locks', latest.locked == null ? null : latest.locked ? 'Locked' : 'Unlocked'], ['Parking brake', pick(x, 'PARKING_BRAKE_STATUS')]])));

    if (latest.lat != null && latest.lon != null) {
      // A small fixed map of where the car is. One map is kept and moved, so a refresh does not reload the tiles.
      let here = null;
      const mc = await mcP;
      if (mc.enabled && effective() !== 'saver') {
        homeMap = homeMap || createMap(mc, { height: 170, interactive: false });
        const d = 0.004; // about half a kilometer around the car
        homeMap.show({ markers: [{ lat: latest.lat, lon: latest.lon }], fit: [[latest.lat - d, latest.lon - d * 1.5], [latest.lat + d, latest.lon + d * 1.5]] });
        homeLink = homeLink || h('a', { target: '_blank', rel: 'noopener', 'aria-label': "Open the car's location in Google Maps", class: 'cardlink' }, homeMap.el);
        homeLink.href = googleMapsUrl(latest.lat, latest.lon);
        here = homeLink;
      }
      extra.push(card('Location', here, h('a', { href: googleMapsUrl(latest.lat, latest.lon), target: '_blank', rel: 'noopener' }, `${latest.lat.toFixed(5)}, ${latest.lon.toFixed(5)}`), mapButtons(latest.lat, latest.lon, 'the car'),
        h('p', { class: 'muted' }, `Heading ${pick(x, 'HEADING', 'direction', 'COMPASS_DIRECTION') ?? '—'} · seen ${ago(latest.ts)}`)));
    }

    const tires = (latest.tires || []).some((t) => t != null) ? latest.tires :['FL', 'FR', 'RL', 'RR'].map((k) => pick(x, `TIRE_PRESSURE_${k}`));
    if (tires.some((t) => t != null) || pick(x, 'tirePressureWarning') != null) {
      (pick(x, 'tirePressureWarning') ? out : extra).push(card('Tires', h('div', { class: 'grid' }, ['Front L', 'Front R', 'Rear L', 'Rear R'].map((l, i) => stat(l, pressure(tires[i])))),
        pick(x, 'tirePressureWarning') ? h('p', { class: 'chip bad' }, 'Low pressure warning') : null));
    }

    const doors = doorsCard(latest, x, pick);
    if (doors) extra.push(doors);
    const hc = healthCard(x);
    if (hc) extra.push(hc);
    if (extra.length) out.push(moreDetails(extra));

    if (!full) {
      out.push(h('div', { class: 'card' }, h('p', { class: 'muted' }, 'Data saver is on: showing the essentials. Tires, battery details and other fields are skipped.'),
        h('button', { class: 'sec', onclick: () => { full = true; load(); } }, 'Load full details once')));
    }
    box.replaceChildren(...out);
  }
  await load();
  return load;
}
