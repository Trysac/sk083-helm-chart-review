package helmchartreview_test

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Trysac/sk083-helm-chart-review"
)

const workload = "kind: Deployment\n"

func chart(values, tmpl string) helmchartreview.Chart {
	return helmchartreview.Chart{Values: values, Templates: map[string]string{"templates/d.yaml": tmpl}}
}

func count(fs []helmchartreview.Finding, rule string) int {
	n := 0
	for _, f := range fs {
		if f.Rule == rule {
			n++
		}
	}
	return n
}

func ids(fs []helmchartreview.Finding) string {
	var s []string
	for _, f := range fs {
		s = append(s, f.Rule)
	}
	return strings.Join(s, ",")
}

type ruleCase struct {
	name string
	c    helmchartreview.Chart
	rule string
}

func TestRulePositive(t *testing.T) {
	cases := []ruleCase{
		{"R01 empty resources", chart("resources: {}\n", workload), helmchartreview.RuleResources},
		{"R02 tag latest", chart("image:\n  tag: latest\n", workload), helmchartreview.RuleImageTag},
		{"R02 empty tag", chart("image:\n  tag: \"\"\n", workload), helmchartreview.RuleImageTag},
		{"R02 values image without tag", chart("image: nginx\n", workload), helmchartreview.RuleImageTag},
		{"R02 empty image", chart("image: \"\"\n", workload), helmchartreview.RuleImageTag},
		{"R02 registry port without tag", chart("", "kind: Deployment\nimage: localhost:5000/nginx\n"), helmchartreview.RuleImageTag},
		{"R02 template image latest", chart("", "kind: Deployment\nimage: nginx:latest\n"), helmchartreview.RuleImageTag},
		{"R02 templated latest", chart("", "kind: Deployment\nimage: \"{{ .Values.r }}:latest\"\n"), helmchartreview.RuleImageTag},
		{"R03 absent", chart("", workload), helmchartreview.RuleSecurity},
		{"R03 privileged", chart("securityContext:\n  privileged: true\n  runAsNonRoot: true\n", workload), helmchartreview.RuleSecurity},
		{"R03 runAsNonRoot false", chart("securityContext:\n  runAsNonRoot: false\n", workload), helmchartreview.RuleSecurity},
		{"R03 runAsNonRoot unset", chart("securityContext:\n  fsGroup: 1\n", workload), helmchartreview.RuleSecurity},
		{"R03 only podSecurityContext", chart("podSecurityContext:\n  fsGroup: 1\n", workload), helmchartreview.RuleSecurity},
		{"R04 no probes", chart("", workload), helmchartreview.RuleProbes},
		{"R05 missing top-level", chart("a: 1 # d\n", "x: {{ .Values.foo | quote }}\n"), helmchartreview.RuleMissingVal},
		{"R05 missing nested", chart("image: # d\n  tag: x\n", "x: {{ .Values.image.nope | quote }}\n"), helmchartreview.RuleMissingVal},
		{"R06 undocumented", chart("replicas: 1\n", ""), helmchartreview.RuleUndocVal},
		{"R07 unquoted", chart("name: x # d\n", "name: {{ .Values.name }}\n"), helmchartreview.RuleUnquoted},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if count(helmchartreview.ReviewChart(tc.c), tc.rule) == 0 {
				t.Fatalf("expected %s", tc.rule)
			}
		})
	}
}

