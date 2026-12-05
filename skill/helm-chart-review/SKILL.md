---
name: helm-chart-review
description: "Review Helm charts from files or rendered output: values design, template hygiene, resource limits, security context, probes, image tags. Offline; no cluster access. Use when reviewing a Helm chart or its rendered templates."
metadata:
  version: "1.0.0"
---

# Helm chart review (lite)

## When to use

- A directory has `Chart.yaml` and `templates/`.
- The user asks to review a Helm chart or designs `values.yaml`.
- The user attaches `helm template` output.

## When NOT to use

- Plain rendered manifests with no chart: use k8s-manifest-review.
- Secrets in values files: use iac-secrets-review.
- Live release state in a cluster: the review is offline; use helm and kubectl for that.
- Image hardening: use dockerfile-hardening.
- Rollout strategy across environments: use deploy-plan-rollback.

## Agent flow

1. Read `Chart.yaml`, `values.yaml` and the templates.
2. Run the scripts below on the chart directory.
3. Walk through `references/checklist.md` for the rules the scripts do not cover.
4. Propose safe defaults for values.
5. Fix the templates.
6. Write a Markdown report.

## Scripts

Both scripts use only sh, grep and awk and print findings as `file:line: RULE message`.
They exit 0 with no findings, 1 with findings, 2 on a usage error.

- `sh scripts/check-image-tags.sh CHART_DIR` (SK083-R02: image tag latest or empty)
- `sh scripts/check-values-refs.sh CHART_DIR` (SK083-R05: `.Values.x` missing from values.yaml)

The scripts are heuristic and read files only; they never run helm and never contact a cluster.
