# Void Fissures

Launch `dist\VoidFissures.exe` on Windows x64 with the Microsoft Edge WebView2 Runtime installed. The executable contains the interface and the English mission catalog. It works without a Warframe account, browser tab or administrator privileges.

## Using the tracker

- **Active** shows current matches by category. The number beside Active is the total. Closing the window keeps the tracker running. Click the tray icon or run the executable again to reopen Active.
- **Filters** searches the full catalog by mission type, node or region. Use **Show more** to browse. A checked type **or** a checked node qualifies in its column. Selecting only Tuvul Commons limits that rule to that node. Checking Void Cascade also includes Fornax. Enabling Defense keeps Mobile Defense separate.
- Alchemy, Disruption, Void Cascade, Belenus, Ani and Mot start enabled on both Normal and Steel Path. Void Storms starts with Luckless Expanse, Enkidu Ice Drifts, Fenton's Field and Lu-Yan. Defense starts off. Some catalog entries may never appear as fissures.
- The first successful scan is silent. New matching event IDs produce one Windows notification each, including events that match two rules. Editing filters never replays alerts. Windows notification preferences and Do Not Disturb apply.
- Right-click the tray icon for **Open**, **Start with Windows** or **Quit**. Optional startup registers the executable with `--startup` under the current user's Run key. It opens in the tray at sign-in. Disable it before moving the file or removing the app.

## Data and sleep

The app requests the [PC worldstate](https://api.warframe.com/cdn/worldState.php) about once a minute while awake. It honors longer cache or retry delays. When a check fails it keeps the last good rows until they expire. On reconnect, new matches that are still active can alert.

The tracker uses ordinary in-process timers and immediate local notifications. It creates no wake task, wake timer or sleep prevention request. Suspend cancels tracking. Automatic resume alone leaves tracking paused. Interactive resume, unlock or opening the app after sleep starts a fresh silent scan. See the [first-draft measurements](docs/first-draft-resources.md) for what was checked on hardware.

Each edit saves `%APPDATA%\VoidFissures\watchlist.json`. The versioned JSON stores separate node IDs and mission types per category. Clearing all selections is valid. A read error leaves that file intact and starts with no watches. While an error is shown, edits may only exist in memory. Quit before repairing the file or renaming it to a backup, then relaunch. A missing file restores the defaults. WebView2 stores its profile separately under `%LOCALAPPDATA%\VoidFissures\WebView2`.

## Build and verification

Use PowerShell 7.4 or newer, Go 1.27.5 and Deno 2. Run from the project directory. Quit a running copy before replacing it. The build also recognizes Go under `.tools\go1.27.5\go\bin`.

```powershell
.\build.ps1
```

This regenerates `internal/assets/bundle_gen.go` from `data` and `ui`, runs the Go tests, Go vet and Deno tests, then builds the Windows GUI executable. Pass `-Output dist\review\VoidFissures.exe` for a separate build. A fresh checkout needs module downloads. With Go on PATH, these optional checks use the live feed or sample the running app.

```powershell
$env:VOIDFISSURES_LIVE = '1'
try { go test ./internal/desktop -run LiveFeed -count=1 -v } finally { Remove-Item Env:VOIDFISSURES_LIVE }
go run ./cmd/measure -pid (Get-Process VoidFissures).Id -phase active -duration 150s
```

The sampler writes one JSON record per second under `dist\measurements`. The integration tests use a local server, simulated power signals and a notification recorder. They never put Windows to sleep.

## Sources

The catalog uses [WFCD warframe-worldstate-data at 80675d2](https://github.com/WFCD/warframe-worldstate-data/tree/80675d208f81e33e1c8360c0d6825ea6ed91dedd). The [revision](data/source.json) and [MIT license](data/LICENSE) ship in the executable. To refresh, update both JSON catalogs and the associated revision and license together, then rebuild and check the live feed.

[Tenno Tools](https://github.com/makelon/worldstate-server/tree/master/src/readers) informed the handling of Railjack missions. [Warframe Hub](https://github.com/WFCD/warframe-hub) inspired the three columns, tier ordering and event deduplication. Neither service is needed to run the tracker.