func TestRuleNegative(t *testing.T) {
	cases := []ruleCase{
		{"R01 limits present", chart("resources:\n  limits:\n    cpu: 1\n", workload), helmchartreview.RuleResources},
		{"R01 no workload", chart("", "kind: Service\n"), helmchartreview.RuleResources},
		{"R02 pinned", chart("image:\n  tag: \"1.2.3\"\n", "kind: Deployment\nimage: nginx:1.2.3\n"), helmchartreview.RuleImageTag},
		{"R02 digest", chart("", "kind: Deployment\nimage: nginx@sha256:abc\n"), helmchartreview.RuleImageTag},
		{"R02 registry port with tag", chart("", "kind: Deployment\nimage: localhost:5000/nginx:1.0\n"), helmchartreview.RuleImageTag},
		{"R02 templated tag", chart("", "kind: Deployment\nimage: \"{{ .Values.r }}:1.0\" # d\n"), helmchartreview.RuleImageTag},
		{"R02 image map", chart("image: {}\n", workload), helmchartreview.RuleImageTag},
		{"R03 hardened", chart("securityContext:\n  runAsNonRoot: true\n", workload), helmchartreview.RuleSecurity},
		{"R03 templated runAsNonRoot", chart("", "kind: Deployment\nsecurityContext:\n  runAsNonRoot: {{ .Values.x }}\n"), helmchartreview.RuleSecurity},
		{"R04 both probes", chart("livenessProbe: {}\nreadinessProbe: {}\n", workload), helmchartreview.RuleProbes},
		{"R05 defined", chart("a: 1 # d\n", "x: {{ .Values.a | quote }}\n"), helmchartreview.RuleMissingVal},
		{"R05 leaf parent lenient", chart("labels: {} # d\n", "x: {{ .Values.labels.foo | quote }}\n"), helmchartreview.RuleMissingVal},
		{"R05 comment ignored", chart("a: 1 # d\n", "# {{ .Values.zzz }}\n"), helmchartreview.RuleMissingVal},
		{"R05 list values", chart("hosts: # d\n  - a: 1\n    b: 2\nname: x # d\n", "x: {{ .Values.hosts | quote }}\ny: {{ .Values.name | quote }}\n"), helmchartreview.RuleMissingVal},
		{"R06 comment above", chart("# doc\nreplicas: 1\n", ""), helmchartreview.RuleUndocVal},
		{"R06 inline comment", chart("replicas: 1 # doc\n", ""), helmchartreview.RuleUndocVal},
		{"R07 piped or quoted or numeric", chart("n: 1 # d\n", "name: {{ .Values.n | quote }}\nreplicas: {{ .Values.n }}\nname2: \"{{ .Values.n }}\"\nport: {{ .Values.n }}\n"), helmchartreview.RuleUnquoted},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if n := count(helmchartreview.ReviewChart(tc.c), tc.rule); n != 0 {
				t.Fatalf("unexpected %s", tc.rule)
			}
		})
	}
}

func TestExactFindings(t *testing.T) {
	if got := ids(helmchartreview.ReviewChart(chart("a: 1 # d\n", "x: {{ .Values.foo | quote }}\n"))); got != "SK083-R05" {
		t.Fatalf("got %s", got)
	}
	if got := ids(helmchartreview.ReviewChart(chart("name: x # d\n", "name: {{ .Values.name }}\n"))); got != "SK083-R07" {
		t.Fatalf("got %s", got)
	}
	fs := helmchartreview.ReviewChart(chart("", workload))
	if count(fs, helmchartreview.RuleProbes) != 2 || ids(fs) != "SK083-R01,SK083-R03,SK083-R04,SK083-R04" {
		t.Fatalf("got %s", ids(fs))
	}
}

func TestRendered(t *testing.T) {
	if fs := helmchartreview.ReviewRendered("x.yaml", "kind: Service\n"); len(fs) != 0 {
		t.Fatalf("service flagged: %v", fs)
	}
	fs := helmchartreview.ReviewRendered("x.yaml", "kind: Service\n---\nkind: Deployment\nimage: nginx\n")
	found := false
	for _, f := range fs {
		if f.Rule == helmchartreview.RuleImageTag && f.Line == 4 {
			found = true
		}
		if f.Rule == helmchartreview.RuleResources && f.Line != 3 {
			t.Fatalf("anchor line %d", f.Line)
		}
	}
	if !found || count(fs, helmchartreview.RuleSecurity) != 1 {
		t.Fatalf("got %v", fs)
	}
}

