# Google Drive backup: design

Status: **built and tested against a stand-in for Google, not yet against Google itself**. Date: 2026-12-31.
The owner still has to create the Google client: see [google-cloud-setup.md](google-cloud-setup.md).

Labels: **[V]** verified (source given). **[I]** inferred. **[U]** unknown, test it first.
`developers.google.com` was not reachable during this work. Facts from Google pages come from search extracts of those pages, not from a full read.

## 1. Decisions

| Question | Decision |
|---|---|
| Does this need a server? | No. The app on each computer talks to Google directly. |
| What does the VPS do? | Nothing for this feature. It stays an optional SFTP destination. |
| Change the tech stack? | No. Go already has the archive, encryption, restore, sync and local web UI parts. |
| OAuth scope | `drive.file` only. |
| Encryption | Always on for Drive. There is no switch to turn it off. |
| Token storage | The operating system keyring. `secrets.json` (0600) is the fallback, with a warning. |
| Active destinations | One at a time in version 1: SFTP or Drive. |

**Assumption:** "back up folders" means the chats of the project folders that the user selects. It does not mean the source code in those folders.

### Why no server

A server would hold the refresh tokens of all users. One break-in would then expose every user. Without a server, there is no central store to steal, and each user's data stays in that user's own Drive.

You need a server later only for one of these: a browser-only web app, backup while the computer is off, or team administration.

## 2. Architecture

```mermaid
flowchart LR
  subgraph PC["User's computer"]
    UI["GUI / TUI / CLI"] --> APP["internal/app"]
    APP --> BR["backup + restore engine"]
    APP --> ST["remote.Store interface"]
    ST --> SFTP["SFTP client (today)"]
    ST --> GD["Drive client (new)"]
    GD --> ENC["encrypt before upload"]
    GD --> AUTH["googleauth (new)"]
    AUTH --> KR["OS keyring"]
  end
  AUTH -->|"sign in, refresh"| GO["Google OAuth"]
  GD -->|"HTTPS, ciphertext only"| DR["User's own Google Drive"]
  SFTP -.-> VPS["User's own server (optional)"]
```

### Code changes

| Place | Change |
|---|---|
| `internal/remote` | Add a `Store` interface: `TestConnection`, `List`, `Upload`, `Download`, `Delete`, `ReadPathMap`, `WritePathMap`. The SFTP `Client` already has these methods. |
| `internal/gdrive` (new) | Drive REST client with `net/http`. It implements `Store` and adds folder calls. |
| `internal/googleauth` (new) | Sign-in, token refresh, revoke, keyring. Uses `golang.org/x/oauth2`, which has PKCE S256 helpers. |
| `internal/googletest` (new) | A stand-in for Google sign-in and Drive, for tests. |
| `internal/browser` (new) | Opens a page in the user's own browser. |
| `internal/config` | `remote.protocol` accepts `gdrive`. Add `remote.drive` with `folder_id`, `folder_name`, `account_id`, `account_email`. Add `Remote.Configured()`. |
| `internal/app` | `remoteClient()` returns a `Store`. Replace each `Remote.Host != ""` check with `Configured()`: `sync.go` (3), `service.go` (1). Add account and folder to `remoteCacheID()`. |
| `cmd/sessionbridge` | `doctor` uses `Configured()`. Add the `drive` commands. |
| `internal/gui` | Drive endpoints and `static/drive.js`: setup, folder choice, sign-in repair. The page "Your server" becomes "Backup storage". |
| `internal/gui/launcher.go` | Do not use `cmd /c start` for the sign-in link. `cmd` reads `&` as a command separator, and an OAuth link contains many. Call `ShellExecute` instead. [I] |

`List`, `Download` and `Delete` use names today. Drive permits two files with one name, so the Drive client must map each name to a file ID.

### Commands and endpoints

```
sessionbridge drive connect | status | folders | mkdir NAME | use FOLDER | passphrase [--generate] | disconnect [--everywhere]
```

`POST /api/drive/connect`, `GET /api/drive/status`, `GET|POST /api/drive/folders`, `POST /api/drive/use`, `POST /api/drive/disconnect`. All use the present `X-SB-Token` check. No endpoint returns a token.

