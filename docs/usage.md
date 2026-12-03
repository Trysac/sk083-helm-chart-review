# Usage

```
helmrev scan [CHART_DIR] [--rendered FILE] [--format json|md]
```

- `CHART_DIR`: a chart directory with `Chart.yaml`, optional `values.yaml` and `templates/`
  (`.yaml`, `.yml`, `.tpl`). Symlinks are not followed.
- `--rendered FILE`: rendered YAML (for example saved output of `helm template`). Rules R01 to R04 are
  applied to each workload document (Deployment, StatefulSet, DaemonSet, Job, CronJob, Pod, ReplicaSet).
- `--format json|md`: output format, default `json`.
- At least one of `CHART_DIR` and `--rendered` is required; both may be given.

Output is sorted by file, line, rule and message, so two runs on the same input are byte-identical.

Limits: each file at most 1 MiB, at most 500 template files, templates nested at most 8 levels.

## Exit codes

- `0` no findings
- `1` findings
- `2` usage error (bad flag, missing argument, unknown format) or unreadable/oversized input

The tool performs no network access and reads no environment variables.
