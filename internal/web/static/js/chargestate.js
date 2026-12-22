import { nice } from './ui.js';

// Is the car taking charge? Ford says IN_PROGRESS while charging (a fast charger reports no power at all, so the
// word is the only sign there), older feeds say CHARGING; NOT_READY, PAUSED, FAULT and COMPLETE are not charging.
export function isCharging(x) {
  if ((x.chargeKw || 0) > 0.2) return true;
  const s = String(x.chargeState || '').toUpperCase();
  if (/NOT|PAUSE|COMPLETE|FAULT|STOP/.test(s)) return false;
  return /IN_PROGRESS|CHARGING/.test(s);
}

// Is a cable in the car? DISCONNECTED and NOT_CONNECTED hold the word too.
export const isPlugged = (x) => /connect/i.test(x.plug || '') && !/dis|not/i.test(x.plug || '');
export const plugWord = (x) => (!x.plug ? '' : isPlugged(x) ? 'Plugged in' : 'Not plugged in');
// The charge status in plain words. NOT_READY, which Ford sends for every unplugged car, only means that no charge is under way.
export const chargeWord = (x) => (isCharging(x) ? 'Charging' : !x.chargeState || /^not.?ready$/i.test(x.chargeState) ? 'Not charging' : nice(x.chargeState));
