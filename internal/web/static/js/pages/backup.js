import { h, when } from '../ui.js';
import { api } from '../api.js';
import { restoreCard } from '../restorecard.js';
import { storageCard } from '../storagecard.js';
import { backupButton } from '../backupjob.js';

const size = (b) => (b >= 1e9 ? `${(b / 1e9).toFixed(1)} GB` : `${Math.max(1, Math.round(b / 1e6))} MB`);

// A weekly copy kept on the server itself, off until an admin switches it on.
function autoCard(d) {
  const box = h('input', { type: 'checkbox', id: 'auto-backup' });
  box.checked = !!d.auto;
  box.addEventListener('change', async () => { try { await api('/api/backup/auto', { method: 'POST', body: { enabled: box.checked } }); } catch (e) { box.checked = !box.checked; } });
  return h('section', { class: 'card' }, h('h2', {}, 'Weekly copy on the server'),
    h('label', { for: 'auto-backup', style: 'display:flex;gap:8px;align-items:center;min-height:44px;color:var(--text)' }, box, 'Keep a copy by itself every week (the newest four)'),
    h('p', { class: 'muted' }, 'The copies sit in the backups folder beside the database, on the same disk. They protect against a bad update or a damaged file, not against losing the disk, so still download a backup now and then. To use one, copy it off the server and restore it below.'),
    ...(d.autoCopies || []).map((c) => h('div', { class: 'row' }, h('span', { class: 'grow' }, when(c.at)), h('span', { class: 'muted' }, size(c.bytes)))));
}

// Download a copy of everything CarTrak has stored.
export default async function backup(root, _a, session) {
  if (session.me.role !== 'admin') return root.append(h('div', { class: 'banner' }, 'Admins only.'));
  const d = await api('/api/backup/info');
  const link = (href, text, sec) => h('a', { class: `btn${sec ? ' sec' : ''}`, href, download: '' }, text);
  root.append(h('p', {}, h('a', { href: '#/settings' }, '← More')), h('div', { class: 'page-title' }, h('h2', {}, 'Backup')),
    h('section', { class: 'card' }, h('h2', {}, session.cars.length > 1 ? 'This car’s data' : 'Your data'),
      h('p', {}, `CarTrak's database is ${size(d.dbBytes)}${d.firstReading ? `, kept since ${when(d.firstReading)}` : ''}. Nothing is deleted as it ages.`),
      h('p', { class: 'muted' }, 'Most of the size is the raw copy of every reading from Ford. Trips, charging, places, settings and charts are small.'),
      h('p', { class: 'seg' }, backupButton('Download small backup', true), backupButton('Download full backup', false, true)),
      h('p', { class: 'muted' }, 'A backup downloads as a zip, about a tenth of the database\'s size. Restoring reads the zip as it is. ', backupButton('Plain .db file instead', false, true, true)),
      h('p', { class: 'muted' }, 'The small backup leaves out the raw Ford readings, so Car data history for old readings will be empty. A large database can take a while to back up and slows the app meanwhile. Sign-in sessions are never included.'),
      h('p', { class: 'banner' }, 'A backup contains the Ford sign-in of this car. Keep it private, like a password.')),
    autoCard(d),
    session.me.siteRole === 'admin' && session.cars.length > 1 ? h('section', { class: 'card' }, h('h2', {}, 'Every car and every person'),
      h('p', { class: 'muted' }, 'One zip with the people and every car’s database. To restore it, stop CarTrak, replace core.db and each car’s database file in the data folder with the ones in the zip, and start it again. A backup of one car (above) has no accounts.'),
      h('p', { class: 'seg' }, link('/api/backup/site', 'Download everything (all cars)', true)),
      h('p', { class: 'banner' }, 'It contains the password hash of every account and the Ford sign-in of every car. Keep it private.')) : '',
    h('section', { class: 'card' }, h('h2', {}, 'Export to spreadsheets'),
      h('p', { class: 'muted' }, 'Every trip, charging session, named place and service reminder as spreadsheets (CSV) for Excel or Sheets. It is not a backup and cannot be restored. It shows where the car has been, so keep it private.'),
      h('p', { class: 'seg' }, link('/api/export/all.zip', 'Download everything as a zip', true))),
    storageCard(), restoreCard());
}
