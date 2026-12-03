# Project record

## Objective

Review Helm charts from files or rendered output, covering values design, template hygiene, resource limits, security context, probes and image tags. The review is offline and needs no cluster access.

## Scope

- In scope: the public API documented in [README.md](../README.md), documented and tested. The `helmrev scan` command reviews a chart directory and an optional rendered YAML file.
- Out of scope: installing charts, validating manifests against the Kubernetes API, reviewing third-party charts, and anything that needs dependencies or I/O without an accepted ADR.

## Timeline

| Date | Event |
|---|---|
| 2026 | Repository created from the factory utility template. |

## Effort metrics

Measured values only; a value that has not been measured stays "pending measurement".

| Metric | Value |
|---|---|
| Tokens (input / output) | 527641 / 85542 |
| Hours (human) | pending measurement |
| Cost (USD) | 0.8895 |

## Factory run sk083 (measured from API usage)

| Date (UTC) | Phase | Model | Batch | Input | Output | Cache write | Cache read | Cost (USD) |
|---|---|---|---|---|---|---|---|---|
| 2026-12-03 | generation | claude-sonnet-5-5 | yes | 4146 | 69315 | 5250 | 0 | 0.3612 |
| 2026-12-03 | fix-1 | claude-sonnet-5-5 | no | 18 | 2430 | 12161 | 163984 | 0.1258 |
| 2026-12-03 | audit | claude-sonnet-5-5 | no | 10 | 4173 | 41659 | 111148 | 0.1570 |
| 2026-12-03 | fix-2 | claude-sonnet-5-5 | no | 20 | 4886 | 21532 | 240111 | 0.2422 |
| 2026-12-03 | docs | claude-haiku-5-5 | no | 8204 | 4738 | 0 | 0 | 0.0032 |

Total: $0.8895. Prices: Anthropic list prices. Providers serve the current version of each model id, so the date tells which version answered; versions, launch stages and price sources per line are in the factory's model register (docs/MODELS.md).