## 3. Google setup (owner, one time)

1. Create one Google Cloud project. Enable the Google Drive API.
2. Create one OAuth client of type **Desktop app**.
3. Request only `https://www.googleapis.com/auth/drive.file`.
4. Publish a home page and a privacy policy on a domain that you own. Verify the domain in Search Console.
5. Set the publishing status to **In production**. Then submit brand verification.

- In **Testing** status, refresh tokens stop after 7 days. [V: Google OAuth docs]
- The 100-user limit applies to unapproved sensitive or restricted scopes. `drive.file` is non-sensitive. [V: Google Cloud Help, Drive scope guide]
- Restricted scopes such as full `drive` need a security assessment. [V: Drive API reference]

### Keep one client ID forever

With `drive.file`, a new client ID cannot see the files that an old client ID made. [V: rclone docs and forum; Google does not document it] If you change the client ID, users lose access in the app to old backups. The files stay in their Drive.

### Where the client ID and secret live

- A desktop app cannot keep a client secret. Google says so and requires PKCE. [V]
- Google's API terms also say that developer credentials may not be embedded in open source projects. [V: 2020 terms; read the current text] This repository is public, so do not commit them.
- Release builds get them from GitHub Actions secrets through `-ldflags`.
- `goBuild` in `internal/update/update.go` builds clones without that flag. Clone builds must read `google-client.json` in the config folder.
- That same file lets a user supply their own client. Tell them that both computers must use the same one.

## 4. Connect flow

```mermaid
sequenceDiagram
  participant U as User
  participant A as SessionBridge
  participant B as Default browser
  participant G as Google
  U->>A: Connect Google Drive
  A->>A: Make state + PKCE verifier. Listen on 127.0.0.1, random port
  A->>B: Open the Google sign-in link
  U->>G: Select account, allow access
  G->>B: Redirect to 127.0.0.1 with code + state
  B->>A: code + state
  A->>A: Check state. Close the listener
  A->>G: code + verifier
  G->>A: access token + refresh token + granted scopes
  A->>A: Check that drive.file is granted
  A->>G: about.get (account ID and email)
  A->>A: Refresh token to keyring. Access token stays in memory
```

Rules:

- Use a separate listener, not the GUI server. The GUI cookie is `SameSite=Strict`, so the browser does not send it on a redirect from Google.
- Accept one callback on one path. Stop after 5 minutes. Compare `state` in constant time.
- Open the user's normal browser. The app window has its own browser profile, so the user is not signed in there.
- Never log the code, the tokens, or the full callback link.
- Save the account ID. If the user reconnects with a different account, stop and ask. This prevents work chats in a personal Drive.

After sign-in, the user selects a folder and sets the backup passphrase.

- On a first computer, the app offers a generated passphrase and tells the user to store it. **Nobody can recover it.**
- On a further computer, the app asks for the passphrase that the user already has. It saves the passphrase only if it opens at least one backup in the folder.

## 5. Drive layout

```
My Drive/
  SessionBridge/                    made by the app, tagged in appProperties
    Personal/                       made by the user in the app
      2026-12-31_10-00_a1b2c3d4.tar.zst.enc
      2026-12-31_10-00_a1b2c3d4.index.enc
      pathmap.enc
    Work/
```

- Drive names contain the date and a random ID. Today's names contain the computer name and the user's note, which Google could read.
- The index file is encrypted. It holds the readable backup name, the manifest, and the SHA-256 hash and size of the encrypted archive. This binds the two files: nobody can swap an archive without the passphrase.
- `appProperties` holds only `sb_kind`, `sb_set` and `sb_format`. No titles, paths or computer names.
- The app finds its folders by tag and ID, not by name. The user can rename or move a folder in Drive.
- If two computers make the root folder at the same time, both use the older one.

### What the folder list shows

The app shows only folders and backups that it made. This is a result of `drive.file` and it is the main privacy benefit: the app cannot read the user's other files.

A folder selected in Google Picker gives access to the folder, not to the files in it. [V: several developer reports; Google does not document it] Thus version 1 has its own folder list and does not use Picker. A later version can use Picker to import single backup files that the user copied to Drive.

## 6. Backup flow

