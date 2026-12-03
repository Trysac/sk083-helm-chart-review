# Testing

## Running

```sh
go test -cover ./...      # all tests with coverage summary
go test -race ./...       # race detector, when cgo and a C compiler are available
```

## Policy

- Statement coverage of the library (every package except `scripts/`) is measured locally.
- Tests live in package `helmchartreview_test` and exercise the public API only. They assert observable effects: return values, returned errors (`errors.Is`) and their messages.
- Every rule (SK083-R01 to SK083-R07) has at least one positive fixture case, where the rule reports a finding, and one negative case, where it does not.
- Prefer table-driven tests with `t.Run` subtests. Usage is documented with runnable `Example` functions, which `go test` verifies through their `// Output:` comments.
- Each bug fix starts with a failing test that reproduces it.
- Tests are deterministic: no network, no wall clock, no dependence on test order. Output must be byte-identical across repeated runs on the same input.
- Fixtures are inert sample charts. They are never executed.

## Fixtures

Fixtures and golden files live in `testdata/`. `testdata/clean` is a chart with no findings and is used in the README example. `testdata/bad` contains the deliberately faulty chart used to check that findings are reported.

## Layout

`<file>_test.go` sits next to the file it tests. Fixtures and golden files go in `testdata/`.
