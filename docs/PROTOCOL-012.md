# ZMath Code 0.1.2 measurement plan

Recorded with the compiler change that starts the measurement job. This is a follow-up on known data, not a blind holdout. Two process-launch medians on macOS favored C++ (mirrors) and C (invalid words) in [the preceding run](https://github.com/ResearchForumOnline/ZMath-Code/actions/runs/50706164929).

Use the first complete, correct three-host run of this candidate as its result. Keep every completed round and document failed jobs or technical retries. No selection among runs, no exclusion of long times and no substitution of a paired statistic for a loss. Later optimizer versions, if any, get their own rows.

Use the same measurement drivers, source tasks, reference generators, toolchain setup, flags, seeds, warm-ups and shuffle schedule as commit 760709a. Only the displayed version in the measurement workflow changes. Compare each of five tasks against the three individual references on macOS 15 ARM64, Windows 2025 x64 and Ubuntu 24.04 x64. Compare the unrounded recorded medians, with strictly lower time required. Keep 31 batches of 32 requests and 101 fresh launches per task per host. Each mode scores out of 45. Both include process start, input generation, all computation, printed output and exit. Check every result.

Additional checks compare the input schedules and answers with the earlier run, compare generated code with the interpreter outside the measured jobs, and report paired ratios separately. A count of lower sample medians does not establish that all population medians differ. The five tests exercise related V14 operations. A successful score cannot establish general language superiority or identify a causal effect of the new instructions alone.
