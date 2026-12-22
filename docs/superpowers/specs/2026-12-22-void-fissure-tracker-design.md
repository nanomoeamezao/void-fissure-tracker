# Void Fissures for Windows

Approved design · 22 December 2026

## Purpose

Tell the player when a Void Fissure or Void Storm they want to play appears. Give them one place to see what they can run right now. **The tracker must never wake the PC under any circumstances.** Starting the app or returning from sleep must stay quiet, even with many matches.

The player chose a Go application that lives in the Windows notification area. They want a compact view like Warframe Hub, a separate filter screen and independent settings for Normal, Steel Path and Void Storms. The examples below are the initial watchlist. They remain editable.

## Approaches

| Approach | Benefit | Cost |
| --- | --- | --- |
| Go tray app, chosen | One local executable with its own window, background checks and Windows notifications. Can observe sleep and resume directly. | Needs Windows tray, notification and window integration. |
| Firefox extension | The player's browser usually runs all day. A toolbar popup could reuse those browser resources. | The installed Firefox release needs Mozilla signing for permanent installation and updates, even for private distribution. |
| Tenno Tools userscript | Could reuse an existing tracker and its open tab. | Depends on that page staying active and on its implementation remaining compatible. Keep as a possible later project. |

Keep the saved watchlist independent of Go and Windows so a future userscript could read the same format.

## What the player sees

The latest [interactive mockup](../fissures-text-only.html) shows both screens with sample data. Its preview controls, simulated notification and surrounding page are only for design review. The description here stands on its own.

**Active** opens first. Three adjacent columns read **Normal**, **Steel Path**, **Void Storms**, in that order. Each shows every active match in that category exactly once. Keep the total on the Active tab. Omit column counts, the footer and all in-app icons on both screens. Keep standard checkboxes and the Windows tray icon. Use the preview's dark colors, thin dividers and compact rows.

| Normal | Steel Path | Void Storms |
| --- | --- | --- |
| **Belenus** (Void) | **Tuvul Commons** (Zariman) | **Lu-Yan** (Veil) |
| Neo · Defense · 34:02 | Omnia · Void Cascade · 08:36 | Axi · Survival · 50:31 |

On each row, put the node in bold with its region in muted text. Place the color-coded tier name and mission type underneath. Align time remaining to the right. Sort by tier from Lith through Meso, Neo, Axi, Requiem and Omnia, with expiry breaking ties. Show unknown tiers last. Count down once per second while visible, include hours if necessary and highlight the final ten minutes. Remove expired rows even between network updates. An empty column reads “No active matches” after a successful check. Distinguish initial loading and failed checks from an empty result. Allow scrolling and keep all three columns readable at desktop sizes.

**Filters** has two lists side by side, **Mission types** and **Nodes**. Both use the same three category columns. Each available cell is an independent checkbox. Use a dash for an inapplicable category. Show the region beside every node name. Keep the initial rows and additional selected rows visible. Include “Show more” and “Show fewer” for the rest. A single case-insensitive search covers mission types, nodes and regions in the full catalog, including entries without an active fissure. Support plain and typographic apostrophes in search.

**Proposed checkbox availability.** Offer Normal and Steel Path for each playable non-Railjack node, and only Void Storms for Railjack nodes. Enable a mission type in every category represented by its nodes. For example, Survival supports all three categories. Keep selections independent of the current rotation. This broad catalog may include combinations that never spawn. Only an actual event can trigger an alert.

### First run

| Watch | Normal | Steel Path | Void Storms |
| --- | --- | --- | --- |
| Alchemy, Disruption, Void Cascade | On | On | — |
| Defense | Off | Off | Off |
| Belenus, Ani, Mot | On | On | — |
| Luckless Expanse, Enkidu Ice Drifts, Fenton's Field, Lu-Yan | — | — | On |

Each listed name gets its own row. All other checkboxes start off. In each category, a fissure matches if its exact node **or** its mission type is checked. An unchecked cell supplies no match and never overrides another check. Defense covers the Defense type only. Mobile Defense and Convoy are distinct. All tiers qualify.

For example, Belenus remains visible with Defense off. Turning on Normal Defense adds other Normal Defense missions and leaves Steel Path unchanged. Selecting Tuvul Commons alone excludes Fornax. Selecting Void Cascade covers both. One event that matches two checks still produces one row and at most one alert.

