# Security notes

## Threat model

`github.com/Trysac/sk083-helm-chart-review` is a pure library without network I/O. It reads chart files from a directory the caller provides, and it reads a rendered YAML file when `--rendered` is given.

### Defended

- **No execution of the analysed code**: templates are never rendered or executed, and `helm` is never run.
- **No network and no environment reads**: the tool makes no network calls and does not read environment variables.
- **Symlinks**: symlinks are skipped while loading a chart.
- **Resource limits on input**: loading enforces size, file count and depth limits; exceeding them returns a `too_large` error.
- **Explicit errors**: invalid input returns a `*Error` with a stable `Code` (`usage`, `io`, `not_chart`, `too_large`) instead of a silent result.
- **Deterministic output**: findings are sorted, so the same input always produces the same output.

### Not defended

- **Heuristic accuracy**: the rules use line-based heuristics, not a full YAML or Go-template parser. A chart can contain problems the rules miss, and the rules can report false positives. Each rule's caveat is documented in `docs/rules.md`.
- **Malicious or malformed YAML**: the tool does not validate YAML syntax beyond what the line-based checks need, so it cannot guarantee that a chart is well formed.
- **Rendered output trust**: the tool trusts the rendered file supplied with `--rendered`. It does not verify that the file came from `helm template` on the same chart.
- **Kubernetes semantics**: the tool does not check manifests against the Kubernetes API or cluster policy.
- **Dependency compromise**: the library uses only the standard library, but the Go toolchain and the CLI build environment are trusted.

## Publishing

Releases are git tags served through the Go module proxy and checksum database. No registry token is stored in the repository.

To report a vulnerability, contact the maintainers through the repository's security policy.