1. The user selects chats or project folders, then a Drive folder. The user can create a folder here.
2. The present backup engine makes the archive. It removes secrets and checks each file. No change.
3. Encrypt the archive and its index with the present format (Argon2id + ChaCha20-Poly1305).
4. Check the free space in Drive (`about.get`).
5. Get file IDs with `files.generateIds`. A retry then uses the same ID and cannot make a duplicate.
6. Upload the archive with a resumable upload in 8 MiB parts. Parts must be a multiple of 256 KB. [V: Drive upload guide]
7. Compare Drive's `sha256Checksum` with the local hash of the encrypted file.
8. Upload the index last. **A backup without an index is incomplete.** The app hides it and moves it to the trash after 24 hours.
9. Move the previous version of the same archive to the trash. The app compares the content, not only the name: two computers with one host name can make different backups in the same minute.
10. Apply retention with the present `prunable` rule. Move old backups to the Drive trash. Do not delete them permanently.

If the connection stops, ask Google how many bytes it has, then continue. If the app closes, start that upload again. The upload link is a secret, so the app does not save it to disk.

## 7. Restore flow

1. On a new computer: connect the same Google account and type the passphrase.
2. The user selects a Drive folder.
3. The app downloads and decrypts the small index files. It shows date, computer, chats and size.
4. The user selects a backup, then all of it or some chats.
5. The user selects the local project folder for each chat, or the path map fills it in.
6. Download to a private cache. Compare the hash with the one in the index, decrypt, and check each file.
7. The present engine does the rest: running-app check, plan, confirmation, conflict rules, quarantine and undo.

One index takes about 43 ms to decrypt (measured on a 2026 cloud machine). 100 new ones take about 4 seconds plus download. The app then uses its cache. Drive cache entries use file ID and hash as the key.

## 8. Sync and errors

Sync uses the same `Store`, so its rules do not change. Read the Google clock from the HTTP `Date` header, not from a test file.

| Condition | Action |
|---|---|
| `invalid_grant` | Stop. Show "Reconnect Google Drive". Automatic sync shows one notice, not one each 30 minutes. |
| 401 | Refresh one time, then retry one time. |
| 429, 403 rate limit, 5xx | Wait with random, growing delay. Maximum 5 attempts. |
| Drive full | Stop before upload. Show the space needed. Never remove backups to make space. |
| Folder in trash or missing | Stop and ask. Do not silently make a new one. |
| Wrong passphrase | Show the backup as locked, as today. |
| Keyring locked in automatic sync | Skip the run. Show one notice, and a new one only after a run without an error. |

## 9. Security

| Threat | Protection | What remains |
|---|---|---|
| Google account break-in | Files are encrypted before upload. | Attacker sees sizes and dates, and can delete files. Keep a local copy. |
| Stolen refresh token | Keyring storage. `drive.file` limits it to app files. Files are encrypted. | Attacker can delete backups until the user revokes access. |
| Malware as the same OS user | None that is complete. | It can read the keyring and the local chats directly. |
| Intercepted sign-in | PKCE, `state`, loopback only, one use. | Low. |
| Another app copies the client ID | Encryption. The user must still allow access. | It could see app files as ciphertext. |
| Weak passphrase | Generated passphrase by default. Minimum 12 characters for Drive. | A user can still select a poor one. |
| Changed or old backup put in Drive | Authenticated encryption, archive hash in the index, `smart` conflict rule. | An old, valid pair can be replayed. The `smart` rule keeps newer local chats. |
| Folder shared by accident | App warns when Drive reports `shared`. | Others get ciphertext only. |
| Bad app update | Release provenance exists, but the updater does not check it. | **Fix before launch.** An update can read tokens and passphrases. |

### User isolation

- Each person signs in to their own Google account. The project owner has no access to user files or tokens.
- On a shared computer, each OS user has a separate config folder and keyring.
- The app stores one account per OS user in version 1.

### Token rules

- Refresh token: keyring only. Fallback: `secrets.json`, 0600, with a visible warning. On Windows, Go cannot set Unix permission bits, so the keyring matters more there.
- Access token: memory only.
- Neither goes into archives, logs, history, job events, error text or the GUI API.

### Disconnect

