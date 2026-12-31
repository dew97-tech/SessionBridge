# SessionBridge Desktop UI: design system

Direction: **Crossing**. The app moves chats between two banks (this computer, the backup storage: Google Drive or a server). Calm stone surfaces; one colour of bridge paint.

- **Signature:** the crossing on Home (`.crossing`, `data-state`: checking, unset, offline, synced, moving). The same painted line returns in the restore steps, progress bars and empty states.
- **Colour:** `--accent` is only for the crossing lines, the one primary action per view, and "on" controls. App names use a glyph and text, never their own colour. Danger is crimson, kept well away from the accent hue. Tokens use `light-dark()`; `html[data-theme]` is `system`, `light`, `dark` (Bridge), or a full theme: `daylight`, `editorial`, `slate`, `midnight`, `moss`. A theme sets the same roles, keeps text at 4.5:1 and control edges at 3:1 on every surface, and keeps status hues 30° or more from its accent. Add one in `THEMES` (`app.js`) and `app.css`, and to the browser test.
- **Depth:** surface shifts (`--bg`, `--surface`, `--surface-2`), no card borders. Shadows only on things that float (popover, dialog, sticky action bar).
- **Type:** Schibsted Grotesk (`--font-display` may differ per theme: Source Serif 4 titles in Warm Editorial); IBM Plex Mono for paths and file names only. 12, 13, 14, 16, 20, 26, 34px. Its tabular commas are wide, so `tabular-nums` goes on counts, not on dates.
- **Spacing:** 4px steps. Controls 34px high, 44px on touch. Radius 6, 8, 12; dialogs 16.
- **Motion:** 150ms for colour and press (scale 0.96), 250ms for popovers, dialogs, sliding markers and groups, 400ms for the crossing lines. Closing is faster than opening. Home's staged entrance plays once per launch; other pages fade in 180ms. Chats travel between the banks only while a sync runs. On phones dialogs are bottom sheets (350ms). Anything a person can reverse uses a transition or `slideGroup`, not keyframes. Reduced motion turns all of it off.
- **Wide windows:** pages fill the width by moving what sits further down up beside the rest (`.split`, `.pane`, `.set-groups`), never by only stretching rows. Breakpoints are container queries on `.main`.
- **Phone:** brand and running apps on top, the six pages as a tab bar at the bottom. Lists start within the first screen.
- **Structure:** a row that opens is a real button beside a real checkbox. Filters are `aria-pressed` buttons, not tabs. A closed drawer is `inert`. The browser test fails on any axe violation.
- **Words:** sentence case. "Chat" and "backup", not "session" and "archive". Say what happens next.
