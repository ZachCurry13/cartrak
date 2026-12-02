import { h } from './ui.js';
import { api } from './api.js';
import { currentCar, setCar } from './car.js';
import { loadCategories } from './categories.js';
import { refreshBell } from './inboxstate.js';
import { openSearch } from './searchsheet.js';
import { refreshAttention } from './attention.js';
import { startTour } from './tourui.js';
import { wireGps } from './gpswire.js';

// The cars this person can open. The one being looked at is remembered; if it is gone, the first is used. With more than one car
// a switcher appears in the header, and an administrator looking at someone else's car is told so.
export async function loadCars(session) {
  const d = await api('/api/cars');
  session.cars = d.cars;
  const ids = d.cars.map((c) => String(c.id));
  if (ids.length && !ids.includes(currentCar())) setCar(ids[0]);
  if (ids.length) await loadCategories();
  const sel = document.getElementById('carsel');
  sel.hidden = d.cars.length < 2;
  sel.replaceChildren(...d.cars.map((c) => h('option', { value: String(c.id), selected: String(c.id) === currentCar() }, c.name)),
    ...(d.cars.length > 1 ? [h('option', { value: 'all', selected: location.hash.startsWith('#/fleet') }, 'All cars'), h('option', { value: 'rename' }, 'Rename this car…')] : []));
  sel.onchange = () => {
    if (sel.value === 'rename') { try { sessionStorage.setItem('cartrak.renameCar', currentCar()); } catch (e) { /* no storage: the Cars page just opens */ } sel.value = currentCar(); location.hash = '#/cars'; return; } // the Cars page opens the name box
    if (sel.value === 'all') { location.hash = '#/fleet'; return; } setCar(sel.value); location.hash = '#/'; location.reload(); };
  const here = d.cars.find((c) => String(c.id) === currentCar());
  // The role that counts is the one for the car on screen: an owner manages their car, a viewer reads it. The role for the
  // whole installation (people, remote access) stays as siteRole.
  session.me.siteRole = session.me.siteRole || session.me.role;
  session.me.role = session.me.siteRole === 'admin' || (here && here.level === 'owner') ? 'admin' : 'viewer';
  for (const id of ['srch', 'bell', 'help']) document.getElementById(id).hidden = !d.cars.length; // a person with no car yet still sees Help
  document.getElementById('srch').onclick = () => openSearch(session.me.role === 'admin');
  wireGps(session.me.role === 'admin' && d.cars.length > 0);
  if (session.me.role === 'admin') refreshAttention();
  document.getElementById('help').onclick = (e) => { e.preventDefault(); startTour(session); }; // the ? opens the guided tour; the Help page is in More
  refreshBell();
  const note = document.getElementById('carnote');
  note.hidden = !(here && here.theirs);
  note.textContent = here && here.theirs ? `You are looking at ${here.name} as an administrator. It is not your car, and its owner can see that you looked.` : '';
}