## Sleep and wake

The no-wake requirement takes precedence over every feature, including refresh schedules, retries, alerts and automatic startup. It applies whether the window is open or the app is in the tray. There is no setting to override it.

- Use ordinary in-process timers while awake. Never request a [wake timer](https://learn.microsoft.com/en-us/windows/win32/api/synchapi/nf-synchapi-setwaitabletimer), a [scheduled task that wakes the computer](https://learn.microsoft.com/en-us/windows/win32/taskschd/tasksettings-waketorun), a background wake trigger or a scheduled notification. Send immediate local alerts only. Optional startup runs at user sign-in.
- Never prevent sleep, request the display to turn on, or change Windows, firmware or device power settings. Check the behavior of libraries and helper processes too.
- On suspend, pause polling, retries, countdowns and notification delivery. Cancel pending work without delaying sleep. Discard old responses and queued alerts even if a timer is overdue when Windows resumes. The no-wake requirement holds even if the app misses a suspend message.
- I propose keeping the tracker paused if Windows wakes for maintenance. An [automatic resume](https://learn.microsoft.com/en-us/windows/win32/power/pbt-apmresumeautomatic) alone does not establish user presence. Resume when Windows reports an [interactive return](https://learn.microsoft.com/en-us/windows/win32/power/pbt-apmresumesuspend) or the user unlocks the PC or opens the tracker after sleep. Perform one silent refresh and restart the regular interval. Skip all missed polling cycles.

## Notification behavior

The player chose alerts for new arrivals only. Use the same matching function for the list and alerts. Displaying an existing match never triggers an alert.

- On launch and whenever tracking resumes, establish a fresh baseline with the first successful snapshot. Record **all** currently active event IDs, including hidden ones. Show the matching rows silently. Failed checks cannot establish the baseline. Discard in-flight responses from before resume.
- During continuous tracking, notify once for each matching event that becomes active after the baseline. The identity is its worldstate event ID. A later rotation at the same node has a new ID and may alert again. Two simultaneous events at the same node with different IDs remain distinct.
- Check time bounds before recording an active event. A future record becomes eligible at activation. Keep seen IDs through expiry even if an event disappears briefly. A changed countdown, an unchanged response, opening the window or changing a filter never replays an alert.
- If the network fails while the PC is awake, I propose checking for new arrivals on reconnect. Suppress repeats and skip expired events. Alert for still-active matches that started after the last good snapshot. Use the server snapshot time to reject late records that were already running at that cutoff. A resume always takes precedence and starts a silent baseline.
- Proposed alert text uses the category and tier in the title, then node, region, mission and remaining time. For example, **Steel Path · Omnia** followed by **Tuvul Commons (Zariman) · Void Cascade · 42 min left**. Use Windows desktop notifications with the user's system settings. No reminders, expiry alerts or minimum time threshold.

## Proposed implementation choices

These details are design recommendations for review. The choice of Go and the visible behavior above came from the discussion.

### Desktop and storage

- A single per-user Windows executable runs the tracker in Go. Use a native tray menu and one local window backed by the installed [WebView2 runtime](https://learn.microsoft.com/en-us/microsoft-edge/webview2/concepts/distribution). Ship the UI assets with the executable. No hosted service or browser tab is needed. Go owns data, timing, matching and notifications even with the window closed.
- Manual launch opens Active. Closing the window returns to the tray. Clicking the tray icon opens Active. The tray menu offers Open, Start with Windows and Quit. Start with Windows is opt-in and starts hidden. A second launch opens the running instance to avoid duplicate polling and alerts. Quit stops the tracker.
- Observe [Windows power events](https://learn.microsoft.com/en-us/windows/win32/power/pbt-apmresumeautomatic) for wake handling. Keep tray and notification registration per user. Do not require administrator privileges for normal use.
- Save each change immediately in versioned JSON under `%APPDATA%\VoidFissures\`. Store the selected canonical mission keys and node IDs separately for each category. Keep startup settings separate from those selections. Refresh the current list immediately. Preserve empty selections across restarts. Replace files atomically, preserve unreadable settings and show a clear error if load or save fails. Never silently overwrite existing settings with defaults.

### Event source and catalog

Poll [Warframe's public PC worldstate](https://api.warframe.com/cdn/worldState.php) when tracking starts or resumes and about once per minute while tracking is active. Respect longer cache and retry instructions. Use bounded requests, one in flight at a time and back off on repeated failure. The app needs no account, game process or screen access.

| Source | Category | Tier | Mission |
| --- | --- | --- | --- |
| `ActiveMissions` | Steel Path when `Hard` is true, otherwise Normal | `Modifier` | Resolve `MissionType`, falling back to node data |
| `VoidStorms` | Void Storms | `ActiveMissionTier` | Resolve by Railjack node ID |

Read `_id.$oid`, `Node`, `Activation` and `Expiry` from both collections. Parse the nested millisecond timestamps and the top-level `Time` in seconds as UTC. Map `VoidT1` through `VoidT6` to the tier order above. Accept events during the half-open interval from activation through just before expiry.

Bundle a versioned English catalog based on [WFCD nodes](https://github.com/WFCD/warframe-worldstate-data/blob/master/data/solNodes.json) and [mission types](https://github.com/WFCD/warframe-worldstate-data/blob/master/data/missionTypes.json), including the [upstream notice](https://github.com/WFCD/warframe-worldstate-data/blob/master/LICENSE). Cover playable nodes across the Star Chart and Railjack, including ones outside the initial list. Exclude non-mission entries such as relays. Unify equivalent mission identifiers, including `MT_ARTIFACT` and `MT_DISRUPTION` for Disruption. Keep exact node matching independent of capitalization, localization and display names. If a node is unknown, show its raw ID when its mission type matches. Preserve recognizable node matches even if the type is unknown. Avoid guessing missing data.

Verified identifiers for initial selections and regression tests follow.

| Nodes in order | Worldstate IDs in order |
| --- | --- |
| Belenus, Ani, Mot | `SolNode408`, `SolNode405`, `SolNode409` |
| Luckless Expanse, Enkidu Ice Drifts | `CrewBattleNode515`, `CrewBattleNode521` |
| Fenton's Field, Lu-Yan | `CrewBattleNode531`, `CrewBattleNode542` |
| Tuvul Commons, Cambire, Apollo | `SolNode232`, `SolNode718`, `SolNode308` |

On a failed, malformed or older snapshot keep last good data until individual events expire. Show a temporary inline warning with the last successful check when available. Skip malformed records without losing valid ones. Distinguish missing collections from valid empty arrays. Clear the warning on recovery. Keep the normal screens free of status text.

### Prior art

[Tenno Tools](https://github.com/makelon/worldstate-server/tree/master/src/readers) handles ordinary fissures and storms separately and resolves storm mission types from node data. [Warframe Hub](https://github.com/WFCD/warframe-hub/blob/dev/components/panels/worldstate/FissuresPanel/FissuresPanel.component.tsx) groups active missions by category and sorts by tier. Its [notification logic](https://github.com/WFCD/warframe-hub/blob/dev/lib/notifications/generateNotifications.ts) uses event IDs to suppress repeats. The tracker adds exact node watches and applies one set of filters to both views and alerts.

## Scope and verification

This release covers Windows, English labels, the two screens and new-match notifications. Leave the Tenno Tools userscript, browser extension, unrelated worldstate events, tier-specific filters, exclusion rules and alert history outside this version. The builder chooses the Go libraries, packaging details, catalog refresh tooling, Windows notification registration method and internal layout of the code.

Verify with recorded or synthetic worldstate responses and a controllable clock. Cover both event formats, matching by ID and type, category independence, overlapping rules, expiry, new IDs, repeated and out-of-order snapshots, offline recovery, restart and wake. Test config round trips with an empty watchlist and after disabling Defense. Check the real desktop build for tray operation, quiet launch and resume, filter changes while running, and delivery of a single controlled Windows notification. No live rotation should be needed to reproduce these cases.

Treat any tracker-initiated wake as a release blocker. Test suspend with a poll, a retry and an alert pending, including an unattended resume followed by an interactive return. Confirm zero work during suspension, no burst of missed checks and one silent refresh on return. On the target PC, which currently supports S3 sleep, verify the built app registers no wake timers, wake tasks or sleep-blocking power requests, including with automatic startup enabled. Check a user-initiated sleep across several polling deadlines and inspect the wake source after the user wakes the PC. Leave power settings unchanged.
