import { h, when, dist } from './ui.js';
import { api } from './api.js';

// When the road estimate is switched on, older trips that were recorded by the car alone are still straight lines. This
// offers to estimate their roads, a few at a time (the routing service is slow on purpose: it is for light use).
export async function routeEstimateBar() {
  const d = await api('/api/trips/estimate-routes').catch(() => null);
  // The trips that could not get a road stay listed, here, until each is fixed or dismissed: they are kept on the server, not only on this page.
  const kept = ((await api('/api/trips/route-problems').catch(() => null)) || {}).items || [];
  if (!d || !d.enabled || (!(d.pending > 0) && !kept.length)) return null;
  const msg = h('span', {}, d.pending > 0 ? `${d.pending} older trip${d.pending === 1 ? ' is' : 's are'} drawn as a straight line.`
    : `${kept.length} trip${kept.length === 1 ? '' : 's'} ${kept.length === 1 ? 'has' : 'have'} no road, so ${kept.length === 1 ? 'it is' : 'they are'} drawn as a straight line.`);
  const btn = h('button', { class: 'sec', hidden: !(d.pending > 0) }, 'Estimate their roads');
  const auto = h('input', { type: 'checkbox', id: 'auto-routes' });
  auto.checked = !!d.auto;
  auto.addEventListener('change', async () => { try { await api('/api/trips/estimate-routes/auto', { method: 'POST', body: { enabled: auto.checked } }); } catch (e) { auto.checked = !auto.checked; } });
  const autoRow = h('label', { for: 'auto-routes', style: 'flex-basis:100%;display:flex;gap:8px;align-items:center;min-height:44px' }, auto, 'Do this by itself in the background, a few at a time');
  const list = h('ul', { class: 'muted', style: 'flex-basis:100%;margin:0;padding-left:18px' });
  // One trip that could not get a road. When a road was found but its length is far from the odometer's, the odometer may have
  // updated late, so the owner can choose the road's length instead.
  const failRow = (f) => {
    const li = h('li', { style: 'list-style:none;margin:10px 0' });
    li.dataset.id = f.id;
    const link = h('a', { href: `#/trip/${f.id}` }, when(f.startTs));
    const pick = (use, km, label) => {
      const b = h('button', { class: 'sec', style: 'min-height:44px;padding:2px 14px', onclick: async () => {
        b.disabled = true;
        try {
          await api(`/api/trips/${f.id}/distance`, { method: 'POST', body: { use } });
          if (use === 'road') li.replaceChildren(`Trip updated to ${dist(km, 1)}, and its road is drawn.`); else await dismiss([f.id]);
        } catch (e) { li.append(` ${e.message}`); b.disabled = false; }
      } }, `${dist(km, 1)} ${label}`);
      return b;
    };
    if (f.odoKm > 0 && f.roadKm > 0) { // both distances are known: one question, one tap
      li.append(h('div', {}, link, ': the odometer says ', h('b', {}, dist(f.odoKm, 1)), ' but the shortest road is ', h('b', {}, dist(f.roadKm, 1)), '. Which is right?'),
        h('div', { class: 'seg' }, pick('odometer', f.odoKm, '(odometer)'), pick('road', f.roadKm, '(road)')));
      return li;
    }
    li.append(h('div', {}, link, `: ${f.why}.`), h('div', { class: 'seg' },
      h('a', { class: 'btn sec', href: `#/trip/${f.id}`, style: 'min-height:44px;padding:2px 14px' }, 'Choose the road'),
      h('button', { class: 'text', style: 'min-height:44px;padding:2px 10px', title: 'Leave this trip as a straight line and stop offering it', onclick: () => dismiss([f.id]) }, 'Dismiss')));
    return li;
  };
  // The owner accepts that these stay a straight line, so they are not offered again.
  async function dismiss(ids) {
    try {
      await api('/api/trips/no-route', { method: 'POST', body: { ids } });
      for (const id of ids) { failed.delete(id); const li = list.querySelector(`li[data-id="${id}"]`); if (li) li.remove(); }
      if (!failed.size) { box.remove(); return; }
      dismissAll.hidden = failed.size < 2;
    } catch (e) { msg.textContent = e.message; }
  }
  const failed = new Map(kept.map((f) => [f.id, f]));
  const dismissAll = h('button', { class: 'sec', hidden: true, onclick: () => dismiss([...failed.keys()]) }, 'Dismiss all');
  const box = h('div', { class: 'banner notice', style: 'display:flex;gap:10px;align-items:center;flex-wrap:wrap' }, msg, btn, autoRow, dismissAll, list);
  list.replaceChildren(...[...failed.values()].map(failRow));
  dismissAll.hidden = failed.size < 2;
  btn.addEventListener('click', async () => {
    btn.disabled = true;
    let left = d.pending, guard = 0;
    failed.clear();
    while (left > 0 && guard++ < 30) {
      msg.textContent = `Estimating… ${left} to go.`;
      const r = await api('/api/trips/estimate-routes?limit=5', { method: 'POST' }).catch(() => null);
      if (r) for (const f of r.failures || []) failed.set(f.id, f);
      if (!r || (r.done === 0 && r.failed > 0 && r.pending >= left)) {
        msg.textContent = failed.size ? 'Some trips could not be estimated, so they stay as a straight line:' : 'The routing service did not answer. Try again later.';
        list.replaceChildren(...[...failed.values()].map(failRow));
        dismissAll.hidden = failed.size < 2;
        btn.hidden = !!failed.size && r && r.pending <= failed.size; btn.disabled = false; return;
      }
      left = r.pending;
    }
    msg.textContent = left > 0 ? `${left} more can be done later.` : failed.size ? 'Done, except these trips, which stay as a straight line:' : 'Done. Open a trip to see its estimated road.';
    list.replaceChildren(...[...failed.values()].map(failRow));
    dismissAll.hidden = failed.size < 2;
    btn.hidden = true;
  });
  return box;
}