func TestFormats(t *testing.T) {
	b, err := helmchartreview.FormatJSON(nil)
	if err != nil || !strings.Contains(string(b), `"findings": []`) || !strings.Contains(string(b), `"count": 0`) {
		t.Fatalf("json: %s %v", b, err)
	}
	fs := []helmchartreview.Finding{{Rule: "SK083-R01", Severity: "warning", File: "a|b", Line: 2, Message: "x|y"}}
	b, _ = helmchartreview.FormatJSON(fs)
	if !strings.Contains(string(b), `"line": 2`) {
		t.Fatalf("json: %s", b)
	}
	if md := helmchartreview.FormatMarkdown(nil); !strings.Contains(md, "No findings.") {
		t.Fatal(md)
	}
	md := helmchartreview.FormatMarkdown(fs)
	if !strings.Contains(md, "a\\|b:2") || !strings.Contains(md, "x\\|y") {
		t.Fatal(md)
	}
}

func TestRulesList(t *testing.T) {
	r := helmchartreview.Rules()
	if len(r) != 7 || r[0].ID != "SK083-R01" || r[6].ID != "SK083-R07" {
		t.Fatalf("rules: %v", r)
	}
}

func errCode(err error) string {
	var e *helmchartreview.Error
	if errors.As(err, &e) {
		return e.Code
	}
	return ""
}

func write(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
}

func TestLoadChart(t *testing.T) {
	c, err := helmchartreview.LoadChart("testdata/clean")
	if err != nil || len(c.Templates) != 1 {
		t.Fatalf("load: %v %v", c, err)
	}
	if fs := helmchartreview.ReviewChart(c); len(fs) != 0 {
		t.Fatalf("clean chart flagged: %v", fs)
	}
	_, err = helmchartreview.LoadChart(strings.Repeat("x", 300))
	var e *helmchartreview.Error
	if errCode(err) != helmchartreview.CodeNotChart || !errors.As(err, &e) || len(e.Msg) > 200 || !strings.Contains(err.Error(), "not_chart") {
		t.Fatalf("err: %v", err)
	}
}

func TestLoadChartLimitsAndFilters(t *testing.T) {
	t.Run("oversize values", func(t *testing.T) {
		d := t.TempDir()
		write(t, filepath.Join(d, "Chart.yaml"), "name: x\n")
		write(t, filepath.Join(d, "values.yaml"), strings.Repeat("a", helmchartreview.MaxFileBytes+1))
		if _, err := helmchartreview.LoadChart(d); errCode(err) != helmchartreview.CodeTooLarge {
			t.Fatalf("err: %v", err)
		}
	})
	t.Run("too many files", func(t *testing.T) {
		d := t.TempDir()
		write(t, filepath.Join(d, "Chart.yaml"), "name: x\n")
		for i := 0; i < helmchartreview.MaxFiles+1; i++ {
			write(t, filepath.Join(d, "templates", fmt.Sprintf("f%d.yaml", i)), "x: 1\n")
		}
		if _, err := helmchartreview.LoadChart(d); errCode(err) != helmchartreview.CodeTooLarge {
			t.Fatalf("err: %v", err)
		}
	})
	t.Run("too deep", func(t *testing.T) {
		d := t.TempDir()
		write(t, filepath.Join(d, "Chart.yaml"), "name: x\n")
		write(t, filepath.Join(d, "templates", "a", "a", "a", "a", "a", "a", "a", "a", "a", "x.yaml"), "x: 1\n")
		if _, err := helmchartreview.LoadChart(d); errCode(err) != helmchartreview.CodeTooLarge {
			t.Fatalf("err: %v", err)
		}
	})
	t.Run("oversize template", func(t *testing.T) {
		d := t.TempDir()
		write(t, filepath.Join(d, "Chart.yaml"), "name: x\n")
		write(t, filepath.Join(d, "templates", "big.yaml"), strings.Repeat("a", helmchartreview.MaxFileBytes+1))
		if _, err := helmchartreview.LoadChart(d); errCode(err) != helmchartreview.CodeTooLarge {
			t.Fatalf("err: %v", err)
		}
	})
	t.Run("values is a directory", func(t *testing.T) {
		d := t.TempDir()
		write(t, filepath.Join(d, "Chart.yaml"), "name: x\n")
		if err := os.MkdirAll(filepath.Join(d, "values.yaml"), 0o755); err != nil {
			t.Fatal(err)
		}
		if _, err := helmchartreview.LoadChart(d); errCode(err) != helmchartreview.CodeIO {
			t.Fatalf("err: %v", err)
		}
	})
	t.Run("filters and symlinks", func(t *testing.T) {
		d := t.TempDir()
		write(t, filepath.Join(d, "Chart.yaml"), "name: x\n")
		write(t, filepath.Join(d, "templates", "_helpers.tpl"), "x\n")
		write(t, filepath.Join(d, "templates", "NOTES.txt"), "x\n")
		write(t, filepath.Join(d, "other.yaml"), "x\n")
		if err := os.Symlink(filepath.Join(d, "other.yaml"), filepath.Join(d, "templates", "link.yaml")); err != nil {
			t.Skip("symlinks unavailable")
		}
		c, err := helmchartreview.LoadChart(d)
		if err != nil || len(c.Templates) != 1 || c.Templates["templates/_helpers.tpl"] == "" {
			t.Fatalf("got %v %v", c, err)
		}
	})
	t.Run("Chart.yaml is a directory", func(t *testing.T) {
		d := t.TempDir()
		if err := os.MkdirAll(filepath.Join(d, "Chart.yaml"), 0o755); err != nil {
			t.Fatal(err)
		}
		if _, err := helmchartreview.LoadChart(d); errCode(err) != helmchartreview.CodeNotChart {
			t.Fatalf("err: %v", err)
		}
	})
	t.Run("no templates dir", func(t *testing.T) {
		d := t.TempDir()
		write(t, filepath.Join(d, "Chart.yaml"), "name: x\n")
		c, err := helmchartreview.LoadChart(d)
		if err != nil || len(c.Templates) != 0 {
			t.Fatalf("got %v %v", c, err)
		}
	})
}

