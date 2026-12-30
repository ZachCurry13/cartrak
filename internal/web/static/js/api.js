import { currentCar } from './car.js';
import { saveAnswer, loadAnswer, forgetOffline } from './offlinestore.js';
import { windowKey } from './offlinekey.js';
import { showOffline, hideOffline } from './offlinebar.js';
import { toast } from './toast.js';
import { noteRequest } from './reqtimes.js';

export class AuthError extends Error {}

// Screens that read secrets, tokens, people or downloads are never kept on the device, and neither is an address that was searched.
const NEVER_KEPT = /^\/api\/(named-places\/search|share|shares|reports|debug|export|backup|restore|security|ford|login|logout|setup|users|people|push|devices|admin|connector|ha|remote|tiles|cars\/[^/]+\/(access|backup))(\/|\?|$)/;

// Changes the person made, which say "Saved" (or "Removed") the same way everywhere. Looking things up, signing in and background reports do not.
const SAVED_POSTS = /^\/api\/(named-places|categories|maintenance|fuel\/fills|time-off|users|cars|reports\/templates|software|devices|push\/prefs|charges|trips\/[^/]+\/(route-choice|distance|extend|close))/;
const NOT_SAVES = /^\/api\/(restore|storage|track|fieldcheck|push\/(unsubscribe|test))/;
const saves = (method, path) => (method === 'PATCH' || method === 'PUT' || method === 'DELETE' ? !NOT_SAVES.test(path) : method === 'POST' && SAVED_POSTS.test(path));

export async function api(path, opts = {}) {
  const init = { credentials: 'same-origin', headers: {}, method: opts.method || 'GET' };
  if (init.method !== 'GET') init.headers['X-Requested-With'] = 'cartrak';
  let units = 'imperial';
  try { if (localStorage.getItem('units') === 'metric') units = 'metric'; } catch (e) { /* storage blocked */ }
  init.headers['X-Units'] = units; // the server writes messages in the units this device uses
  const car = opts.car != null ? String(opts.car) : currentCar(); // opts.car asks about another car (All cars)
  if (car) init.headers['X-Car'] = car;
  if (opts.body !== undefined) {
    init.headers['Content-Type'] = 'application/json';
    init.body = JSON.stringify(opts.body);
  }
  const keep = init.method === 'GET' && !opts.noOffline && !NEVER_KEPT.test(path);
  const prefix = `${car || ''}|${units}|`, key = prefix + path, wkey = keep ? windowKey(prefix, path) : null;
  let r;
  const began = performance.now();
  try {
    r = await fetch(path, init);
    noteRequest(path, performance.now() - began);
  } catch (e) {
    if (!(e instanceof TypeError)) throw e; // fetch() rejects with a TypeError when there is no connection
    if (!keep) throw new Error('You are offline. This needs a connection.');
    const hit = (await loadAnswer(key)) || (wkey && (await loadAnswer(wkey)));
    if (!hit) throw new TypeError('You are offline, and this has not been opened on this device before.'); // still a TypeError: offline.js looks for that
    showOffline(hit.t);
    return hit.v;
  }
  // The server says which car answered. An answer for another car than the one asked about must never be shown or kept.
  const answered = r.headers.get('X-Car-Id');
  if (car && answered && answered !== car) throw new Error(`CarTrak answered for car ${answered}, but car ${car} was asked about. Reload the page.`);
  // 502, 503, 504 and Cloudflare's 52x: the server did not answer, usually because it is restarting after an update. A page
  // asks once more after a moment, then shows what this device kept; a save says so in words.
  if (r.status === 502 || r.status === 503 || r.status === 504 || (r.status >= 520 && r.status <= 527)) {
    if (init.method === 'GET' && !opts.retried) {
      await new Promise((ok) => setTimeout(ok, 2000));
      return api(path, { ...opts, retried: true });
    }
    const hit = keep && ((await loadAnswer(key)) || (wkey && (await loadAnswer(wkey))));
    if (hit) { showOffline(hit.t); return hit.v; }
    throw new Error('CarTrak didn’t answer just now. It may be restarting after an update. Try again in a minute.');
  }
  if (r.status === 401) { forgetOffline(); if (!opts.noAuthRedirect) throw new AuthError('You are signed out. Reload the page to sign in again.'); }
  const text = await r.text();
  let data = null;
  try { data = text ? JSON.parse(text) : null; } catch (e) { data = text; }
  if (!r.ok) throw new Error((data && data.error) || `HTTP ${r.status}`);
  hideOffline();
  if (saves(init.method, path)) toast(init.method === 'DELETE' ? 'Removed' : 'Saved');
  if (keep && data && typeof data === 'object') { saveAnswer(key, data); if (wkey) saveAnswer(wkey, data); }
  return data;
}
