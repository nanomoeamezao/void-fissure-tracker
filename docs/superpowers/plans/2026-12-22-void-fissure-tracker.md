# Void Fissure Tracker Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Build one Windows tray executable that shows matching Warframe fissures and Void Storms and alerts once per new match without ever waking the PC.

**Architecture:** Go owns the catalog, settings, polling and alert decisions. A Win32 window handles tray and power messages while a Wails window displays bundled HTML, CSS and JavaScript through WebView2. Both talk to the same tracker, which keeps working when the visible window closes.

**Tech Stack:** Windows amd64, [Go 1.27.5](https://go.dev/dl/), [Wails v2.17.4](https://github.com/wailsapp/wails/tree/v2.17.4/v2), [x/sys v0.51.0](https://pkg.go.dev/golang.org/x/sys/windows), the installed WebView2 runtime and Deno for UI tests.

**Spec:** [Approved design](../specs/2026-12-22-void-fissure-tracker-design.md) and [final mockup](../fissures-text-only.html). Read both before implementation. The user also requested a resource assessment as soon as the first working WebView2 build exists. Task 8 measures that build before further tuning.

## Global Constraints

- **The tracker must never wake the PC under any circumstances.** Never block sleep, request display power, change power settings, schedule alerts or register wake triggers. This includes libraries, sign-in startup, retries and hidden operation.
- Immediate Windows alerts for new matches only. Launch and interactive return establish silent baselines. Remain paused during unattended wakes.
- One per-user executable, English labels, no server, credentials, game access or admin requirement for normal operation. Keep watchlists portable for a possible future userscript.
- Three columns in order Normal, Steel Path, Void Storms. Only Active has a total. No in-app icons, footer or column counts. Keep the system tray icon.
- Work in the existing directory. No repository initialization, staging, commits or worktrees. No code comments except package headers. Never drive the user's desktop. The user performs interactive and sleep checks.
- No changes to the user's real startup, watchlist or power configuration during automated tests. Keep local toolchains, generated assets, build output and `.superpowers/` out of source control.

## Review Focus

1. A response or pending alert crosses suspend. Even if the suspend message was missed, no work from the previous session may alert after wake. Tasks 5 and 7.
2. Enabling Defense during a current Belenus rotation or changing several boxes quickly must neither replay a notification nor lose an edit. Tasks 3, 4 and 6.
3. A cached reply after a network outage can be older, incomplete or contain a late event. Preserve good data, suppress old arrivals and let expired rows disappear. Tasks 2 and 4.
4. An unfamiliar node, spelling variant or missing storm mission type must preserve any match supported by known data. Tasks 1 and 2.
5. Closing the window, restarting Explorer or launching twice must leave a reachable tray icon and just one poller. Tasks 7 and 8.

---

## File map

Create the following files. Paths in each task are relative to the project root. Pair Go code with same-package tests. Each task starts with a failing check and ends with a passing one.

| Area | Owns |
| --- | --- |
| `cmd/bundle`, `data`, `internal/assets` | Reproducible, offline packaging of pinned data and UI assets |
| `internal/fissure` | Catalog, canonical IDs, typed events, matching and ordering |
| `internal/feed` | HTTP policy and decoding |
| `internal/settings` | Portable watchlist and safe persistence |
| `internal/tracker` | Event history, sleep state, refresh and delivery |
| `ui`, `internal/desktop` | Screens, WebView2 bindings and Windows integration |
| `cmd/measure`, `docs/first-draft-resources.md` | Development-only measurement and results for the first working build |
| `cmd/voidfissures`, `build.ps1`, `README.md` | Composition, packaging and acceptance checks |

### Task 1 — Catalog and exact matches

**Create** `.gitignore`, `go.mod`, `cmd/bundle/main.go`, `data/{solNodes.json,missionTypes.json,LICENSE,source.json}`, generated `internal/assets/bundle_gen.go`, `internal/fissure/{model.go,catalog.go,watch.go,catalog_test.go,watch_test.go}`.

**Interfaces** in `fissure`

- `Mode` is a string with `Normal="normal"`, `SteelPath="steelPath"`, `VoidStorms="voidStorms"`. `Event` carries string fields ID, NodeID, Node, Region, Mission, Tier, plus Mode and Start, End as UTC `time.Time`.
- `Catalog` maps node IDs to `Node{Name, Region, Mission string, Railjack bool}`. `LoadCatalog() (Catalog, error)`, `(Catalog).Resolve(nodeID, rawMission string) Node`.
- `Watch map[Mode]Selection` with `Selection{Missions, Nodes []string}`. `Defaults() Watch`, `(Watch).Matches(e Event) bool`, `Sort(events []Event)`. Use canonical English type names as keys and exact game IDs for nodes.

- [ ] Prepare Go only for execution. Check `go version`. If unavailable, verify the [Windows amd64 ZIP](https://go.dev/dl/go1.27.5.windows-amd64.zip) against [Go's download metadata](https://go.dev/dl/?mode=json&include=all), extract to `.tools/go1.27.5/` and prepend its `go\bin` for the process only. Expect `go1.27.5 windows/amd64`. Initialize module `voidfissures` with `go mod init voidfissures`.
- [ ] Write the named table tests using exact input and output pairs.

```text
TestDefaults    normal and steelPath = Alchemy, Disruption, Void Cascade + SolNode408, SolNode405, SolNode409
                voidStorms = CrewBattleNode515, CrewBattleNode521, CrewBattleNode531, CrewBattleNode542 only
TestCatalog     SolNode232 → Tuvul Commons / Zariman / Void Cascade
                CrewBattleNode542 → Lu-Yan / Veil / Survival, railjack=true
                MT_ARTIFACT and MT_DISRUPTION → Disruption
TestWatch       Belenus true with Defense off, another Defense false
                Normal Defense enabled → Steel Path Defense still false
                Tuvul-only rejects TauNode104, Void Cascade accepts both
                Defense excludes Mobile Defense and Convoy, empty Watch matches nothing
TestOrder       Lith Meso Neo Axi Requiem Omnia unknown, then earlier expiry, then ID
```

- [ ] Run `go test ./internal/fissure`. Expect undefined catalog and watch symbols.
- [ ] Pin [WFCD data](https://github.com/WFCD/warframe-worldstate-data/tree/80675d208f81e33e1c8360c0d6825ea6ed91dedd/data) and its license. Record repository and revision in `source.json`. Have `go run ./cmd/bundle` turn these local files into a deterministic `assets.Files map[string]string` keyed by slash paths using `strconv.Quote` and `go/format`. Ignore the generated file. Include the notice in the executable.
- [ ] Implement the interfaces. Include playable Star Chart, Dark Sector, Tau and Railjack nodes. Exclude relays, hubs, PvP and non-missions. Preserve IDs despite case differences in labels. Normalize Lu-Yan and mission aliases. Resolve known raw missions first, then catalog types, then unknown. Use raw ID for an unknown node. Match by node OR mission in the event's mode.
- [ ] Run `go run ./cmd/bundle` then `go test ./internal/fissure`. Expect PASS and identical generated bytes on a second bundle run.

### Task 2 — Worldstate intake

**Create** `internal/feed/{decode.go,client.go,decode_test.go,client_test.go,testdata/worldstate.json}`.

**Consumes** `fissure.LoadCatalog` and `Catalog.Resolve`. **Produces** `Snapshot{At time.Time, Events []fissure.Event}`, `Decode(data []byte, catalog fissure.Catalog) (Snapshot, error)` and `(Client).Fetch(ctx context.Context) (Snapshot, time.Duration, error)`. Construct `Client{HTTP *http.Client, URL string, Catalog fissure.Catalog}`. The returned duration is the server's minimum delay before the next request, including on failure. Accept only UTC snapshots with a valid positive server timestamp.

- [ ] Write fixture and `httptest.Server` cases.

```text
TestDecode       Time=1800000000 seconds, Activation=1800000000123 ms → preserve 123 ms
                 Hard omitted → Normal, Hard=true → Steel Path, Modifier=VoidT6 → Omnia
                 CrewBattleNode531 + ActiveMissionTier=VoidT3 → Void Storms, Fenton's Field, Survival, Neo
TestUnknown      unfamiliar ID + MT_ALCHEMY → raw ID and Alchemy, unknown type + known node → catalog fallback
TestValidity     absent/null collection or broken JSON → error, two [] → valid empty snapshot
                 malformed record beside a good one → keep good, all records malformed → error
TestFetch        max-age=150 with Age=20 → 130s, 429 Retry-After=180 → error and 180s
                 HTTP-date Retry-After respected, non-2xx, timeout or cancellation → no snapshot
```

- [ ] Run `go test ./internal/feed`. Expect missing `Decode` and `Client`.
- [ ] Parse `ActiveMissions` and `VoidStorms` independently using raw entries. Read `_id.$oid`, `Node`, `Activation.$date.$numberLong` and `Expiry.$date.$numberLong`. Require ID, node and a valid increasing interval. Preserve future events. Decode VoidT1–6 in Task 1 order. Keep unknown tiers. Use the catalog for storm types.
- [ ] Implement context-bound HTTPS GET to `https://api.warframe.com/cdn/worldState.php` with an identifying User-Agent, 15 s timeout, bounded response and closed bodies. Return the longest applicable cache or retry delay. Inject the URL and client in tests.
- [ ] Run `go test ./internal/feed`. Expect PASS offline.

### Task 3 — Save editable watches

**Create** `internal/settings/{watchlist.go,watchlist_test.go}` and `go.sum`. **Modify** `go.mod`.

**Consumes** `fissure.Watch`, `fissure.Defaults()`. **Produces** `Load(path string) (fissure.Watch, error)`, `Save(path string, w fissure.Watch) error`.

- [ ] Write the following tests with `t.TempDir()` and a failing replacement function for the write fault.

```text
TestMissing      nonexistent file → Defaults(), explicitly empty lists → zero matches after reload
TestRoundTrip    Normal Defense on, then off → stays off after restart, Belenus remains on
TestInvalid      malformed JSON, missing categories or version 2 → error, original bytes unchanged
TestReplace      failed replacement → old file intact, successful replacement → only last complete state
```

- [ ] Run `go test ./internal/settings`. Expect undefined `Load` and `Save`.
- [ ] Run `go get golang.org/x/sys@v0.51.0` for `windows.MoveFileEx` and confirm `go.mod` pins that version.
- [ ] Implement version 1 JSON at `%APPDATA%\VoidFissures\watchlist.json`. Store `version` and `categories` with `normal`, `steelPath`, `voidStorms`, each containing sorted unique `missions` and `nodes` arrays. Keep unfamiliar IDs. Only a missing file permits defaults. Write a sibling temporary file, flush, close and replace via Windows `MoveFileEx` with replace-existing and write-through flags. Keep autostart separate.
- [ ] Run `go test ./internal/settings`. Expect PASS with no writes to the real profile.

### Task 4 — Active list and first-arrival rules

**Create** `internal/tracker/{state.go,state_test.go}`.

**Consumes** `feed.Snapshot`, `fissure.Watch.Matches`, `fissure.Sort`. **Produces** `NewState(w fissure.Watch) *State`, `(*State).NextChange(now time.Time) (time.Time, bool)` for the nearest future boundary, `(*State).Rebase()`, `Apply(s feed.Snapshot, now time.Time) ([]fissure.Event, error)`, `Tick(now time.Time) []fissure.Event`, `SetWatch(w fissure.Watch)`, `Active(now time.Time) []fissure.Event`. Only Apply and Tick return notification candidates.

- [ ] Write deterministic tests. Use distinct IDs A and B on Belenus, both matching node and type.

```text
TestBaseline    first successful A → Active=[A], alerts=[] · repeat → [] · B joins → [B] once
TestEdit        A hidden then enabled → visible silently · A absent then restored before expiry → no alert
TestBoundary    before Start → hidden · Tick at Start → one alert · Tick at End → hidden, no alert
TestOutage      successful snapshot at t=10, failures, recovery at t=50 → alert only active arrivals since t=10
TestStale       older snapshot → error, keep rows · identical timestamp → no replay · expired IDs disappear
TestRebase      Rebase, failures, then existing A+B → both visible silently · next new ID alerts normally
```

- [ ] Run `go test ./internal/tracker`. Expect undefined `NewState`.
- [ ] Implement a single-owner state machine. Track **all** active IDs through expiry regardless of filters, even across brief absences. Reject regressions in snapshot time. Take the first good snapshot silently. For later snapshots compare previously unseen activations to the preceding successful server timestamp, then advance it. Also suppress events predating this session's silent baseline if the initial feed was cached. Keep future records eligible at activation. Use `Start <= now < End`. Keep any unexpired last-good rows on failure, flagged stale. A complete valid empty snapshot clears rows. Recompute visible rows independently on edits, with no route from edits to alerts. Sort each column by tier, expiry and ID.
- [ ] Run `go test ./internal/tracker`. Expect PASS.

### Task 5 — Sleep-safe polling

**Create** `internal/tracker/{controller.go,power.go,controller_test.go,power_test.go}`.

**Consumes** Task 4 state, `feed.Client.Fetch` and `settings.Save`. **Produces** `New(w fissure.Watch, hooks Hooks) *Controller`, `(*Controller).Run(ctx context.Context)`, `Power(signal Signal)`, `Change(w fissure.Watch) error`, `View() View`. `Hooks` holds `Fetch func(context.Context) (feed.Snapshot,time.Duration,error)`, `Save func(fissure.Watch) error`, `Notify func(fissure.Event) error`, `Publish func(View)`. `View` carries a monotonic revision, active rows, watches, last success, loading, paused and separate feed, settings and notification errors. Signals are Suspend, AutomaticResume, InteractiveResume, Unlock and Open. The controller takes one additional input on settings load failure via `(*Controller).BlockSave(err error)` before Run. Use an empty in-memory watch in that case.

- [ ] Use [testing/synctest](https://pkg.go.dev/testing/synctest) with fake hooks and blocked requests.

```text
TestInterval     immediate fetch, then 60s · never concurrent · 180s server delay wins
TestSleep        suspend during request, retry, future activation or pending send → cancel, no alerts
TestUnattended   AutomaticResume with or without prior Suspend · advance 30 min → no new fetch or delivery
TestReturn       InteractiveResume + Unlock + Open → one silent fetch, no catch-up · late old result ignored
TestUnlock       unlock or open while already tracking → no rebase, no duplicate fetch
TestRecovery     first checks fail → no empty state · retain good data on failure · next success clears warning
TestEdits        quick toggles → last revision saved · failed save → visible warning, current edits retained
TestLoadFault    unreadable settings → inline error and no writes, even after editing
```

- [ ] Run `go test ./internal/tracker -run 'Interval|Sleep|Unattended|Return|Unlock|Recovery|Edits'`. Expect missing controller.
- [ ] Implement serialized updates and revisioned copies. Fetch away from the owner loop. Use ordinary Go timers for the next poll and nearest activation or expiry. Back off 1, 2, 4, then 8 minutes after consecutive failures, honoring longer server delays. Persist edits in revision order. Failed loads must block automatic replacement of unreadable files.
- [ ] Implement a nonblocking suspend path. Invalidate the current generation immediately, cancel requests and stop timers. Check the generation again before network dispatch, applying results and handing a notification to Windows. Drop stale work. Automatic resume stays paused. Only transition out of pause once on interactive return, unlock or user Open. Rebase before refreshing. Process a simultaneous return and pending timer as a silent return. Never set timers capable of resuming Windows.
- [ ] Run `go test ./internal/tracker -count=10`. Expect PASS without wall-clock sleeps or live requests.

### Task 6 — Two-screen UI

**Create** `ui/{index.html,style.css,app.js,app_test.js}`, `internal/desktop/{bridge.go,bridge_test.go}`. **Modify** `cmd/bundle/main.go` to include only the three shipping UI files alongside the data. Keep test modules out of the bundle.

**Consumes** `Controller.View`, `Controller.Change`, `Catalog`. **Produces** Wails-bound `(*Bridge).Initial() Model`, `(*Bridge).SetWatch(w fissure.Watch) error`. `Model` contains the catalog, initial pinned rows and current View. Use lower camel case for JSON. Emit `view` with new View values and `open-active` for foreground requests.

- [ ] Test the JavaScript view functions with Deno and the bridge with a fake tracker.

```text
TestSearch       "FENTON’S" and "fenton's" → CrewBattleNode531 · "zariman" → Tuvul Commons even if inactive
TestMatrix       pin defaults plus Defense · more/fewer preserves checked extras · Survival supports all modes
TestTime         3601s → 1:00:01, 599s → 09:59 highlighted, 0s → no row · hidden or paused → no interval
TestRevision     older push after new edit → latest checkboxes unchanged · rapidly toggle two rows → both retained
TestScreens      loading, error, empty and populated distinct · 3 ordered headings, one total, no footer or icons
```

- [ ] Run `deno test --allow-read=ui ui/app_test.js` and `go test ./internal/desktop`. Expect missing view functions and bridge.
- [ ] Adapt the approved text-only layout with plain JS and CSS. Render only Go's matches using text nodes. Retain the spec's node, region, tier, mission, countdown, scrolling, independent mode columns and “No active matches” text. No mock data, preview controls or notification simulation in the app. Keep the two search lists and unavailable dashes. Search the entire catalog using case folding and apostrophe normalization.
- [ ] Subscribe before the initial read, ignore older revisions, serialize full watchlist edits and preserve pending edits across refreshes. Use visible-only one-second display updates, explicitly pausing on hide or suspend. The display timer must never poll the service. Never send notifications from JavaScript. Show actionable errors inline, including the last successful refresh on feed failure.
- [ ] Run `go run ./cmd/bundle` and repeat both test commands. Expect PASS. Render the bundled UI with a mock bridge in an isolated headless browser at 100% and 150% scaling. Confirm long labels, full columns, keyboard selection and no clipped timers.

### Task 7 — Windows integration and first runnable draft

**Create** `internal/desktop/{host_windows.go,tray_windows.go,power_windows.go,notify_windows.go,startup_windows.go,host_windows_test.go}`, `cmd/voidfissures/main_windows.go`, `build.ps1`. **Modify** `go.mod` and `go.sum`.

**Consumes** Tasks 1–6. **Produces** `desktop.Run(startHidden bool) error` and `dist\VoidFissures.exe`. Use `powerSignal(msg uint32, wParam uintptr) (tracker.Signal, bool)`, `toastText(e fissure.Event, now time.Time) (title, body string)`, `startupCommand(exe string) (string, error)`.

- [ ] Write Windows tests using fake tray, notification and registry calls.

```text
TestPower       PBT_APMSUSPEND → Suspend, PBT_APMRESUMEAUTOMATIC → AutomaticResume
                PBT_APMRESUMESUSPEND → InteractiveResume, WTS_SESSION_UNLOCK → Unlock
TestLaunch      manual → Active, --startup → hidden, second launch → Open and still one controller
TestTray        close → hide · TaskbarCreated → restore one icon · Quit → stop and unregister
TestSignIn      "D:\Game Tools\VoidFissures.exe" --startup · disable removes only our value
TestToast       Steel Path · Omnia / Tuvul Commons (Zariman) · Void Cascade · 42 min left
                send error → visible error, no repeated send on next poll
```

- [ ] Run `go test ./internal/desktop`. Expect undefined platform functions.
- [ ] Pin `go get github.com/wailsapp/wails/v2@v2.17.4`. Verify `go list -m github.com/wailsapp/wails/v2` reports `v2.17.4`.
- [ ] Use [Wails options](https://github.com/wailsapp/wails/blob/v2.17.4/v2/pkg/options/options.go) with bundled UI assets only, `HideWindowOnClose`, `StartHidden` from `--startup`, `DisableWindowIcon` in Windows options and a stable `SingleInstanceLock`. Use `assetserver.Options` with an in-memory filesystem containing only the UI files. Set a minimum width for three desktop columns and preserve vertical scrolling. Give this app a dedicated WebView2 profile under `%LOCALAPPDATA%\VoidFissures\WebView2`. Start the tracker only in the owning instance.
- [ ] Compose it in `newController(path string, hooks tracker.Hooks) *tracker.Controller` using the settings load rules. Connect `Bridge` to Go and use `runtime.EventsEmit` for updates. Restore and select Active on Open.
- [ ] Create a hidden top-level Win32 window on a locked OS thread with a message pump. Use `Shell_NotifyIconW`, a tray icon, Open, Start with Windows and Quit. Handle Explorer's TaskbarCreated. Receive power broadcasts and [session changes](https://learn.microsoft.com/en-us/windows/win32/api/wtsapi32/nf-wtsapi32-wtsregistersessionnotification) even with the UI hidden. Forward signals promptly. Unregister on shutdown. Fail visibly if tray registration fails.
- [ ] Keep sign-in opt-in using only the quoted executable path plus `--startup` in the user's `HKCU\Software\Microsoft\Windows\CurrentVersion\Run\VoidFissures` value. Reflect the actual value in the menu. Report registration errors. No Task Scheduler. Store the value name separately from the Run key path.
- [ ] Initialize [Wails notifications](https://github.com/wailsapp/wails/blob/v2.17.4/v2/pkg/runtime/notifications.go) once, call `SendNotification` with title and body for each authorized arrival and clean up on shutdown. Use “less than 1 min left” for a positive interval below a minute. Suppress expired candidates. Surface setup failures while leaving Active usable.
- [ ] In `build.ps1`, regenerate assets, test, then run `go build -trimpath -tags desktop,production -ldflags "-H windowsgui" -o dist\VoidFissures.exe ./cmd/voidfissures`. Stop on command failure. Run `go mod tidy`, `go test ./internal/desktop`, then `.\build.ps1`. Expect PASS and one runnable executable. Hand the unchanged first draft to Task 8.

### Task 8 — Measure the first draft with WebView2

**Create** `cmd/measure/{main_windows.go,sample_windows.go,sample_windows_test.go}`, `docs/first-draft-resources.md`. This is a separate local measurement tool, excluded from the shipping executable.

**Consumes** the Task 7 release build and its PID. **Produces** a command accepting `-pid <id>` or `-wait-for VoidFissures.exe`, `-phase <name>`, `-duration <Go duration>` and a function `sampleTree(root uint32) ([]Sample, error)` with PID, parent, creation time, executable, private working set, private commit, kernel and user CPU times, and a timestamp per sample. Write raw results under ignored `dist\measurements\`.

- [ ] Test the sampler with synthetic process snapshots.

```text
TestAttribution  host + WebView2 browser + nested renderer/GPU included, unrelated WebView2 excluded
TestReuse        reused PID with new creation time → separate CPU interval, no negative delta
TestTotals       30 + 70 MiB private working set → 100 MiB · 1 CPU-second in 10 s on 16 logical CPUs → 0.625%
TestUnavailable  inaccessible process → partial-sample warning, never a fabricated zero
```

- [ ] Run `go test ./cmd/measure`. Expect missing sampler.
- [ ] Implement a read-only one-second sampler using Toolhelp process snapshots, [GetProcessMemoryInfo with EX2](https://learn.microsoft.com/en-us/windows/win32/api/psapi/ns-psapi-process_memory_counters_ex2) and [GetProcessTimes](https://learn.microsoft.com/en-us/windows/win32/api/processthreadsapi/nf-processthreadsapi-getprocesstimes). Re-enumerate the [WebView2 process group](https://learn.microsoft.com/en-us/microsoft-edge/webview2/concepts/process-model) every sample. Track PID plus creation time. Separate Go, WebView2 and combined values. Avoid double-counting shared pages. Use CPU time deltas divided by elapsed time and logical processor count.
- [ ] Run `go test ./cmd/measure`. Expect PASS. Create `dist\measurements\` if missing. Build the observer with `go build -o dist\measure.exe ./cmd/measure`. Keep the observer outside the measured process tree.
- [ ] Capture a cold launch, Active, Filters, closed to tray and reopened Active with the same watchlist. Ask the user to switch visible screens and close or reopen the window. Run `dist\measure.exe -pid $appPid -phase active -duration 150s` for Active and repeat with the matching phase name. Use 30 s for startup and 5 min in the tray. Begin observing before the cold launch by waiting for the new executable PID. Label memory peaks as sampled peaks. Also measure a direct hidden launch using `--startup` after Quit. Use an isolated test profile for this run, without changing login settings. Cover at least two refreshes in steady states. Record WebView2 version, app build, visible rows, refresh times and sample coverage. Verify children exit after Quit.
- [ ] Report median and peak private RAM in MiB, private commit, mean and peak one-second CPU, and process counts per phase. Compare first-open, tray and reopened values. State how much memory stays resident when hidden and whether timers or polling cause idle CPU spikes. Flag retained growth after repeated open/close cycles. Share actual results with the user before proposing any UI lifecycle changes.

### Task 9 — Integration and no-wake acceptance

**Create** `internal/desktop/integration_windows_test.go`, `README.md`. **Modify** `build.ps1` to run the complete verification suite and `internal/desktop/host_windows.go` if the integration test exposes missing wiring.

**Consumes** the release build and production host wiring with an injected feed, settings path, power signals and notification sink. **Produces** a reproducible Windows build, usage instructions and recorded acceptance results.

- [ ] Add `TestEndToEnd` through `newController` with a local fixture server and intercepted alerts. Use relative event timestamps and provide a controlled refresh trigger through the test harness. Assert `silent baseline → filter edit = 0 → new matching storm = 1 → repeat = 1 → suspend and unattended wake = 1 → interactive baseline = 1 → new matching rotation = 2`. Assert one fetch after return and no requests during pause. Cover a notification callback wired to the wrong generation by delaying the fixture response across suspend.
- [ ] Run `go test ./internal/desktop -run TestEndToEnd -v`. Expect the sequence above. Fix integration defects in `internal/desktop/host_windows.go` and rerun until it passes. Use the same wiring as the executable.
- [ ] Run `go run ./cmd/bundle`, `go test -count=1 ./...`, `go vet ./...`, `deno test --allow-read=ui ui/app_test.js` and `.\build.ps1`. Expect all green and a reproducible single-file release. Record failures or blocked checks explicitly.
- [ ] Document launch, exit, watchlist recovery, optional startup, toolchain setup, data revision and licenses. Verify the bundled license is available locally. Check the real feed against the catalog. Verify one controlled local Windows notification and that a second launch reuses the first instance. Keep test-only notifications outside the release.
- [ ] Audit app and dependency wake behavior. Check [Windows power diagnostics](https://learn.microsoft.com/en-us/windows-hardware/design/device-experiences/powercfg-command-line-options) before and during normal, hidden and startup-enabled operation. Compare `powercfg.exe /waketimers` and `powercfg.exe /requests`. Verify no app-related wake task, timer, display or keep-awake request. For each command requiring administrator rights, show the exact command and request one-time Codex approval first. After approval use `Start-Process -Verb RunAs -Wait` with that command and Windows UAC.
- [ ] Have the user initiate S3 sleep across several poll deadlines and wake the PC themselves. Inspect `powercfg.exe /lastwake` and tracker activity. Expect no tracker wake, no stale alerts and one silent refresh. Never automate sleep or change power policy. Record pending hardware checks as unverified. Any tracker-induced wake blocks release.
