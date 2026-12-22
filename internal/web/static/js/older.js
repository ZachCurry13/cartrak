import { h } from './ui.js';

// Long lists (trips, charging sessions) start with the newest PAGE rows, which is what the server sends at a time.
export const PAGE = 200;

// The button under such a list for the rows before the oldest one shown. load(before) asks for them and draws the list again.
export function olderButton(what, rows, load) {
  const b = h('button', { class: 'sec', type: 'button', onclick: async () => {
    b.disabled = true;
    b.textContent = 'Loading…';
    try { await load(rows[rows.length - 1].startTs); } catch (e) { b.disabled = false; b.textContent = `Could not load them (${e.message}). Try again`; }
  } }, `Show older ${what}`);
  return b;
}
