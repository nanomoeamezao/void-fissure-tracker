# Void Fissures

Void Fissures is a Windows tray app for tracking Warframe fissures and Void Storms. It was made entirely by Astra.

On Windows 10 or 11 x64, [download and run `VoidFissures.exe`](https://github.com/nanomoeamezao/void-fissure-tracker/releases/latest/download/VoidFissures.exe). If you build from source, launch `dist\VoidFissures.exe`. The Go executable includes the native Win32 interface and English mission catalog. It works without WebView2, a Warframe account or administrator privileges.

## Using the tracker

**Active** lists matching missions in separate columns for Normal, Steel Path and Void Storms.

Beside **Filters**, **Arbitration** shows the current mission type, its community rank for farming Vitus Essence and the time until the next hourly rotation. The rank depends on the node. Arbitrations do not count toward **Active** or trigger notifications.

The first successful scan is silent. After that, the tracker sends one Windows notification per new matching event ID, even if two rules match. The tracker never replays alerts when you edit filters. Windows notification settings and Do Not Disturb apply.

### Choose what to watch

In **Filters**, search by mission type, node or region. Select **Show more** to browse. Each column offers only mission types seen in that mode's fissures or Void Storms.

The node list excludes Mercury, Dark Sectors, Archwing missions, retired nodes and event-only missions. On Uranus, only Stephano and Umbriel appear. Ganymede and Sover Strait remain available despite having no recorded fissures in the sampled history.

Choose **Min rank** to show only Arbitrations at or above that rank. **F** shows all six ranks. **B** shows B, A and S. The tracker saves the letter as `minArbitrationRank` in `config.json`. Below that rank, both tabs keep the countdown and **Filters** shows **Below minimum**.

A mission matches if you select its type **or** its node in that column. Select Tuvul Commons alone to watch just that node. Add Void Cascade to include Fornax. Defense and Mobile Defense have separate filters.

Each node shows its mission type on the second line. A colored bar in a checkbox means you already watch the node through that mission type. For example, **Via Void Cascade** means the Void Cascade filter covers the node.

Check the box to watch the node directly. If you clear it, the mission type still applies. A dash in place of a checkbox means the mode is unavailable.

Normal and Steel Path each have an **Include Requiem** checkbox. Both default to off, even for existing watchlists. To see matching Requiem fissures and receive alerts, check the box for that mode. Other tiers and Void Storms stay the same.

| Column | Default selections |
| --- | --- |
| Normal and Steel Path | Alchemy, Disruption, Void Cascade, Belenus, Ani and Mot |
| Void Storms | Luckless Expanse, Enkidu Ice Drifts, Fenton's Field and Lu-Yan |

Defense starts off. Capture is available only on Normal. For Perita, select Harvest for Coral or Convoy for Basalt. Stribog uses the Sabotage filter.

### Read the timers

Fissures can overlap on the same node. If the mission type, mode and tier also match, the tracker shows and counts only the fissure with the most time left.

If the feed lists a storm early, **Void Storms** shows it separately and counts it toward the total. The purple **Starts in** countdown switches to time remaining when the storm starts. The tracker waits until then to send an alert.

Under Normal and Steel Path, **Next Omnia** shows the estimated local start time and a countdown for each mode's next wave. The next wave may have no missions that match your filters.

For each mode, the tracker uses the latest end time of all current non-Tau Omnia fissures, even those your filters hide. It subtracts 4 minutes 30 seconds and rounds to the nearest observed server tick, about 3 seconds past each minute.

### Navigate the tracker

| Shortcut | Action |
| --- | --- |
| **Ctrl+F** | Focus the search box |
| **Ctrl+Tab** | Switch screens |
| **Tab** or **Shift+Tab** | Move between controls |
| **Space** | Toggle a checkbox |
| **Left** or **Right** | Change the focused minimum Arbitration rank |

To see more rows, scroll over a column or drag its scrollbar.

### Use the tray icon

The tracker keeps running when you close the window. To reopen **Active**, click the tray icon or run the executable again.

Right-click the tray icon for **Open**, **Notifications**, **Always on top**, **Start with Windows** or **Quit**.

**Notifications** is checked by default. Uncheck it to mute Windows alerts while **Active** keeps updating. Turning alerts back on skips matches you missed while muted. The tracker saves this choice as `notificationsEnabled` in `config.json`.

**Always on top** keeps the dashboard above ordinary windows. It defaults to off. The tracker saves your choice as `alwaysOnTop` in `config.json` and restores it at launch.

**Start with Windows** opens the tracker in the tray at sign-in. It registers the executable with `--startup` under the current user's Run key. Before you move the executable or remove the app, disable **Start with Windows**.

## Data and sleep

The app requests the [PC worldstate](https://api.warframe.com/cdn/worldState.php) about once a minute while awake. It honors longer cache or retry delays. When a check fails it keeps the last good rows until they expire. On reconnect, new matches that are still active can alert.

The tracker uses ordinary in-process timers and immediate local notifications. It creates no wake task, wake timer or sleep prevention request. Suspend cancels tracking. Automatic resume alone leaves tracking paused. Interactive resume, unlock or opening the app after sleep starts a fresh silent scan. See the [native resource check](docs/native-resources.md) for measurements and verification limits.

Each edit saves `%APPDATA%\VoidFissures\config.json`. The versioned JSON stores separate node IDs and mission types per category. Clearing all selections is valid. A read error leaves that file intact and starts with no watches. While an error is shown, edits may only exist in memory. Quit before repairing the file or renaming it to a backup, then relaunch. A missing file restores the defaults.

## App scaling

At startup, the app creates `config.json` if needed and adds `"scalePercent": 100` if that setting is missing. Existing values stay unchanged.

To change the scale, choose **Quit** from the tray, edit `scalePercent` in the file and relaunch the app.

Use a whole number from 75 to 200. The setting multiplies Windows display scaling on each monitor. For example, `80` on a 125% display gives 100% effective scaling. Missing or invalid values default to `100`. The app limits enlargement to keep the minimum window size on screen.

## Build and verification

Use PowerShell 7.4 or newer and Go 1.27.5. Run from the project directory. Quit a running copy before replacing it. The build also recognizes Go under `.tools\go1.27.5\go\bin`.

```powershell
.\build.ps1
```

This regenerates `internal/assets/bundle_gen.go` from `data`, runs Go tests and vet, then builds the Windows GUI executable. Tests exercise a hidden native window and render both screens offscreen at scales from 75% to 200%. Pass `-Output dist\review\VoidFissures.exe` for a separate build. A fresh checkout needs module downloads. With Go on PATH, these optional checks use the live feed or sample the running app.

```powershell
$env:VOIDFISSURES_LIVE = '1'
try { go test ./internal/desktop -run LiveFeed -count=1 -v } finally { Remove-Item Env:VOIDFISSURES_LIVE }
go run ./cmd/measure -pid (Get-Process VoidFissures).Id -phase active -duration 150s
```

The sampler writes one JSON record per second under `dist\measurements`. The integration tests use a local server, simulated power signals and a notification recorder. They never put Windows to sleep.

Explorer and the tray use the same icon. Go links the Windows resource automatically. If you replace `data/VoidFissures.ico`, regenerate the resource before building.

```powershell
go run github.com/akavel/rsrc@v0.10.2 -arch amd64 -ico data/VoidFissures.ico -o internal/desktop/icon_windows_amd64.syso
```

## Sources

The catalog uses [WFCD warframe-worldstate-data at 80675d2](https://github.com/WFCD/warframe-worldstate-data/tree/80675d208f81e33e1c8360c0d6825ea6ed91dedd). The [revision](data/source.json) and [MIT license](data/LICENSE) ship in the executable. To refresh, update both JSON catalogs and the associated revision and license together, then rebuild and check the live feed.

The mission filters reflect 937 [PC worldstate snapshots](https://github.com/calamity-inc/warframe-worldstate-history/tree/561020b6d7653567c1c5017a40bd40f0aad0d707) through December 23, 2026.

Node availability uses the [Omnia list for Lua, Zariman and Deimos](https://www.warframe.com/en/patch-notes/pc/35-5-0), the [Tau Omnia list](https://www.warframe.com/en/patch-notes/pc/45-0-0), the [PC drop tables](https://warframe-web-assets.nyc3.cdn.digitaloceanspaces.com/uploads/cms/hnfvc0o3jnfvc873njb03enrf56.html) and the [Star Chart export](https://github.com/calamity-inc/warframe-public-export-plus/blob/8ca032d0c3379476c8623d7361ad057a569d0ecc/ExportRegions.json). Update the filters and their tests when rotations change. Arbitrations use the full catalog.

The [bundled Arbitration schedule](data/arbitrations.json) uses [browse.wf](https://browse.wf/arbys.txt) and the [Arbitration Goons rankings](https://arbi.guide/) published in [browse.wf's node table](https://github.com/calamity-inc/browse.wf/blob/8ab90d8e591fc898dc57a7e404a1c333e12997c2/supplemental-data/arbyTiers.js). It follows browse.wf in assigning F to nodes without a letter grade, including Survival and Disruption, which the guide treats as special cases.

The tracker uses the PC clock and works offline for Arbitrations. Each entry in `hours` indexes `nodes` from zero, starting at `start` in UTC. The schedule ends on October 12, 2029 at 08:00 UTC. After that the tracker shows **Unavailable**. A game rotation change or revised community rankings may require new data and a rebuild sooner.

[Tenno Tools](https://github.com/makelon/worldstate-server/tree/master/src/readers) informed the handling of Railjack missions. [Warframe Hub](https://github.com/WFCD/warframe-hub) inspired the three columns, tier ordering and event deduplication. Neither service is needed to run the tracker.
