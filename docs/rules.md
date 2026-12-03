# Rules

All rules are line-based heuristics; they do not evaluate Go templates or fully parse YAML.

## SK083-R01

**What:** a chart with a workload template defines no `requests:` or `limits:` in values or templates
(rendered mode: per workload document).
**Why:** pods without resources are unschedulable-by-estimate and can starve neighbours.
**Fix:** add a `resources` block with requests and limits to values.yaml and render it in the template.
**Caveat:** resources injected by other means (policies) are not seen.

## SK083-R02

**What:** `tag: latest`, an empty `tag`, or an `image:` without a tag or with `:latest`.
**Why:** mutable tags make deployments unreproducible.
**Fix:** pin a version or a digest.
**Caveat:** an empty tag that the template defaults to `.Chart.AppVersion` is still reported.

## SK083-R03

**What:** no `securityContext` key, `privileged: true`, `allowPrivilegeEscalation: true`,
`runAsNonRoot: false`, or no `runAsNonRoot: true`.
**Why:** root and privileged containers widen the blast radius.
**Fix:** set `runAsNonRoot: true` and `allowPrivilegeEscalation: false`.
**Caveat:** the check is chart-wide, not per container.

## SK083-R04

**What:** no `livenessProbe:` or no `readinessProbe:` (one finding each).
**Why:** without probes Kubernetes cannot restart or gate traffic.
**Fix:** define both probes in values and render them.
**Caveat:** chart-wide, not per container.

## SK083-R05

**What:** `.Values.a.b` is used in a template but the path is not in values.yaml.
**Why:** a missing value renders empty or fails at install time.
**Fix:** add the key with a default, or remove the reference.
**Caveat:** children of scalar, empty or list values are not checked; `default` fallbacks are still reported.

## SK083-R06

**What:** a top-level key of values.yaml has no preceding comment line and no inline comment.
**Why:** undocumented values are hard to use safely.
**Fix:** add a comment above each key.
**Caveat:** only top-level keys are checked.

## SK083-R07

**What:** a line `key: {{ .Values.x }}` without a pipe such as `| quote`.
**Why:** values like `yes`, `on` or `1e3` change type when rendered unquoted.
**Fix:** use `{{ .Values.x | quote }}`.
**Caveat:** keys that are usually numeric (replicas, ports, `*Seconds`, `*Threshold`) are skipped.
