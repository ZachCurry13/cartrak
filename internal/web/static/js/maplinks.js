import { h } from './ui.js';

// Links that open a spot in the phone's own map app: Google Maps everywhere, Apple Maps on Apple devices.
// Nothing is sent anywhere until the link is tapped.
export const googleMapsUrl = (lat, lon) => `https://www.google.com/maps?q=${lat},${lon}`;
export const directionsUrl = (lat, lon) => `https://www.google.com/maps/dir/?api=1&destination=${lat},${lon}&travelmode=driving`;
// A whole route in Google Maps: the first point is the start, the last the destination and any between are stops, in order.
// Google takes up to nine stops between a start and a destination, so a longer route (ten customers and the way home) becomes
// several links that carry on from where the one before ended. Points are [lat, lon]. With fromHere the first link has no start of its
// own: Google begins at "Your location", so the start is not one of its stops and nine businesses plus the way home fit in one link.
export function routeUrls(points, { fromHere = false, avoid = '' } = {}) {
  const ll = (p) => `${p[0].toFixed(6)},${p[1].toFixed(6)}`;
  // A route that ends where it began (back to the car): Google Maps drops a destination that is exactly the start, so the way home
  // is never shown. Moving it a few meters keeps it as a stop of its own.
  if (points.length > 2 && points[points.length - 1][0] === points[0][0] && points[points.length - 1][1] === points[0][1]) {
    points = [...points.slice(0, -1), [points[0][0] + 0.00004, points[0][1] + 0.00004]];
  }
  const urls = [];
  const link = (origin, rest) => {
    const q = new URLSearchParams({ api: '1' });
    if (origin) q.set('origin', ll(origin));
    q.set('destination', ll(rest[rest.length - 1]));
    q.set('travelmode', 'driving');
    if (avoid) q.set('avoid', avoid); // "highways": Google takes the back roads
    if (rest.length > 1) q.set('waypoints', rest.slice(0, -1).map(ll).join('|'));
    urls.push(`https://www.google.com/maps/dir/?${q}`);
  };
  let from = 0;
  if (fromHere && points.length > 1) { link(null, points.slice(1, 11)); from = 10; }
  for (; from < points.length - 1; from += 10) {
    const part = points.slice(from, from + 11);
    link(part[0], part.slice(1));
  }
  return urls;
}
export const appleMapsUrl = (lat, lon) => `https://maps.apple.com/?daddr=${lat},${lon}&dirflg=d`;
const apple = () => /iPhone|iPad|iPod|Macintosh/.test(navigator.userAgent);

// Buttons for one place. `what` is how to refer to it: "the car", "where it ended".
export function mapButtons(lat, lon, what = 'the car') {
  const link = (href, text) => h('a', { class: 'btn sec', href, target: '_blank', rel: 'noopener' }, text);
  return h('p', { class: 'seg', style: 'margin:8px 0 0' },
    link(googleMapsUrl(lat, lon), 'Open in Google Maps'),
    link(directionsUrl(lat, lon), `Directions to ${what}`),
    apple() ? link(appleMapsUrl(lat, lon), 'Open in Apple Maps') : null);
}
