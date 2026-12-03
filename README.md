# helm-chart-review

Offline review of Helm charts: resource limits, image tags, security context, probes, values design and template hygiene. The `helmrev` CLI never runs helm, never touches a cluster and uses no network.

Teams that publish Helm charts often ship insecure defaults, fragile templates and workloads without resource limits or security context. This tool reviews the chart files, or a rendered YAML file, and reports findings before the chart is released.

## Install

```sh
go install github.com/Trysac/sk083-helm-chart-review/cmd/helmrev@latest
```

The free skill in `skill/helm-chart-review/` works without the CLI (sh and awk scripts for R02 and R05).

## Usage

```sh
helmrev scan CHART_DIR [--rendered FILE] [--format json|md]
```

Example run on a clean sample chart:

```sh
helmrev scan testdata/clean
```

Output:

```json
{
  "findings": [],
  "count": 0
}
```

Rules (see `docs/rules.md`):

- SK083-R01 no resources requests/limits
- SK083-R02 image tag latest or empty
- SK083-R03 securityContext absent or unsafe
- SK083-R04 no liveness/readiness probes
- SK083-R05 `.Values` path missing from values.yaml
- SK083-R06 undocumented top-level value
- SK083-R07 unquoted template value

With `--rendered FILE` (output of `helm template`, supplied as a file) rules R01 to R04 run on every workload document. Details are in `docs/usage.md`.

The rules use line-based heuristics, not a full YAML or Go-template parser, so they can miss issues or report false positives. See `docs/rules.md` for the caveat of each rule.

## Exit codes

| Code | Meaning |
|---|---|
| 0 | no findings |
| 1 | at least one finding |
| 2 | usage error or unreadable input |

## Security

See [docs/SECURITY.md](docs/SECURITY.md) for the threat model and the limits of the tool.

## License

MIT
