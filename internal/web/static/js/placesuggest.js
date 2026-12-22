import { h, when } from './ui.js';
import { api } from './api.js';

// Spots the car keeps ending trips at that have no name yet: type a name and add them with one tap.
export async function suggestionsCard(reload) {
  const list = await api('/api/place-suggestions').catch(() => []);
  if (!list.length) return null;
  const row = (s) => {
    const name = h('input', { placeholder: 'Name, for example Gym', maxlength: 40, 'aria-label': 'Name for this place', style: 'flex:1 1 10em;min-width:0' });
    const msg = h('span', { class: 'muted', role: 'status' });
    const add = h('button', { class: 'sec', type: 'button', onclick: async () => {
      if (!name.value.trim()) { msg.textContent = 'Type a name first.'; return; }
      add.disabled = true;
      try { await api('/api/named-places', { method: 'POST', body: { name: name.value.trim(), lat: s.lat, lon: s.lon } }); reload(); } catch (e) { msg.textContent = e.message; add.disabled = false; }
    } }, 'Add');
    return h('div', { class: 'row', style: 'flex-wrap:wrap;gap:8px' },
      h('div', { class: 'grow', style: 'flex:1 1 12em;min-width:0' }, h('b', {}, `${s.visits} stops`), h('div', { class: 'muted' }, `Last ${when(s.last)} · `,
        h('a', { href: `https://www.openstreetmap.org/?mlat=${s.lat}&mlon=${s.lon}#map=17/${s.lat}/${s.lon}`, target: '_blank', rel: 'noopener' }, 'See where'))),
      name, add, msg);
  };
  return h('section', { class: 'card' }, h('h2', {}, 'Places you stop at often'),
    h('p', { class: 'muted' }, 'The car ended trips here at least three times in six months, and it has no name yet. Naming it makes trips read "Home → Gym".'), ...list.map(row));
}
