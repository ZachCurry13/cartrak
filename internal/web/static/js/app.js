import './region.js'; // dates and numbers in the chosen country's style, before anything is drawn
import { h, ago, applyTheme } from './ui.js';
applyTheme();
import { api, AuthError } from './api.js';
import { loginPage } from './pages/login.js';
import { startRefresh, effective } from './mode.js';
import { cached } from './offline.js';
import { setCarReserve } from './charge.js';
import { watchErrors } from './errlog.js';
import { trackCheck } from './tracker.js';
import { watchUpdates } from './updatewatch.js';
import { startBackNav, goReplace, noteRendered, tabName } from './backnav.js';
import { startTouchFeedback } from './touchfeedback.js';
import { startAppBar } from './appbar.js';
import { mountBugReport } from './bugreport.js';
import { showUpdateNotes } from './updatenotes.js';
import { startConsistency } from './consistency.js';

watchErrors();
startBackNav();
startTouchFeedback();
startAppBar();
import { currentCar } from './car.js';
import { routes } from './routes.js';
import { refreshBell } from './inboxstate.js';
import { openMore } from './moresheet.js';
import { applyBar, load as loadLayout, noteVisit } from './navlayout.js';
import { applySeason, setBirthday } from './seasons.js';
import { loadCars } from './carsload.js';
import { seasonOnHome } from './seasonhome.js';
import { showWhatsNew } from './whatsnew.js';
import { mountReflow } from './reflow.js';
import { mountTopbar, extraTabs } from './topbar.js';


let view = document.getElementById('view');
function watchArea(area) {
  mountReflow(area); // cards glide to their new places when the window changes the number of columns
  startConsistency(area);
}
watchArea(view);
// Every page draws in an area of its own. One that is left while it waits for its data keeps the old area, which is off the screen by then:
// it used to draw itself under the page opened after it.
function newArea(name) {
  const area = view.cloneNode(false);
  area.dataset.page = name || 'home'; // so a page can be given a wide-screen layout in CSS
  area.classList.remove('enter');
  view.replaceWith(area);
  view = area;
  watchArea(area);
  area.classList.add('enter'); // the page rises in a little as it replaces the last one
  setTimeout(() => area.classList.remove('enter'), 400);
  return area;
}
document.querySelector('.skip').addEventListener('click', (e) => { e.preventDefault(); view.focus(); });
const tabs = document.getElementById('tabs');
applySeason();
export const session = { me: null, about: null, vehicle: null, installPrompt: null, cars: [] };
let stopRefresh = null;

// Chrome/Android offers a one-tap install; keep the event for the Getting started page.
addEventListener('beforeinstallprompt', (e) => { e.preventDefault(); session.installPrompt = e; });

const store = {
  get: (k) => { try { return localStorage.getItem(k); } catch (e) { return null; } },
  set: (k, v) => { try { localStorage.setItem(k, v); } catch (e) { /* ignore */ } },
};

let loadedVersion = ''; // the version this page started with: a phone app can stay open for days
async function loadAbout() {
  session.about = await cached('about', () => api('/api/about'));
  if (!loadedVersion) loadedVersion = session.about.version;
  const ver = document.getElementById('ver');
  ver.textContent = `v${session.about.version}`;
  ver.classList.toggle('update', !!session.about.update.available);
  ver.title = session.about.update.available ? `Update available: v${session.about.update.latest}` : 'Version';
  // Remember which version this device last saw, to announce "What's new" after an update.
  session.about.justUpdated = !!store.get('seenVersion') && store.get('seenVersion') !== session.about.version;
  if (!store.get('seenVersion')) store.set('seenVersion', session.about.version);
}

// The kind of car (electric, hybrid, gas) decides which tabs make sense: a gas car has no Charging tab.
async function loadVehicle() {
  try { session.vehicle = await api('/api/vehicle'); } catch (e) { /* keep what we had */ }
  const charging = tabs.querySelector('a[href="#/charging"]');
  if (charging) charging.hidden = !!session.vehicle && !session.vehicle.plug;
}

async function firstRunTour() {
  if (session.me.role !== 'admin' || store.get('welcomed')) return false;
  store.set('welcomed', '1');
  const ob = await api('/api/onboarding');
  if (ob.dismissed) return false;
  goReplace('#/start'); // a redirect is not a step in the history
  return true;
}

let lastTab = null; // the tab the person was on before this page
let moreAt = 0; // when something in the More sheet was last tapped
document.addEventListener('click', (e) => { if (e.target instanceof Element && e.target.closest('.sheet.more')) moreAt = Date.now(); }, true);