- **This computer:** delete the local token. Other computers continue.
- **Everywhere:** call Google's revoke endpoint. Google then cancels all tokens for all clients in the project for that user. [V: OAuth desktop guide] All of that user's computers must reconnect.
- Neither action deletes backups.

If a computer is lost: remove SessionBridge in the Google account's connections page. Then change the passphrase. Old backups still open with the old passphrase, so delete them after a new full backup.

## 10. Limits and cost

- Quota is per project and is shared by all users: 1,000,000 units each minute, and 325,000 for each user. [V: Drive quota page]
- From 2027-04-01, Google charges a linked billing account above a daily free amount. The smallest free group is 1,000,000 requests each day. [V: Drive quota page]
- Example [I]: automatic sync runs 48 times each day. With 5 requests per run, one user makes 240 requests. 1,000,000 / 240 gives about 4,100 users, even if every request is in the smallest group.
- Do not link a billing account at the start. Extra requests are then throttled, not billed. [I from secondary sources]
- rclone is retiring its shared client ID in 2026 because of this charge. [V: rclone docs and forum] This is why `google-client.json` must exist from version 1.

## 11. Release

There is no server deployment. The present GitHub release workflow stays the delivery path. Add two repository secrets for the OAuth client and pass them to the build.

| Phase | Content | Done when |
|---|---|---|
| 0. Test Google's behavior | `TestRealGoogle` (build tag `google`) | **Open.** The tests below have answers |
| 1. Prepare (done) | `Store` interface, `Configured()`, encrypted path map | All present tests pass, SFTP works as before |
| 2. Connect (done) | Sign-in, keyring, disconnect | Wrong `state`, missing scope, time-out and wrong account each fail safely |
| 3. Folders and backup (done) | Create, list, select, upload, retention | A stopped upload continues, and a retry makes no duplicate |
| 4. Restore and sync (built) | Folder restore, sync, error table | **Open:** Windows to Drive to Linux works for one real chat of each app |
| 5. Launch | GUI and docs (done), updater provenance check, brand verification | **Open:** security review has no open high finding |

Tests use a local fake Drive server, `internal/googletest`. CI never uses a real Google account.

### Phase 0 tests

1. Sign in on two computers with one client ID and one account. Can computer B list the files from computer A? The whole design depends on "yes". [I: expected]
2. Does a Google Workspace account permit the app? Administrators can block it. [U]
3. Does the keyring work from the systemd user timer on Omarchy? [U]
4. Can the app make a folder with an ID that it got from `files.generateIds`? [I: expected]
5. Can the app read `about.get` storage values with only `drive.file`? The API lists this scope as permitted. [V: discovery document 20261215] Confirm the values.

## 12. A problem that existed before (fixed)

`WritePathMap` (`internal/remote/sftp.go`) uploaded `shared-pathmap.json` as plain text, also when encryption was on.

- Input: `encrypt: true`, pair `D:\Work` and `/home/me/work`.
- Result on the server: readable JSON with both paths.
- Expected: encrypted content. The README says that paths are unreadable on the server.

It is encrypted now. The app still reads old plain files and writes them back encrypted.

## Sources

- [OAuth for desktop apps](https://developers.google.com/identity/protocols/oauth2/native-app)
- [Google OAuth overview and token expiry](https://developers.google.com/identity/protocols/oauth2)
- [Drive scopes](https://developers.google.com/workspace/drive/api/guides/api-specific-auth)
- [Drive uploads](https://developers.google.com/workspace/drive/api/guides/manage-uploads)
- [Drive quotas](https://developers.google.com/workspace/drive/api/guides/quotas)
- [App audience and user limits](https://support.google.com/cloud/answer/15549945)
- [Brand verification](https://developers.google.com/identity/protocols/oauth2/production-readiness/brand-verification)
- [Google APIs terms, 2020](https://developers.google.com/terms/2020)
- [rclone Drive docs](https://rclone.org/drive/) and [its client ID notice](https://forum.rclone.org/t/google-drive-and-google-photos-users-action-required/54005)
- [Picker folder grants](https://www.eghuro.cz/posts/google-drive-file-picker-folder-empty-list/)
- [Drive v3 discovery document](https://www.googleapis.com/discovery/v1/apis/drive/v3/rest)
