// Package helmchartreview is a small, dependency-free Go library: Review Helm charts from files or rendered output: values design, template hygiene, resource limits, security context, probes, image tags. Offline; no cluster access
//
// The public API is every exported identifier of this root package. Functions are pure: they do
// no I/O, keep no global mutable state and report invalid input through returned errors.
package helmchartreview