let asked = 0; // counts the pages opened
async function render() {
  const turn = ++asked, left = () => turn !== asked; // left: another page was opened while this one was still waiting
  if (stopRefresh) { stopRefresh(); stopRefresh = null; }
  const [name, ...args] = (location.hash.replace(/^#\/?/, '') || '').split('/');
  let tab = ['', 'trips', 'live', 'charging', 'health', 'data'].includes(name) ? name : name === 'stats' || name === 'charge-log' ? 'charging' : name === 'fields' ? 'data' : name === 'trip' || name === 'history' || name === 'day' || name === 'journey' || name === 'review' ? 'trips' : 'settings';
  // A page that belongs to no tab (Plan a trip, say) keeps the tab the person was on, unless they came from the More sheet.
  if (tab === 'settings' && name !== 'settings' && lastTab !== null && lastTab !== 'settings' && Date.now() - moreAt > 2000) tab = lastTab;
  lastTab = tab;
  const exact = [...tabs.querySelectorAll('a')].find((a) => a.getAttribute('href') === `#/${name}`); // a page put in the bar lights up itself
  tabs.querySelectorAll('a').forEach((a) => a.classList.toggle('on', exact ? a === exact : a.getAttribute('href') === `#/${tab}` || (tab === '' && a.getAttribute('href') === '#/')));
  noteVisit(name);
  if (session.me && session.me.role === 'admin') trackCheck();
  const carsel = document.getElementById('carsel');
  if (carsel && !carsel.hidden) carsel.value = name === 'fleet' ? 'all' : currentCar(); // All cars shows in the picker while it is open
  const modP = (routes[name] || routes[''])(); // the page's code loads while the first answers are on their way
  modP.catch(() => null);
  try {
    if (!session.me) {
      session.me = await cached('me', () => api('/api/me'));
      setCarReserve(session.me.reservePct);
      setBirthday(session.me.birthday);
      applySeason();
      await loadCars(session);
      if (session.me.role === 'admin') trackCheck(true);
      mountBugReport(session);
      if (!session.cars.length) { // a person who may bring a car but has none yet
        tabs.hidden = true;
        if (name !== 'cars') { goReplace('#/cars'); return; }
      } else {
        await Promise.all([loadAbout(), loadVehicle()]); // independent of each other
        await loadLayout(session);
        applyBar(tabs, session, extraTabs());
        showWhatsNew(session); // after an update: what changed, once
        if (await firstRunTour()) return; // hashchange re-renders onto the tour
      }
    }
    tabs.hidden = !session.cars.length;
    for (const a of tabs.querySelectorAll('a[href="#/health"], a[href="#/data"]')) a.hidden = session.me.role !== 'admin'; // viewers get the simple set of tabs
    const mod = await modP;
    if (left()) return;
    const refresh = await mod.default(newArea(name), args, session);
    if (left()) { if (refresh && refresh.cleanup) refresh.cleanup(); return; }
    if (name === '') seasonOnHome();
    const head = view.querySelector('h2'), title = tabName() || (head && head.textContent);
    document.title = title ? `${title} · CarTrak` : 'CarTrak';
    noteRendered(head && head.textContent, view);
    showUpdateNotes(session, view);
    if (typeof refresh === 'function') stopRefresh = startRefresh(refresh); // schedule depends on this device's data mode
    else if (refresh && refresh.cleanup) stopRefresh = refresh.cleanup;
  } catch (e) {
    if (e instanceof AuthError) return showLogin();
    if (left()) return;
    document.title = 'CarTrak'; // not the name of the page before it
    view.replaceChildren(h('div', { class: 'banner' }, `Something went wrong: ${e.message}`));
  }
}

async function showLogin() {
  session.me = null;
  tabs.hidden = true;
  const s = await api('/api/setup', { noAuthRedirect: true }).catch(() => ({}));
  view.replaceChildren(loginPage(s.needsSetup, render)); // then the page that was asked for: a notification may have opened it
}

async function syncLabel() {
  if (!session.me) return;
  try {
    const st = await api('/api/status');
    // The time that matters is when the car last reported. When it is much older than CarTrak's last check with
    // Ford, the car is asleep or out of signal, which is normal and not a fault.
    const el = document.getElementById('sync');
    const car = st.carLastReport || st.poller.lastOk;
    const stale = Date.now() / 1000 - st.poller.lastOk > 900;
    el.textContent = st.poller.linked ? `car reported ${ago(car)}${stale ? ' · Ford not answering' : ''}` : 'not linked';
    el.title = st.poller.linked ? `CarTrak last checked Ford ${ago(st.poller.lastOk)}. The car sends data when it is awake, so an older time here usually means it is parked and asleep.` : '';
    loadVehicle();
    refreshBell();
  } catch (e) { if (e instanceof AuthError) showLogin(); /* else offline */ }
}

// The More tab slides a sheet up over the page, as the app on a phone usually does; the whole More page is one row down in it.
tabs.querySelector('a[href="#/settings"]').addEventListener('click', (e) => { if (session.me) { e.preventDefault(); openMore(session); } });
addEventListener('layoutchange', () => { if (session.me) { applyBar(tabs, session, extraTabs()); render(); } });
mountTopbar(() => { if (session.me) applyBar(tabs, session, extraTabs()); });
addEventListener('hashchange', render);
setInterval(() => { if (!document.hidden) syncLabel(); }, effective() === 'saver' ? 300000 : 30000);
// Ford may send the browser back to the site root (the redirect address registered on the Ford app may have
// no /ford/callback path). If the address carries a sign-in answer, hand it to the callback page to finish.
const fordReturn = /[?&](code|error)=/.test(location.search) || /[#&](code|error)=/.test(location.hash);
if (fordReturn) location.replace('/ford/callback' + location.search + location.hash);
else render().then(syncLabel);

watchUpdates(() => loadedVersion);

