import { activeTheme, THEMES } from './seasons.js';
import { playSeason } from './seasonfx.js';

// The seasonal effect plays on Home once a session (bigger on the holiday itself), after the page has drawn.
export function seasonOnHome() {
  const t = activeTheme();
  if (!t) return;
  const mark = `${new Date().toDateString()}|${t.key}`;
  try { if (sessionStorage.getItem('seasonfx') === mark) return; sessionStorage.setItem('seasonfx', mark); } catch (e) { /* play anyway */ }
  setTimeout(() => playSeason(THEMES[t.key][8], t.day), 600);
}
