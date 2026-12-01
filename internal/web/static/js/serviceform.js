import { h, isMetric } from './ui.js';
import { api } from './api.js';
import { moneyInput } from './inputs.js';

// The form for a service visit: what was done (tap the usual jobs, or write your own), what it cost, and when each job is due
// again. Due again fills in from the reminder of the same name, or a common interval; leave it empty for no reminder.

// [name, every miles, every months]: the usual intervals, as a starting point only
export const JOBS = [
  ['Tire rotation', 7500, null], ['New tires', 40000, null], ['Wheel alignment', null, 12], ['Brakes', null, null], ['Brake fluid', null, 36],
  ['Cabin air filter', 20000, 24], ['Wiper blades', null, 12], ['12 V battery', null, 60], ['Coolant', null, null], ['Software update', null, null],
  ['Recall', null, null], ['Inspection', null, 12], ['Repair', null, null], ['Car wash', null, null],
];

const KM = 1.609344;

export function serviceForm({ visit, reminders, cur, places, onSaved }) {
  const chosen = new Set(visit && visit.items ? visit.items : []);
  const custom = h('input', { placeholder: 'Something else…', maxlength: 60, 'aria-label': 'Another job' });
  const costBox = moneyInput({ currency: cur, unit: 'total', label: 'What it cost', value: visit && visit.cost != null ? visit.cost : '' });
  const cost = costBox.input;
  const place = h('input', { placeholder: 'Where (optional)', maxlength: 60, 'aria-label': 'Where', list: 'sf-places', value: visit ? visit.placeName || '' : '' });
  const placeList = h('datalist', { id: 'sf-places' }, ...(places || []).map((p) => h('option', { value: p })));
  const notes = h('textarea', { rows: 2, maxlength: 500, placeholder: 'Notes (optional)', 'aria-label': 'Notes', style: 'width:100%;box-sizing:border-box' }, visit ? visit.notes || '' : '');
  const ymd = (ts) => { const d = new Date(ts * 1000), p = (n) => String(n).padStart(2, '0'); return `${d.getFullYear()}-${p(d.getMonth() + 1)}-${p(d.getDate())}`; };
  const startDay = ymd(visit ? visit.start : Date.now() / 1000);
  const dateBox = h('input', { type: 'date', value: startDay, max: ymd(Date.now() / 1000), required: true, 'aria-label': 'Date of service' });
  const odoBox = h('input', { type: 'number', min: 0, inputmode: 'numeric', placeholder: 'Optional', 'aria-label': `Odometer in ${isMetric() ? 'km' : 'mi'}`, value: visit && visit.odoKm != null ? Math.round(isMetric() ? visit.odoKm : visit.odoKm / KM) : '' });
  const odoStart = odoBox.value;
  const tireOn = h('input', { type: 'checkbox', id: 'sf-tires', checked: true });
  const tireKind = h('select', { 'aria-label': 'Kind of tires' }, h('option', { value: 'allseason' }, 'All-season'), h('option', { value: 'allweather' }, 'All-weather'), h('option', { value: 'summer' }, 'Summer'), h('option', { value: 'winter' }, 'Winter'), h('option', { value: 'other' }, 'Other'));
  const tireBox = h('div', { hidden: true }, h('div', { class: 'row', style: 'gap:8px;flex-wrap:wrap' }, h('label', { for: 'sf-tires', class: 'grow', style: 'flex-basis:14em' }, tireOn, ' Also log them under More, Tires'), tireKind));
  const dueBox = h('div');
  const msg = h('p', { class: 'muted', role: 'status' });
  const dueInputs = new Map();
  const reminderFor = (name) => (reminders || []).find((m) => m.name.toLowerCase() === name.toLowerCase());
  const unit = isMetric() ? 'km' : 'mi';
  function drawDue() {
    tireBox.hidden = !!visit && visit.status === 'logged' || !chosen.has('New tires');
    dueBox.replaceChildren(...[...chosen].map((name) => {
      const job = JOBS.find((j) => j[0] === name), rem = reminderFor(name);
      const miles = rem && rem.everyKm ? Math.round(isMetric() ? rem.everyKm : rem.everyKm / KM) : job && job[1] ? Math.round(isMetric() ? job[1] * KM : job[1]) : '';
      const months = rem && rem.everyDays ? Math.round(rem.everyDays / 30.4) : job && job[2] ? job[2] : '';
      const prev = dueInputs.get(name);
      const d = prev ? prev.d : h('input', { type: 'number', 'data-unit': 'dist', min: 1, inputmode: 'numeric', value: miles, placeholder: unit, style: 'width:6.5em', 'aria-label': `${name} due again in ${unit}` });
      const m = prev ? prev.m : h('input', { type: 'number', 'data-unit': 'months', min: 1, inputmode: 'numeric', value: months, placeholder: 'months', style: 'width:5.5em', 'aria-label': `${name} due again in months` });
      dueInputs.set(name, { d, m });
      return h('div', { class: 'row', style: 'gap:6px;flex-wrap:wrap' }, h('span', { class: 'grow', style: 'flex-basis:9em' }, name), h('span', { class: 'muted' }, 'again in'), d, h('span', { class: 'muted' }, `${unit} or`), m, h('span', { class: 'muted' }, 'months'));
    }));
  }
  const chips = h('div', { class: 'tags' });
  function drawChips() {
    const names = [...new Set([...JOBS.map((j) => j[0]), ...chosen])];
    chips.replaceChildren(...names.map((n) => h('button', { type: 'button', class: `chipbtn${chosen.has(n) ? ' on' : ''}`, 'aria-pressed': String(chosen.has(n)), onclick: () => { if (chosen.has(n)) chosen.delete(n); else chosen.add(n); drawChips(); drawDue(); } }, n)));
  }
  const addCustom = () => { const v = custom.value.trim(); if (v) { chosen.add(v); custom.value = ''; drawChips(); drawDue(); } };
  custom.addEventListener('keydown', (e) => { if (e.key === 'Enter') { e.preventDefault(); addCustom(); } });
  const save = async (status) => {
    const due = [...chosen].map((item) => {
      const x = dueInputs.get(item) || {};
      const d = Number(x.d && x.d.value), m = Number(x.m && x.m.value);
      return { item, everyKm: d > 0 ? (isMetric() ? d : d * KM) : null, everyDays: m > 0 ? Math.round(m * 30.4) : null };
    });
    const body = { status, items: [...chosen], notes: notes.value, cost: cost.value === '' ? null : Number(cost.value), due };
    if (place) body.placeName = place.value;
    if (odoBox.value !== '' && odoBox.value !== odoStart && Number(odoBox.value) >= 0) body.odoKm = isMetric() ? Number(odoBox.value) : Number(odoBox.value) * KM;
    if (dateBox.value && dateBox.value !== startDay) { const [y, m, d] = dateBox.value.split('-').map(Number); body.start = Math.floor(new Date(y, m - 1, d, 12).getTime() / 1000); }
    try {
      if (status !== 'dismissed' && !chosen.size) { msg.textContent = 'Tap what was done, or add your own.'; return; }
      await api(visit ? `/api/service/${visit.id}` : '/api/service', { method: visit ? 'PATCH' : 'POST', body });
      if (status !== 'dismissed' && chosen.has('New tires') && !tireBox.hidden && tireOn.checked) {
        try { await api('/api/tire-sets', { method: 'POST', body: { name: 'New tires', kind: tireKind.value, fromTs: body.start || Math.floor(Date.now() / 1000), note: '' } }); } catch (e) { /* the service is saved; the tire log can be filled in by hand */ }
      }
      onSaved(status);
    } catch (e) { msg.textContent = e.message; }
  };
  drawChips();
  drawDue();
  return h('div', {}, place, placeList,
    h('h3', { style: 'margin:12px 0 6px' }, 'What was done'), chips,
    h('div', { class: 'row', style: 'border:0;padding:0;gap:8px' }, custom, h('button', { type: 'button', class: 'sec sm', onclick: addCustom }, 'Add')),
    h('h3', { style: 'margin:12px 0 6px' }, 'Date of service'), dateBox,
    h('h3', { style: 'margin:12px 0 6px' }, `Odometer (${unit})`), odoBox, tireBox,
    h('h3', { style: 'margin:12px 0 6px' }, 'What it cost'), costBox.el,
    h('h3', { style: 'margin:12px 0 6px' }, 'When each is due again'), h('p', { class: 'muted', style: 'margin:0 0 6px' }, 'Sets your service reminders. Leave empty for no reminder.'), dueBox,
    h('div', { style: 'margin-top:10px' }, notes),
    h('p', { class: 'seg', style: 'margin-top:12px' }, h('button', { type: 'button', class: 'on', onclick: () => save('logged') }, 'Save'),
      visit && visit.status === 'pending' ? h('button', { type: 'button', onclick: () => save('dismissed') }, 'It was not a service visit') : null), msg);
}
