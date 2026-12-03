# Line-based heuristics instead of a YAML and Go-template parser

Status: accepted (generated, pending human review)

## Context

helmrev must review Helm charts offline, deterministically and with the standard library only. Helm templates are not valid YAML before rendering, so a real YAML parser cannot read them, and a Go-template evaluator would need helm itself.

## Decision

Implement the seven rules as line-oriented heuristics: a small indentation-based values.yaml key tracker for R05 and R06, regular expressions for the other rules, and a document splitter for rendered YAML. Findings are sorted and the library is a package of pure functions with a thin CLI on top, with file size, file count and depth limits.

## Consequences

The tool runs with no dependencies, is byte-deterministic and works on unrendered templates. Cost: heuristic false positives and negatives (chart-wide rather than per-container checks, no template evaluation, scalar and list children of values not verified). The caveats are documented per rule in docs/rules.md.
