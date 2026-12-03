# Architecture

The library (package `helmchartreview`) has three layers: loading (`LoadChart`, with size, count and depth limits; symlinks are skipped), rules (`ReviewChart` and `ReviewRendered`, line-based heuristics over values.yaml and templates) and output (`FormatJSON` and `FormatMarkdown`). `Run` implements the CLI, and `cmd/helmrev` only calls it.

Findings are sorted by file, line, rule and message, so output is deterministic. All errors are `*Error` values with a stable `Code` (`usage`, `io`, `not_chart`, `too_large`). The tool never executes templates, never reads the environment and never uses the network.
