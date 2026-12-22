# Native Win32 resource check

22 December 2026 · Windows x64 · 16 logical processors · 125% scaling

**The native tracker used 9.9 MiB of private RAM in the tray**, down about 90% from 95.6 MiB in the [WebView2 build](first-draft-resources.md). The native process had no child processes. The previous build typically ran seven processes in total.

| Screen | Native private RAM, median / peak | WebView2 median | Native private commit, median | Native mean CPU | Samples |
| --- | ---: | ---: | ---: | ---: | ---: |
| Active | 8.1 / 8.5 MiB | 85.8 MiB | 52.8 MiB | 0.041% | 48 |
| Filters | 9.8 / 10.2 MiB | 96.1 MiB | 54.2 MiB | 0.026% | 23 |
| Tray | 9.9 / 9.9 MiB | 95.6 MiB | 54.2 MiB | 0.002% | 61 |

The same external sampler measured private working set and CPU time at one-second intervals. CPU values are percentages of the whole computer. Private commit includes memory that may be nonresident. Shared pages are excluded from private RAM. Short peaks between readings can be missed.

The native executable was 13,232,640 bytes with SHA-256 `0682EED507A9FE12A031ABD37F9EF347FC1CB1E3AEC5FFA9D48B448F6F62D035`. The sample windows in local time (UTC+3) were 04:25:52–04:26:39, 04:26:59–04:27:21 and 04:27:31–04:28:31. Launch and screen transitions were excluded.

These are short observations from the same PC. The native run showed six matches across the three categories and used an expanded Nodes list after a successful search. The earlier WebView2 run showed three matches with the initial filter list. The measurements illustrate the size of the change, with different live rotations and sample durations.

Windows accepted a controlled test through the native notification code. The running tracker was absent from both `powercfg.exe /waketimers` and `powercfg.exe /requests`. Automated tests cover suspend and resume, including delayed alerts. A physical sleep cycle was not tested.
