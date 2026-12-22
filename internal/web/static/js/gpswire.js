import { gps } from './gpstoggle.js';
import { toast } from './toast.js';
import { plural } from './format.js';

// The record-GPS switch in the top bar: for an admin only, lit while this phone is recording its location.
export function wireGps(show) {
  const b = document.getElementById('gps');
  b.hidden = !show;
  if (b.dataset.wired) return;
  b.dataset.wired = '1';
  let was = false;
  gps.subscribe((s) => {
    b.classList.toggle('on', s.on);
    b.setAttribute('aria-pressed', String(s.on));
    b.setAttribute('aria-label', s.on ? 'Stop recording GPS from this phone' : 'Record GPS from this phone');
    b.title = s.on ? `Recording GPS: ${plural(s.sent, 'point')} sent` : 'Record GPS from this phone';
    if (s.error && !s.on) toast(s.error);
    if (s.on !== was) { was = s.on; toast(s.on ? 'Recording GPS from this phone. Keep CarTrak open with the screen on.' : 'Stopped recording GPS.'); }
  });
  b.onclick = () => gps.toggle();
}
