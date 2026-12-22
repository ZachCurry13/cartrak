import { api } from './api.js';
import { dist } from './ui.js';

// The checks only a person with the car and a phone can finish. Each has what to do and what should happen. The automatic ones
// run when the page opens and say what they found.
export const CHECKS = [
  { id: 'alert-sound', title: 'Alerts arrive once, with the right sound', steps: 'Notifications → send a test alert. Then lock the car and leave it a while, or wait for the next real alert.',
    expect: 'The test alert arrives once, with a sound. Trip start, trip end, plug in and plug out arrive silently. An old "left unlocked" report is not repeated after the app updates.' },
  { id: 'badge', title: 'App icon badge', steps: 'Add CarTrak to the home screen, then let an alert arrive while the app is closed.',
    expect: 'The icon shows a count that clears when you open the app.' },
  { id: 'gas-cars', title: 'Live gas prices on every car', steps: 'Switch to each car and open Charging → Live gas prices.',
    expect: 'Each car shows when prices were last updated and no error. If one says no key, note which car.' },
  { id: 'stop-start', title: 'A work stop starts when the car stopped', steps: 'Drive somewhere, sit in the car with it on for about 15 minutes, then switch it off. Open More → Work stops after the next trip.',
    expect: 'The stop starts when the car stopped moving, not when you switched it off, and the minutes add up.' },
  { id: 'stop-label', title: 'Label a stop', steps: 'Under Work stops, open Label this stop, pick a category, add a note and save. Export CSV.',
    expect: 'The label stays after a reload, and the CSV has the note in its own column.' },
  { id: 'fix-day', title: 'Fix a day', steps: 'Open the day you wanted corrected (Oct 22 to 24) in Day view and run Fix a day.',
    expect: 'The trips for that day come out as you remember them: the right number, no split or merged drives.' },
  { id: 'day-mileage', title: 'A working day adds up', steps: 'At the end of a working day open Day view and look at Day mileage. Compare with the miles you know you drove, from leaving home to getting back.',
    expect: 'Day mileage says Matches. If it lists miles missing, add them with one tap and note which stop they were.' },
  { id: 'work-day', title: 'The work day sorts itself', steps: 'More → Trip rules → Work days: turn it on and save, then Re-apply. Go out for work, come home, then make a personal trip.',
    expect: 'Everything from the first time the car leaves Home until it is back is Work, whatever the time. The later trip is Personal. Say if a lunch at Home split the day.' },
  { id: 'this-outing', title: 'This outing (weekend or happy hour)', steps: 'On Home, tap Work under This outing before or during a trip that is not on a work day, then drive and come home.',
    expect: 'Every trip of that outing is Work, and the next outing is back to the rules.' },
  { id: 'tracking', title: 'Tracking', steps: 'More → Developer → Start tracking. Use the app for a few minutes (open pages, tap buttons, change something harmless), then Stop tracking and Download everything.',
    expect: 'A zip downloads. Its requests.csv and app-events.csv list what you did, and readings-raw.jsonl has the car\'s readings for that time.' },
  { id: 'late-drive', title: 'A drive the car reported late', steps: 'After a drive where the car had no signal, look at Trips.',
    expect: 'The drive is there, starting at the last reading before it. Note the date if it is missing.' },
  { id: 'restore', title: 'Restore from a backup', steps: 'Data → Backup: download a backup, then open the Restore check.',
    expect: 'The check says the backup can be read and shows the counts of trips and charges.' },
  { id: 'home-weather', title: 'Weather where the car is (Home)', steps: 'With More → Integrations → Weather on, open Home.',
    expect: 'A Weather where the car is card shows now and the next twelve hours. On a cold night a heads-up about warming the car and the tires.' },
  { id: 'day-trips', title: 'Day trips', steps: 'Plan a route → Day trips → What can we do today?. Open Show more, drop one with Not this one, and tap Plan this trip on another.',
    expect: 'Five places, best first, none wet or stormy. The charge-to figure is the round trip plus your buffer. Plan this trip fills the planner starting from where the car is, leaving at the time shown.' },
  { id: 'small-towns', title: 'Small towns', steps: 'More → Integrations → Data updates → Small towns → Update (a download of about 14 MB). Then Day trips with only Small town ticked.',
    expect: 'The download finishes and suggestions are towns such as a Main Street weekend. Note how long the first search took.' },
  { id: 'is-it-open', title: 'Is it open? (needs the Google key)', steps: 'On a suggestion, tap What else is near? and Is it open? (one Google lookup is billed to your key).',
    expect: 'Other kinds of place and nearby towns are listed. Is it open? shows that day\'s hours, or Temporarily closed, or says Google has no such place.' },
  { id: 'park-alerts', title: 'Park alerts (needs the free Park Service key)', steps: 'Add the key under More → Settings, pick National park on Day trips and tap Park alerts on one.',
    expect: 'The park\'s current closures and alerts, or No current alerts.' },
  { id: 'weather-alerts', title: 'Heavy weather and weekend alerts', steps: 'More → Notifications: turn on Heavy rain or snow tomorrow and A better weekend a drive away. Wait for an evening with heavy weather forecast, or a Friday afternoon with a wet weekend.',
    expect: 'One alert in the evening (7 pm on) naming how much and when, with tomorrow\'s appointments. One on Friday afternoon saying where and what to charge to. Pausing under More → Settings stops both.' },
  { id: 'rough-road', title: 'Gravel and snow roads', steps: 'On a trip that was on snow or gravel, set What road was this?. Under More → Places give a place its gravel stretch, then plan a route to it.',
    expect: 'The tag is kept. The route leg says gravel or dirt adds about a few percent. After three tagged trips the trip page says what that road costs your car.' },
  { id: 'return-home', title: 'Return to Home from somewhere else', steps: 'Plan a route that starts away from Home (the car at work), with Return to Home ticked, then open the Google Maps link.',
    expect: 'The route and the link end at Home, not at the start.' },
  { id: 'tires-wheels', title: 'Tire sets and wheels', steps: 'More → Tires: add or edit a set with Kind All-weather and Wheels and size filled in.',
    expect: 'The wheels are suggested the next time. The new-tires card says part of a difference may be the wheels when the two sets differ.' },
  { id: 'bug-page', title: 'Bug reports in one place', steps: 'More → Bug reports: make a link, copy the message, make the debug report on the same page.',
    expect: 'Everything is on that one page, and the Developer page has one link to it.' },
  { id: 'anything', title: 'Anything slow, odd or confusing', steps: 'Use the app as usual for a day.', expect: 'Write what you noticed and which page it was on.' },
];

