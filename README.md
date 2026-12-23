# Void Fissures

Void Fissures is a Windows tray app for tracking Warframe fissures and Void Storms. It was made entirely by Astra.

On Windows 10 or 11 x64, [download and run `VoidFissures.exe`](https://github.com/nanomoeamezao/void-fissure-tracker/releases/latest/download/VoidFissures.exe). If you build from source, launch `dist\VoidFissures.exe`. The Go executable includes the native Win32 interface and English mission catalog. It works without WebView2, a Warframe account or administrator privileges.

## Using the tracker

- **Active** shows matching missions by category. When fissures overlap on the same node with the same mission type, mode and tier, only the one with the most time left appears and counts toward the total. Closing the window keeps the tracker running. Click the tray icon or run the executable again to reopen Active.
- **Void Storms** published early appear separately and count toward the total. Their purple **Starts in** countdown switches to time remaining at launch. Notifications still wait until the storm starts.
- **Next Omnia** under Normal and Steel Path shows the estimated local start and countdown for each mode’s next wave. The estimate uses the latest expiry across all current non-Tau Omnia fissures in that mode, including those hidden by filters. It subtracts 4 minutes 30 seconds and rounds to the nearest observed server tick, about 3 seconds past each minute. The next wave may have no matching missions.
- **Filters** searches the full catalog by mission type, node or region. Use **Show more** to browse. A checked type **or** a checked node qualifies in its column. Selecting only Tuvul Commons limits that rule to that node. Checking Void Cascade also includes Fornax. Enabling Defense keeps Mobile Defense separate.
- A colored bar inside a node checkbox means the selected mission type covers that node. The line under the node names the type, such as **Via Void Cascade**. Click the box to watch the node directly. Clearing that check leaves any matching mission type in effect. A plain dash without a box means the mode is unavailable.
- **Include Requiem** has separate checkboxes for Normal and Steel Path. Both start off, including for existing watchlists. Check one to show and receive alerts for Requiem fissures that match a selected mission type or node in that mode. Other tiers and Void Storms are unaffected.
- **Ctrl+F** focuses search. **Ctrl+Tab** switches screens. Use Tab or Shift+Tab to move between controls and Space to toggle a checkbox. Scroll over a column or drag its scrollbar to browse more rows.
- Alchemy, Disruption, Void Cascade, Belenus, Ani and Mot start enabled on both Normal and Steel Path. Void Storms starts with Luckless Expanse, Enkidu Ice Drifts, Fenton's Field and Lu-Yan. Defense starts off. Some catalog entries may never appear as fissures.
- The first successful scan is silent. New matching event IDs produce one Windows notification each, including events that match two rules. Editing filters never replays alerts. Windows notification preferences and Do Not Disturb apply.
- Right-click the tray icon for **Open**, **Always on top**, **Start with Windows** or **Quit**. **Always on top** keeps the dashboard above ordinary windows. The app saves your choice as `alwaysOnTop` in `watchlist.json` and restores it at launch. It defaults to off.
- **Start with Windows** registers the executable with `--startup` under the current user's Run key. It opens in the tray at sign-in. Disable it before moving the file or removing the app.

## Data and sleep

The app requests the [PC worldstate](https://api.warframe.com/cdn/worldState.php) about once a minute while awake. It honors longer cache or retry delays. When a check fails it keeps the last good rows until they expire. On reconnect, new matches that are still active can alert.

The tracker uses ordinary in-process timers and immediate local notifications. It creates no wake task, wake timer or sleep prevention request. Suspend cancels tracking. Automatic resume alone leaves tracking paused. Interactive resume, unlock or opening the app after sleep starts a fresh silent scan. See the [native resource check](docs/native-resources.md) for measurements and verification limits.

Each edit saves `%APPDATA%\VoidFissures\watchlist.json`. The versioned JSON stores separate node IDs and mission types per category. Clearing all selections is valid. A read error leaves that file intact and starts with no watches. While an error is shown, edits may only exist in memory. Quit before repairing the file or renaming it to a backup, then relaunch. A missing file restores the defaults. The native version uses the same watchlist as the original release and leaves its old WebView2 profile untouched.

## App scaling

At startup, the app creates `%APPDATA%\VoidFissures\watchlist.json` if needed and adds `"scalePercent": 100` to watchlists missing that setting. Existing values stay unchanged.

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

[Tenno Tools](https://github.com/makelon/worldstate-server/tree/master/src/readers) informed the handling of Railjack missions. [Warframe Hub](https://github.com/WFCD/warframe-hub) inspired the three columns, tier ordering and event deduplication. Neither service is needed to run the tracker.
