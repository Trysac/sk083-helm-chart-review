# Helm chart checklist (lite)

- SK083-R01: values define resources requests and limits and the template renders them.
- SK083-R02: image tag is pinned (never `latest`, never empty).
- SK083-R03: securityContext sets `runAsNonRoot: true`, no privileged containers.
- SK083-R04: liveness and readiness probes are defined.
- SK083-R05: every `.Values.x` used in templates exists in values.yaml.
- SK083-R06: every top-level value has a comment.
- SK083-R07: YAML-sensitive strings are rendered with `| quote`.

Scripts cover R02 and R05; check the rest by reading the chart.
