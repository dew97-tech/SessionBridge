// Google Drive as the place for backups. Loaded before app.js; everything here runs after its bootstrap.

const MIN_DRIVE_PASSPHRASE = 12;

// ---- Words for the place in use, so the rest of the page does not need to know which one it is

function usesDrive() {
  return state.config?.remote?.protocol === 'gdrive';
}
function placeWord(drive, server, none) {
  return usesDrive() ? drive : serverConfigured() ? server : none;
}
function placeName() { return placeWord('Google Drive', 'your server', 'your backup storage'); }
function placeCap() { return placeWord('Google Drive', 'Your server', 'Backup storage'); }
function placeOn() { return placeWord('in Google Drive', 'on your server', 'in your backup storage'); }

function renderPlaceWords() {
  const words = { cap: placeCap, on: placeOn };
  document.querySelectorAll('[data-place]').forEach(el => { el.textContent = (words[el.dataset.place] || placeName)(); });
}

// ---- Backup storage page

let storageTab = ''; // the kind the user is looking at; empty follows the settings

function shownStorage() {
  if (storageTab) return storageTab;
  if (serverConfigured()) return usesDrive() ? 'gdrive' : 'sftp';
  return state.drive?.available ? 'gdrive' : 'sftp';
}

function renderStorage() {
  renderPlaceWords();
  const drive = shownStorage() === 'gdrive';
  for (const [id, on] of [['kindDriveBtn', drive], ['kindServerBtn', !drive]]) {
    const b = document.getElementById(id);
    b.classList.toggle('active', on);
    b.setAttribute('aria-pressed', String(on));
  }
  document.getElementById('drivePanel').classList.toggle('hidden', !drive);
  document.getElementById('serverPanel').classList.toggle('hidden', drive);
  document.getElementById('testRemoteBtn').disabled = drive && !(usesDrive() && serverConfigured());
  if (drive) renderDrivePanel();
}

document.getElementById('kindDriveBtn').onclick = () => { storageTab = 'gdrive'; renderStorage(); };
document.getElementById('kindServerBtn').onclick = () => { storageTab = 'sftp'; renderStorage(); };

function renderDrivePanel() {
  const el = document.getElementById('drivePanel');
  const d = state.drive || {};
  const r = state.config?.remote || {};
  if (!d.connected) {
    el.innerHTML = `
      <div class="server-section">
        <div class="server-section-title">Keep your backups in your own Google Drive</div>
        <ul class="plain-points">
          <li>No server needed. Every computer that signs in to the same Google account can sync.</li>
          <li>Backups are encrypted on this computer first. Google can’t read your chats.</li>
          <li>SessionBridge can only see files it made itself, not the rest of your Drive.</li>
        </ul>
        ${d.available ? '' : `<div class="warn-banner">${ICO.warn}<div>This copy of SessionBridge can’t sign in to Google yet. Use a released build, or put your own <code>google-client.json</code> in the SessionBridge config folder.</div></div>`}
      </div>
      <div class="server-foot"><button id="driveConnectBtn" class="btn btn-primary" type="button"${d.available ? '' : ' disabled'}>Connect Google Drive</button></div>`;
    document.getElementById('driveConnectBtn').onclick = connectDrive;
    return;
  }
  const inUse = usesDrive() && serverConfigured();
  el.innerHTML = `
    ${inUse ? `<div class="server-enable-row">
      <label class="server-toggle">
        <input type="checkbox" class="switch" role="switch" id="driveEnabled"${r.enabled ? ' checked' : ''}>
        <span><strong>Upload to Google Drive when backing up</strong><small class="muted">Copies each backup to your Drive folder</small></span>
      </label>
      <span id="driveBadge" class="remote-status-slot" role="status"></span>
    </div>` : ''}
    <div class="server-section">
      <div class="server-section-title">Account</div>
      <div class="drive-fact"><span>${esc(d.email)}</span><button id="driveDisconnectBtn" class="btn btn-secondary" type="button">Disconnect…</button></div>
      ${d.token_in_file ? `<div class="warn-banner">${ICO.warn}<div>This computer has no system keyring, so the Google sign-in is kept in a file that only your user account can read.</div></div>` : ''}
    </div>
    <div class="server-section">
      <div class="server-section-title">Backup folder</div>
      <div class="drive-fact"><span>${inUse ? esc(d.folder_name) : '<span class="muted">Not in use for backups</span>'}</span>
        <button id="driveFolderBtn" class="btn ${inUse ? 'btn-secondary' : 'btn-primary'}" type="button">${inUse ? 'Change folder…' : 'Choose folder…'}</button></div>
      <span class="field-hint muted">You can rename or move the folder in Google Drive. SessionBridge keeps finding it.</span>
    </div>
    ${inUse ? `<div class="server-section">
      <div class="server-section-title">Encryption and cleanup</div>
      <p class="muted">Backups in Google Drive are always encrypted with your backup passphrase.</p>
      <label class="field-group drive-keep">
        <span class="field-label-text">Backups to keep</span>
        <input type="number" id="driveKeepLast" value="${Number(r.keep_last) || 0}" min="0">
        <span class="field-hint muted">0 keeps all. A backup holding a chat’s newest copy is never removed. Old ones go to the Drive trash.</span>
      </label>
    </div>` : ''}`;
  document.getElementById('driveDisconnectBtn').onclick = openDriveDisconnect;
  document.getElementById('driveFolderBtn').onclick = openDriveFolder;
  if (inUse) {
    document.getElementById('driveEnabled').onchange = e => saveDriveSetting({ enabled: e.target.checked });
    document.getElementById('driveKeepLast').onchange = e => saveDriveSetting({ keep_last: Math.max(0, parseInt(e.target.value, 10) || 0) });
  }
}