const ms = async (path) => { const t = performance.now(); await api(path); return Math.round(performance.now() - t); };
const safe = async (f) => { try { return await f(); } catch (e) { return { ok: false, text: `could not check (${e.message || e})` }; } };
const ymd = (d) => `${d.getFullYear()}-${String(d.getMonth() + 1).padStart(2, '0')}-${String(d.getDate()).padStart(2, '0')}`;

// The car's odometer is exact, so a day is right when the trips recorded cover the miles it moved.
async function dayMileage(back) {
  const d = new Date();
  d.setDate(d.getDate() - back);
  const day = ymd(d);
  const { check: c } = await api(`/api/mileage/check?from=${day}&to=${day}`);
  if (c.readings < 2) return { ok: true, text: 'no odometer readings that day' };
  return { ok: c.ok, text: c.ok ? `matches (${dist(c.drivenKm, 1)})` : `${dist(c.missingKm, 1)} missing: the odometer moved ${dist(c.drivenKm, 1)}, trips cover ${dist(c.coveredKm, 1)}` };
}

// AUTO is what the app can see for itself on this device: [name, function(session) -> { ok, text }].
export const AUTO = [
  ['This version', async (session) => ({ ok: true, text: String((session.about && session.about.version) || 'unknown') })],
  ['Alerts on this device', async () => {
    const perm = typeof Notification === 'undefined' ? 'not supported here' : Notification.permission;
    const reg = 'serviceWorker' in navigator ? await navigator.serviceWorker.getRegistration() : null;
    const sub = reg && reg.pushManager ? await reg.pushManager.getSubscription() : null;
    return { ok: perm === 'granted' && !!sub, text: `permission ${perm}, ${sub ? 'subscribed' : 'not subscribed'}` };
  }],
  ['Savings page speed', async () => { const t = await ms('/api/savings'); const t2 = await ms('/api/savings'); return { ok: t2 < 300, text: `${t} ms first, ${t2} ms again` }; }],
  ['Live gas prices (this car)', async () => { const d = await api('/api/savings'); return { ok: !!d.live, text: d.live ? 'on' : 'off (needs a key, US units and city names on)' }; }],
  ['Work stops (last 30 days)', async () => {
    const to = new Date(), from = new Date();
    from.setDate(from.getDate() - 29);
    const d = await api(`/api/stops?from=${ymd(from)}&to=${ymd(to)}`);
    return { ok: true, text: `${d.stops.length} stop${d.stops.length === 1 ? '' : 's'}, ${Math.round(d.minutes)} min parked` };
  }],
  ['Mileage today, odometer against trips', (session) => dayMileage(0)],
  ['Mileage yesterday, odometer against trips', (session) => dayMileage(1)],
].map(([name, fn]) => [name, (session) => safe(() => fn(session))]);
