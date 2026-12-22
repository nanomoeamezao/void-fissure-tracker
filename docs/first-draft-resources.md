# First-draft resource check

22 December 2026 · Windows x64 · 16 logical processors · WebView2 159.0.4402.72 · 125% scaling

**Closing to the tray kept 95.6 MiB of private RAM resident.** Of that, WebView2 used about 84 MiB. The Go host used about 11 MiB. The tray process group averaged 0.008% of machine CPU. The first draft keeps WebView2 loaded even when the window is hidden.

## Measured process group

Memory is in MiB. RAM is private working set. Private commit includes allocated memory that need not be resident. Do not add these two columns. CPU is the percentage of the whole computer over one-second intervals. Peaks are the largest samples captured.

| Phase | RAM median / peak | Commit median / peak | CPU mean / peak | Processes |
| --- | ---: | ---: | ---: | ---: |
| Active, three matches | 85.8 / 90.5 | 228.1 / 232.4 | 0.0278% / 0.391% | 7 |
| Filters, initial selection | 96.1 / 99.2 | 242.2 / 249.4 | 0.0033% / 0.195% | 7–8 |
| Closed to tray | 95.6 / 100.2 | 242.1 / 246.6 | 0.0081% / 1.073% | 7 |
| Reopened Active, two matches | 96.3 / 97.1 | 239.5 / 240.2 | 0.0291% / 0.293% | 7 |

| Phase | Go RAM median / peak | WebView2 RAM median / peak | Local time (UTC+3) | RAM / CPU samples |
| --- | ---: | ---: | --- | ---: |
| Active | 10.3 / 10.7 | 75.6 / 79.8 | 03:33:38–03:36:57 | 200 / 200 |
| Filters | 10.8 / 11.2 | 85.0 / 88.0 | 03:37:26–03:39:56 | 151 / 149 |
| Tray | 11.2 / 11.4 | 84.3 / 89.6 | 03:40:10–03:45:10 | 301 / 301 |
| Reopened | 11.4 / 11.5 | 85.2 / 85.9 | 03:46:02–03:48:32 | 151 / 151 |

The largest tray CPU sample came from WebView2 at 03:40:55. Its cause is unknown. The Go host peaked at 0.098% in the tray. The run covered multiple one-minute polling intervals per phase. Exact network completion times were not logged. The two visible Active screens and a separate live feed check agreed with expiry of the third mission. One close and reopen retained roughly 10 MiB more than the early Active reading, with little change from Filters. A single cycle cannot establish a leak.

## Method and limitations

The first build was 17,361,408 bytes, SHA-256 `EB82002ABDDA7B8ADD406EE99FF9CB600AD7B393A3F737B58DBF74EB24D7391C`. This measurement predates the final reliability fixes. The executable ran in the user's Windows session with the default watchlist. The user changed screens, closed the window and launched the app again. The same host PID 4276 reopened Active.

An external Go sampler enumerated descendants each second and matched PID plus creation time. It used private working sets to exclude shared pages, and kernel plus user CPU time. It excluded the observer and unrelated Edge processes. The values above come from `dist/measurements/full.jsonl`. Intervals with changing process identities were excluded from CPU summaries. Very short peaks and GPU memory are outside this measurement.

The original launch at 03:32:51 had three WebView2 processes whose counters were inaccessible through direct handles. That sample is incomplete. The replacement observer read Windows system process counters for those children starting at 03:33:37. The current sampler flags missing CPU intervals separately from incomplete memory readings.

## Updated build, hidden launch

The final 17,376,768-byte executable has SHA-256 `5A2AACE868199754BAD5EA808AA7BA28BF1373B7855F66364032F545DE4B85B2`. It launched with `--startup` and an empty temporary profile at 03:50:51. The window stayed hidden. The first 31 memory readings in `dist/measurements/startup.jsonl` covered 30 seconds. The group grew from one to seven processes.

| Group | RAM median / peak | Commit median / peak |
| --- | ---: | ---: |
| Go | 9.2 / 9.2 | 59.2 / 59.2 |
| WebView2 | 69.9 / 72.5 | 181.9 / 183.1 |
| Combined | 79.1 / 81.6 | 241.1 / 242.3 |

CPU averaged about 0.29% over 30 seconds including the first second, which peaked at about 8.3%. These estimates use the change in cumulative CPU time of the host and all six children, including CPU since birth for children created in the first interval. Short-lived processes between samples could be missed. The 29 complete intervals after that first second averaged 0.0135% and peaked at 0.293%.

The user launched the executable again and the same PID 27004 opened the window. Selecting Normal Defense changed the active total to three. The saved temporary watchlist contained Defense only for Normal. Both test sessions ended with Quit and all six WebView2 processes exited each time. The sign-in preference was left untouched.

## Functional and sleep checks

The user confirmed a single controlled local notification from the registered Windows application identity. The test used the same Windows toast library. The end-to-end tracking test used a recording notification sink. The normal live feed and the fault tests run separately.

Elevated `powercfg.exe /waketimers` and `powercfg.exe /requests` showed no request from Void Fissures or its WebView2 processes in four snapshots. These covered the first draft visible and in the tray, the updated build after hidden launch and the stopped state. An unrelated alarm timer appeared in all four. No power settings were changed. No task visible to the user referenced Void Fissures. The Go runtime's Windows timer calls pass zero for [the resume flag](https://learn.microsoft.com/en-us/windows/win32/api/synchapi/nf-synchapi-setwaitabletimer). The app uses immediate local alerts and optionally starts at interactive sign-in through the per-user Run key.

The updated build also compares [interrupt time](https://learn.microsoft.com/en-us/windows/win32/api/realtimeapiset/nf-realtimeapiset-queryinterrupttime) with [awake time](https://learn.microsoft.com/en-us/windows/win32/api/realtimeapiset/nf-realtimeapiset-queryunbiasedinterrupttime) to detect sleep when Windows broadcasts arrive late. Automated tests cover suspend with an outstanding request, retry or alert, unattended resume, missed broadcasts and one silent refresh after return.

Real S3 sleep across polling deadlines and startup at an actual sign-in remain unverified. These checks do not prove that the PC can never wake. The tracker must never request a wake.