function takeStorage(res) {
  state.config = res.config;
  state.secrets = res.secrets;
  if (res.drive) state.drive = res.drive;
  renderRemoteForm();
}

async function saveDriveSetting(change) {
  const remote = Object.assign({}, state.config.remote, change);
  try {
    takeStorage(await api('/api/config', { method: 'POST', body: { config: Object.assign({}, state.config, { remote }) } }));
    notify('Saved.', 'ok');
    loadSyncStatus();
  } catch (err) {
    notify(err.message, 'err');
    renderDrivePanel();
  }
}

async function testDrive() {
  const btn = document.getElementById('testRemoteBtn');
  const badge = document.getElementById('driveBadge');
  btn.disabled = true;
  setBtnLabel(btn, 'Testing…');
  try {
    const res = await api('/api/remote/test', { method: 'POST' });
    badge.innerHTML = `<span class="inline-status ${res.writable ? 'inline-status-ok' : 'inline-status-warn'} num">Connected · ${res.latency_ms} ms · ${res.writable ? 'writable' : 'read-only'}</span>`;
  } catch (err) {
    badge.innerHTML = `<span class="inline-status inline-status-err">${esc(err.friendly?.summary || err.message)}</span>`;
  } finally {
    btn.disabled = false;
    setBtnLabel(btn, 'Test connection');
  }
}

// ---- Setting it up

function openStorageChoice() {
  const can = !!state.drive?.available;
  showModal('Where should your chats be kept?', `
    <div class="place-choice">
      <button id="choiceDriveBtn" class="place-card" type="button"${can ? '' : ' disabled'}><strong>Google Drive</strong><span>In your own Drive, encrypted. Sign in and you are done.</span></button>
      <button id="choiceServerBtn" class="place-card" type="button"><strong>Your own server</strong><span>Any computer you can reach over SSH, such as a VPS.</span></button>
    </div>
    ${can ? '' : '<p class="muted">This copy of SessionBridge can’t sign in to Google yet. A released build can.</p>'}
  `, [{ label: 'Not now', cls: 'btn-ghost', onClick: closeModal }]);
  document.getElementById('choiceDriveBtn').onclick = () => (state.drive?.connected ? openDriveFolder() : connectDrive());
  document.getElementById('choiceServerBtn').onclick = openSetupWizard;
}

function driveFailed(error) {
  showModal(error.summary, error.hint ? `<p>${esc(error.hint)}</p>` : '<p>Nothing was changed.</p>', [
    { label: 'Close', cls: 'btn-ghost', onClick: closeModal },
    { label: 'Try again', cls: 'btn-primary', onClick: connectDrive },
  ]);
}

