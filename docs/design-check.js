// Paste into the browser console on a running CarTrak (any page). Visits every page in dark and light and reports:
//   - the page scrolling sideways,
//   - buttons, links-as-buttons and fields shorter than 38 px,
//   - more than one filled button (see DESIGN.md, rule 9),
//   - text whose contrast is under 4.5:1 (3:1 for large text),
//   - an error, or a word like undefined or NaN on the page (What's new tells of old ones, so it is left out).
// Set the window to the phone size you want first (360 or 411 wide). It takes about three minutes; the result is in window.designCheck.
(async () => {
  const newest = async (path) => { const l = await fetch(path).then((r) => r.json()).catch(() => []); return Array.isArray(l) && l.length ? `/${l[0].id}` : ''; };
  const withId = { trip: await newest('/api/trips?limit=1'), journey: await newest('/api/journeys') }; // these two need one to show
  const routes = Object.keys((await import('/js/routes.js')).routes).filter((p) => withId[p] !== '').map((p) => p + (withId[p] || ''));
  const cx = Object.assign(document.createElement('canvas'), { width: 1, height: 1 }).getContext('2d', { willReadFrequently: true });
  const rgba = (c) => { cx.clearRect(0, 0, 1, 1); cx.fillStyle = '#000'; cx.fillStyle = c; cx.fillRect(0, 0, 1, 1); const d = cx.getImageData(0, 0, 1, 1).data; return [d[0], d[1], d[2], d[3] / 255]; };
  const lum = ([r, g, b]) => { const f = (v) => { v /= 255; return v <= 0.03928 ? v / 12.92 : ((v + 0.055) / 1.055) ** 2.4; }; return 0.2126 * f(r) + 0.7152 * f(g) + 0.0722 * f(b); };
  const over = (t, b) => [0, 1, 2].map((i) => t[i] * t[3] + b[i] * (1 - t[3])).concat([1]);
  const bgOf = (el) => { const st = []; for (let e = el; e; e = e.parentElement) { const c = rgba(getComputedStyle(e).backgroundColor); if (c[3] > 0) st.push(c); if (c[3] >= 1) break; } let b = [0, 0, 0, 1]; for (const c of st.reverse()) b = over(c, b); return b; };
  const out = [];
  for (const theme of ['dark', 'light']) {
    document.documentElement.dataset.theme = theme;
    for (const p of routes) {
      location.hash = '#/' + p;
      await new Promise((r) => setTimeout(r, 900)); // let the page and any color transition settle
      for (let i = 0; i < 20 && /Loading…/.test(document.getElementById('view').innerText); i++) await new Promise((r) => setTimeout(r, 500));
      const v = document.getElementById('view'); // every page draws in a new one
      const seen = (e) => { const r = e.getBoundingClientRect(); return r.width && r.height && !(e.closest('details:not([open])') && !e.closest('summary')); };
      if (document.documentElement.scrollWidth > innerWidth) out.push(`${theme} ${p || 'home'}: scrolls sideways`);
      const stranded = [...v.querySelectorAll('.mfield')].filter((m) => !m.querySelector(':scope > input, :scope > select, :scope > textarea')).length;
      if (stranded) out.push(`${theme} ${p || 'home'}: ${stranded} floating labels without their field`);
      const small = [...v.querySelectorAll('button,.btn,select,input:not([type=checkbox]):not([type=radio]):not([type=hidden]):not([type=range])')].filter((e) => seen(e) && e.getBoundingClientRect().height < 38).length;
      if (small) out.push(`${theme} ${p || 'home'}: ${small} controls under 38 px`);
      const probe = Object.assign(document.createElement('i'), { style: 'background:var(--accent)' });
      v.append(probe);
      const accent = getComputedStyle(probe).backgroundColor;
      probe.remove();
      const filled = [...v.querySelectorAll('button,.btn')].filter((e) => seen(e) && getComputedStyle(e).backgroundColor === accent).map((e) => e.textContent.trim());
      if (filled.length > 1) out.push(`${theme} ${p || 'home'}: ${filled.length} filled buttons (${filled.slice(0, 4).join(', ')})`);
      const wrong = p !== 'changelog' && v.innerText.match(/.{0,30}(undefined|\bNaN\b|\bnull\b|Invalid Date|Something went wrong).{0,40}/);
      if (wrong) out.push(`${theme} ${p || 'home'}: says "${wrong[0].trim()}"`);
      for (const el of v.querySelectorAll('*')) {
        if (![...el.childNodes].some((n) => n.nodeType === 3 && n.textContent.trim())) continue;
        if (!seen(el)) continue;
        const cs = getComputedStyle(el);
        const bg = bgOf(el), fg = over(rgba(cs.color), bg);
        const ratio = (Math.max(lum(fg), lum(bg)) + 0.05) / (Math.min(lum(fg), lum(bg)) + 0.05);
        const fs = parseFloat(cs.fontSize), need = fs >= 24 || (fs >= 18.66 && parseInt(cs.fontWeight) >= 700) ? 3 : 4.5;
        if (ratio < need) out.push(`${theme} ${p || 'home'}: contrast ${ratio.toFixed(2)} on "${el.textContent.trim().slice(0, 30)}"`);
      }
    }
  }
  window.designCheck = [...new Set(out)];
  console.log(window.designCheck.length ? window.designCheck.join('\n') : 'design check: all clean');
})();