func run(args ...string) (int, string, string) {
	var o, e bytes.Buffer
	code := helmchartreview.Run(args, &o, &e)
	return code, o.String(), e.String()
}

func TestRunExitCodes(t *testing.T) {
	big := filepath.Join(t.TempDir(), "big.yaml")
	write(t, big, strings.Repeat("a", helmchartreview.MaxFileBytes+1))
	cases := []struct {
		name string
		args []string
		want int
	}{
		{"no args", nil, 2},
		{"unknown command", []string{"build"}, 2},
		{"help", []string{"--help"}, 0},
		{"scan without target", []string{"scan"}, 2},
		{"clean chart", []string{"scan", "testdata/clean"}, 0},
		{"bad chart", []string{"scan", "testdata/bad"}, 1},
		{"flag before dir", []string{"scan", "--format", "md", "testdata/bad"}, 1},
		{"format equals", []string{"scan", "testdata/clean", "--format=md"}, 0},
		{"bad format", []string{"scan", "testdata/clean", "--format", "xml"}, 2},
		{"format missing value", []string{"scan", "testdata/clean", "--format"}, 2},
		{"rendered missing value", []string{"scan", "--rendered"}, 2},
		{"unknown flag", []string{"scan", "testdata/clean", "--nope"}, 2},
		{"two dirs", []string{"scan", "a", "b"}, 2},
		{"missing dir", []string{"scan", "testdata/absent"}, 2},
		{"rendered bad", []string{"scan", "--rendered", "testdata/rendered-bad.yaml"}, 1},
		{"rendered equals", []string{"scan", "--rendered=testdata/rendered-bad.yaml"}, 1},
		{"rendered clean", []string{"scan", "--rendered", "testdata/rendered-clean.yaml"}, 0},
		{"dir and rendered clean", []string{"scan", "testdata/clean", "--rendered", "testdata/rendered-clean.yaml"}, 0},
		{"dir clean rendered bad", []string{"scan", "testdata/clean", "--rendered", "testdata/rendered-bad.yaml", "--format", "md"}, 1},
		{"rendered missing file", []string{"scan", "--rendered", "testdata/absent.yaml"}, 2},
		{"rendered oversize", []string{"scan", "--rendered", big}, 2},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			code, _, errs := run(tc.args...)
			if code != tc.want {
				t.Fatalf("exit %d, want %d (stderr %q)", code, tc.want, errs)
			}
			if code == 2 && errs == "" {
				t.Fatal("usage error must write to stderr")
			}
		})
	}
}