// Signs in, also when a saved sign-in has ended. The Google page opens in the user's own browser.
async function connectDrive() {
  let open = true; // whether this dialog still waits for the answer
  showModal('Sign in with Google', `
    <p>Finish signing in in your browser, then come back here.</p>
    <p id="driveLink" class="muted" role="status">Opening your browser…</p>
    <p class="muted">Google asks whether SessionBridge may use “specific files” in your Drive. That covers only files SessionBridge makes.</p>
  `, [{ label: 'Cancel', cls: 'btn-ghost', onClick: () => { open = false; closeModal(); } }]);
  const link = document.getElementById('driveLink');
  let job;
  try {
    job = await api('/api/drive/connect', { method: 'POST', body: {} });
  } catch (err) {
    if (open) driveFailed({ summary: err.message });
    return;
  }
  const es = new EventSource(`/api/jobs/${encodeURIComponent(job.job_id)}/events`);
  es.onerror = () => {
    es.close();
    if (open && link.isConnected) driveFailed({ summary: 'Lost contact with SessionBridge.' });
  };
  es.onmessage = ev => {
    const snap = JSON.parse(ev.data);
    const page = snap.progress?.stage === 'SignIn' ? snap.progress.label : '';
    if (page && link.isConnected && !link.dataset.page) {
      link.dataset.page = page;
      link.innerHTML = 'Did no page open? <button id="driveCopyLink" class="link-btn" type="button">Copy the link</button> and paste it into your browser.';
      document.getElementById('driveCopyLink').onclick = async () => {
        try { await navigator.clipboard.writeText(page); notify('Link copied.', 'ok'); } catch { notify('Could not copy the link.', 'err'); }
      };
    }
    if (!snap.done) return;
    es.close();
    const waiting = open && link.isConnected;
    if (snap.error) {
      if (waiting) driveFailed(snap.error);
      return;
    }
    takeStorage(snap.result);
    if (usesDrive() && serverConfigured()) {
      if (waiting) closeModal();
      notify('Signed in to Google Drive.', 'ok');
      loadSyncStatus();
    } else if (waiting) {
      openDriveFolder();
    }
  };
}

// Folder and passphrase in one step. A first computer gets a strong passphrase to keep; a further one
// is asked for the passphrase it already has.
async function openDriveFolder() {
  showModal('Choose a backup folder', '<p class="muted" role="status">Looking in your Google Drive…</p>', [{ label: 'Cancel', cls: 'btn-ghost', onClick: closeModal }]);
  const wait = document.querySelector('#modalBody [role=status]');
  let folders, suggested = '';
  try {
    folders = (await api('/api/drive/folders')).folders || [];
    if (!folders.length && !state.secrets?.has_archive_passphrase) suggested = (await api('/api/passphrase/new', { method: 'POST' })).passphrase;
  } catch (err) {
    if (wait.isConnected) driveFailed(err.friendly || { summary: err.message });
    return;
  }
  if (!wait.isConnected) return;
  const saved = !!state.secrets?.has_archive_passphrase;
  const current = state.drive?.folder_id;
  const picked = folders.find(f => f.id === current) || folders[0];
  const field = `<label class="field-label" for="drivePass">Backup passphrase</label>
    <span class="input-group"><input id="drivePass" class="grow${suggested ? ' mono-input' : ''}" type="${suggested ? 'text' : 'password'}" value="${esc(suggested)}" autocomplete="off" spellcheck="false" aria-describedby="drivePassHint">
    ${suggested ? '<button id="drivePassCopy" class="btn btn-secondary" type="button">Copy</button>' : ''}</span>`;
  const passphrase = suggested ? `${field}
      <p id="drivePassHint" class="muted">You need it on every computer. Keep this one, or type your own (at least ${MIN_DRIVE_PASSPHRASE} characters).</p>
      <label class="check-inline"><input type="checkbox" id="drivePassKept"> <span>I saved it somewhere safe. Nobody can recover it.</span></label>`
    : saved ? `<details class="home-details" id="drivePassMore"><summary>Use a different passphrase</summary>${field}
      <p id="drivePassHint" class="muted">Backups made with the old passphrase only open with the old one.</p></details>`
    : `${field}<p id="drivePassHint" class="muted">Type the passphrase you use on your other computer.</p>`;
  showModal('Choose a backup folder', `
    <fieldset class="folder-pick"><legend class="field-label">Folder in Google Drive</legend>
      ${folders.map(f => `<label class="check-inline"><input type="radio" name="driveFolder" value="${esc(f.id)}"${f === picked ? ' checked' : ''}> <span>${esc(f.name)}${f.shared ? ' <span class="inline-status-warn">Shared with others</span>' : ''}</span></label>`).join('')}
      <label class="check-inline"><input type="radio" name="driveFolder" value=""${picked ? '' : ' checked'}> <span>New folder</span></label>
      <input id="driveNewName" type="text" maxlength="100" aria-label="Name of the new folder" value="${folders.length ? '' : 'My chats'}" placeholder="Folder name">
    </fieldset>
    ${passphrase}
    <div id="driveFolderErr" class="form-inline-err hidden" role="alert"></div>
  `, [
    { label: 'Cancel', cls: 'btn-ghost', onClick: closeModal },
    { label: 'Use this folder', id: 'driveUseBtn', cls: 'btn-primary', onClick: useDriveFolder },
  ]);
  const name = document.getElementById('driveNewName');
  const syncName = () => name.classList.toggle('hidden', !!document.querySelector('[name=driveFolder]:checked').value);
  document.querySelectorAll('[name=driveFolder]').forEach(x => { x.onchange = () => { syncName(); if (!x.value) name.focus(); }; });
  syncName();
  const copy = document.getElementById('drivePassCopy');
  if (copy) copy.onclick = async () => {
    try { await navigator.clipboard.writeText(document.getElementById('drivePass').value); notify('Passphrase copied.', 'ok'); } catch { notify('Could not copy it. Select the text instead.', 'err'); }
  };
}

async function useDriveFolder() {
  const err = document.getElementById('driveFolderErr');
  const fail = (msg, focus) => {
    err.innerHTML = `${ICO.danger}<span>${esc(msg)}</span>`;
    err.classList.remove('hidden');
    if (focus) {
      focus.closest('details')?.setAttribute('open', '');
      focus.focus();
    }
  };
  err.classList.add('hidden');
  const choice = document.querySelector('[name=driveFolder]:checked');
  const name = document.getElementById('driveNewName');
  const pass = document.getElementById('drivePass');
  const kept = document.getElementById('drivePassKept');
  if (!choice.value && !name.value.trim()) return fail('Give the new folder a name.', name);
  if (!pass.value && !state.secrets?.has_archive_passphrase) return fail('Enter the backup passphrase.', pass);
  if (pass.value && [...pass.value].length < MIN_DRIVE_PASSPHRASE) return fail(`Use at least ${MIN_DRIVE_PASSPHRASE} characters.`, pass);
  if (kept && !kept.checked) return fail('Save the passphrase first, then tick the box.', kept);

  const btn = document.getElementById('driveUseBtn');
  btn.disabled = true;
  btn.textContent = 'Checking…';
  try {
    if (!choice.value) {
      const made = await api('/api/drive/folders', { method: 'POST', body: { name: name.value } });
      choice.value = made.id; // a second try uses it instead of making another
      choice.nextElementSibling.textContent = made.name;
      name.classList.add('hidden');
    }
    const body = { folder_id: choice.value };
    if (pass.value) body.passphrase = pass.value;
    const res = await api('/api/drive/use', { method: 'POST', body });
    storageTab = '';
    takeStorage(res);
    closeModal();
    if (res.chosen.locked) notify(`${plural(res.chosen.locked, 'backup there was', 'backups there were')} made with another passphrase and can’t be opened here.`, 'err');
    else notify('Google Drive is ready. Click “Sync now” on Home whenever you like.', 'ok');
    loadSyncStatus();
    loadRemoteList();
  } catch (e) {
    btn.disabled = false;
    btn.textContent = 'Use this folder';
    const text = e.friendly ? [e.friendly.summary, e.friendly.hint].filter(Boolean).join(' ') : e.message;
    fail(text, /passphrase/i.test(text) ? pass : null);
  }
}

function openDriveDisconnect() {
  const go = everywhere => async () => {
    document.querySelectorAll('#modalFoot button').forEach(b => { b.disabled = true; });
    try {
      takeStorage(await api('/api/drive/disconnect', { method: 'POST', body: { everywhere } }));
      closeModal();
      notify('Google Drive is disconnected. Your backups are still there.', 'ok');
      loadSyncStatus();
      loadRemoteList();
    } catch (err) {
      document.querySelectorAll('#modalFoot button').forEach(b => { b.disabled = false; });
      notify(err.message, 'err');
    }
  };
  showModal('Disconnect Google Drive?', `
    <p>Your chats and the backups in Google Drive are kept.</p>
    <p><strong>This computer</strong> forgets the sign-in here. Other computers carry on.</p>
    <p><strong>Everywhere</strong> ends SessionBridge’s access at Google, so all your computers must sign in again. Choose this if you lost a computer.</p>
  `, [
    { label: 'Cancel', cls: 'btn-ghost', onClick: closeModal },
    { label: 'Everywhere', cls: 'btn-danger', onClick: go(true) },
    { label: 'This computer', cls: 'btn-primary', onClick: go(false) },
  ]);
}