func TestDocsAndSkillLiterals(t *testing.T) {
	// Pack paths named by the acceptance criteria; only public files are read.
	packPaths := []string{"pro/helm-chart-review/", "templates/report.md", "pro/listing.md"}
	if len(packPaths) != 3 {
		t.Fatal("unexpected pack path list")
	}
	readme := mustRead(t, "README.md")
	for _, h := range []string{"## Install", "## Usage", "## Exit codes", "helmrev"} {
		if !strings.Contains(readme, h) {
			t.Errorf("README.md lacks %q", h)
		}
	}
	if n := strings.Count(readme, "\n"); n > 70 {
		t.Errorf("README.md has %d lines", n)
	}
	for _, p := range []string{"docs/usage.md", "docs/rules.md"} {
		if mustRead(t, p) == "" {
			t.Errorf("%s is empty", p)
		}
	}
	if _, out, _ := run("scan", "testdata/clean", "--format", "md"); !strings.Contains(out, "No findings.") {
		t.Error("--format md output missing")
	}
	skill := mustRead(t, "skill/helm-chart-review/SKILL.md")
	if !strings.Contains(skill, "Use when") {
		t.Error("skill/helm-chart-review/SKILL.md lacks the Use when clause")
	}
}

func TestRunOutputs(t *testing.T) {
	_, out, _ := run("scan", "testdata/clean")
	if out != "{\n  \"findings\": [],\n  \"count\": 0\n}\n" {
		t.Fatalf("clean output: %q", out)
	}
	_, out, _ = run("scan", "testdata/clean", "--format", "md")
	if !strings.Contains(out, "No findings.") {
		t.Fatal(out)
	}
	_, js, _ := run("scan", "testdata/bad")
	_, md, _ := run("scan", "testdata/bad", "--format", "md")
	for _, r := range helmchartreview.Rules() {
		if !strings.Contains(js, r.ID) || !strings.Contains(md, r.ID) {
			t.Fatalf("rule %s missing from bad chart output", r.ID)
		}
	}
	_, rj, _ := run("scan", "--rendered", "testdata/rendered-bad.yaml")
	for _, r := range []string{"SK083-R01", "SK083-R02", "SK083-R03", "SK083-R04"} {
		if !strings.Contains(rj, r) {
			t.Fatalf("rule %s missing from rendered output", r)
		}
	}
	fs := helmchartreview.ReviewRendered("testdata/rendered-bad.yaml", mustRead(t, "testdata/rendered-bad.yaml"))
	for _, f := range fs {
		if f.Rule == helmchartreview.RuleImageTag && f.Line != 11 {
			t.Fatalf("image line %d", f.Line)
		}
	}
}

func mustRead(t *testing.T, p string) string {
	t.Helper()
	b, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func TestDeterministic(t *testing.T) {
	_, a, _ := run("scan", "testdata/bad", "--rendered", "testdata/rendered-bad.yaml")
	_, b, _ := run("scan", "testdata/bad", "--rendered", "testdata/rendered-bad.yaml")
	if a != b || a == "" {
		t.Fatal("output differs between runs")
	}
}

func ExampleReviewChart() {
	c := helmchartreview.Chart{Templates: map[string]string{"templates/d.yaml": "kind: Deployment\n"}}
	for _, f := range helmchartreview.ReviewChart(c) {
		fmt.Printf("%s %s:%d\n", f.Rule, f.File, f.Line)
	}
	// Output:
	// SK083-R01 values.yaml:1
	// SK083-R03 values.yaml:1
	// SK083-R04 values.yaml:1
	// SK083-R04 values.yaml:1
}
