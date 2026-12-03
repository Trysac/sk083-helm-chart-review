package helmchartreview

import (
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

const (
	// MaxFileBytes is the largest file the loader accepts.
	MaxFileBytes = 1 << 20
	// MaxFiles is the largest number of template files the loader accepts.
	MaxFiles = 500
	maxDepth = 8
	maxMsg   = 200
)

// Stable error codes carried by Error.
const (
	CodeUsage    = "usage"
	CodeIO       = "io"
	CodeNotChart = "not_chart"
	CodeTooLarge = "too_large"
)

// Rule identifiers.
const (
	RuleResources  = "SK083-R01"
	RuleImageTag   = "SK083-R02"
	RuleSecurity   = "SK083-R03"
	RuleProbes     = "SK083-R04"
	RuleMissingVal = "SK083-R05"
	RuleUndocVal   = "SK083-R06"
	RuleUnquoted   = "SK083-R07"
)

// Error is the library error type; Code is stable and machine readable.
type Error struct {
	Code string
	Msg  string
}

// Error implements the error interface.
func (e *Error) Error() string { return "helmchartreview: " + e.Code + ": " + e.Msg }

func trunc(s string) string {
	r := []rune(s)
	if len(r) > maxMsg {
		return string(r[:maxMsg])
	}
	return s
}

func newErr(code, msg string) *Error { return &Error{Code: code, Msg: trunc(msg)} }

// Finding is one rule violation.
type Finding struct {
	Rule     string `json:"rule"`
	Severity string `json:"severity"`
	File     string `json:"file"`
	Line     int    `json:"line"`
	Message  string `json:"message"`
}

// RuleInfo describes a rule.
type RuleInfo struct {
	ID       string
	Severity string
	Title    string
}

var rules = []RuleInfo{
	{RuleResources, "warning", "no resources requests/limits by default"},
	{RuleImageTag, "error", "image tag is latest or empty"},
	{RuleSecurity, "error", "securityContext absent or unsafe"},
	{RuleProbes, "warning", "no liveness/readiness probes"},
	{RuleMissingVal, "error", "value used in a template is missing from values.yaml"},
	{RuleUndocVal, "warning", "undocumented value"},
	{RuleUnquoted, "warning", "unquoted value in a YAML-sensitive position"},
}

// Rules returns the rules implemented by the library.
func Rules() []RuleInfo { return append([]RuleInfo(nil), rules...) }

func newFinding(id, file string, line int, msg string) Finding {
	sev := "warning"
	for _, r := range rules {
		if r.ID == id {
			sev = r.Severity
		}
	}
	return Finding{Rule: id, Severity: sev, File: file, Line: line, Message: trunc(msg)}
}

func sortFindings(f []Finding) {
	sort.SliceStable(f, func(i, j int) bool {
		a, b := f[i], f[j]
		if a.File != b.File {
			return a.File < b.File
		}
		if a.Line != b.Line {
			return a.Line < b.Line
		}
		if a.Rule != b.Rule {
			return a.Rule < b.Rule
		}
		return a.Message < b.Message
	})
}

// Chart is the in-memory form of a chart: values.yaml text and templates by relative path.
type Chart struct {
	Values    string
	Templates map[string]string
}

func readLimited(path string) (string, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", newErr(CodeIO, "cannot open "+path+": "+err.Error())
	}
	defer f.Close()
	b, err := io.ReadAll(io.LimitReader(f, MaxFileBytes+1))
	if err != nil {
		return "", newErr(CodeIO, "cannot read "+path+": "+err.Error())
	}
	if len(b) > MaxFileBytes {
		return "", newErr(CodeTooLarge, path+" exceeds the size limit")
	}
	return string(b), nil
}

// LoadChart reads Chart.yaml-rooted chart files from dir. Symlinks are never followed.
func LoadChart(dir string) (Chart, error) {
	fi, err := os.Stat(filepath.Join(dir, "Chart.yaml"))
	if err != nil || !fi.Mode().IsRegular() {
		return Chart{}, newErr(CodeNotChart, "Chart.yaml not found in "+dir)
	}
	c := Chart{Templates: map[string]string{}}
	vp := filepath.Join(dir, "values.yaml")
	if _, serr := os.Stat(vp); serr == nil {
		v, rerr := readLimited(vp)
		if rerr != nil {
			return Chart{}, rerr
		}
		c.Values = v
	}
	root := filepath.Join(dir, "templates")
	if _, serr := os.Stat(root); serr != nil {
		return c, nil
	}
	count := 0
	werr := filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return newErr(CodeIO, "cannot read templates: "+err.Error())
		}
		rel, _ := filepath.Rel(dir, p)
		rel = filepath.ToSlash(rel)
		if strings.Count(rel, "/") > maxDepth {
			return newErr(CodeTooLarge, "templates nested too deeply")
		}
		if d.IsDir() || d.Type()&fs.ModeSymlink != 0 {
			return nil
		}
		ext := strings.ToLower(filepath.Ext(p))
		if ext != ".yaml" && ext != ".yml" && ext != ".tpl" {
			return nil
		}
		count++
		if count > MaxFiles {
			return newErr(CodeTooLarge, "too many template files")
		}
		t, rerr := readLimited(p)
		if rerr != nil {
			return rerr
		}
		c.Templates[rel] = t
		return nil
	})
	if werr != nil {
		return Chart{}, werr
	}
	return c, nil
}

type doc struct {
	name string
	text string
	base int
}

type loc struct {
	file string
	line int
	text string
}

func splitLines(s string) []string {
	return strings.Split(strings.ReplaceAll(s, "\r\n", "\n"), "\n")
}

func grep(docs []doc, re *regexp.Regexp) []loc {
	var out []loc
	for _, d := range docs {
		for i, l := range splitLines(d.text) {
			if re.MatchString(l) {
				out = append(out, loc{d.name, d.base + i + 1, l})
			}
		}
	}
	return out
}

var (
	reLimits    = regexp.MustCompile(`^[[:space:]]*(?:- +)?(limits|requests):`)
	reSecCtx    = regexp.MustCompile(`^[[:space:]]*(?:- +)?securityContext:`)
	rePriv      = regexp.MustCompile(`^[[:space:]]*(?:- +)?(privileged|allowPrivilegeEscalation):[[:space:]]*"?true"?[[:space:]]*(#.*)?$`)
	reRootFalse = regexp.MustCompile(`^[[:space:]]*(?:- +)?runAsNonRoot:[[:space:]]*"?false"?[[:space:]]*(#.*)?$`)
	reRootTrue  = regexp.MustCompile(`^[[:space:]]*(?:- +)?runAsNonRoot:[[:space:]]*("?true"?|[{][{])`)
	reLive      = regexp.MustCompile(`^[[:space:]]*(?:- +)?livenessProbe:`)
	reReady     = regexp.MustCompile(`^[[:space:]]*(?:- +)?readinessProbe:`)
	reImage     = regexp.MustCompile(`^[[:space:]]*(?:- +)?image:[[:space:]]*([^[:space:]].*)$`)
	reTag       = regexp.MustCompile(`^[[:space:]]*tag:(.*)$`)
	reKind      = regexp.MustCompile(`^kind:[[:space:]]*"?(Deployment|StatefulSet|DaemonSet|Job|CronJob|Pod|ReplicaSet)"?[[:space:]]*(#.*)?$`)
	reValRef    = regexp.MustCompile(`[.]Values((?:[.][A-Za-z_][A-Za-z0-9_]*)+)`)
	reUnquoted  = regexp.MustCompile(`^[[:space:]]*(?:- +)?([A-Za-z0-9_.-]+):[[:space:]]+[{][{]-?[[:space:]]*([.]Values(?:[.][A-Za-z0-9_]+)+)[[:space:]]*-?[}][}][[:space:]]*$`)
	reKey       = regexp.MustCompile(`^([A-Za-z0-9_.-]+):(?:[[:space:]]+(.*))?$`)
)

func cleanScalar(s string) string {
	if i := strings.Index(s, " #"); i >= 0 {
		s = s[:i]
	}
	return strings.Trim(strings.TrimSpace(s), "\"'")
}

func imageBad(ref string) bool {
	if ref == "" {
		return true
	}
	if strings.Contains(ref, "{{") {
		return strings.HasSuffix(ref, ":latest")
	}
	switch ref[0] {
	case '{', '[', '|', '>':
		return false
	}
	if strings.Contains(ref, "@") {
		return false
	}
	last := ref[strings.LastIndex(ref, "/")+1:]
	i := strings.Index(last, ":")
	return i < 0 || last[i+1:] == "latest"
}

func checkWorkload(docs []doc, anchor loc) []Finding {
	var out []Finding
	if len(grep(docs, reLimits)) == 0 {
		out = append(out, newFinding(RuleResources, anchor.file, anchor.line, "no resources requests/limits defined"))
	}
	for _, m := range grep(docs, reImage) {
		ref := cleanScalar(reImage.FindStringSubmatch(m.text)[1])
		if imageBad(ref) {
			out = append(out, newFinding(RuleImageTag, m.file, m.line, fmt.Sprintf("image %q has the latest tag or no tag", ref)))
		}
	}
	for _, m := range grep(docs, reTag) {
		switch cleanScalar(reTag.FindStringSubmatch(m.text)[1]) {
		case "", "latest", "null", "~":
			out = append(out, newFinding(RuleImageTag, m.file, m.line, "image tag is latest or empty"))
		}
	}
	sec := grep(docs, reSecCtx)
	if len(sec) == 0 {
		out = append(out, newFinding(RuleSecurity, anchor.file, anchor.line, "securityContext is absent"))
	} else {
		for _, m := range grep(docs, rePriv) {
			out = append(out, newFinding(RuleSecurity, m.file, m.line, "privileged or privilege escalation enabled"))
		}
		falses := grep(docs, reRootFalse)
		for _, m := range falses {
			out = append(out, newFinding(RuleSecurity, m.file, m.line, "runAsNonRoot is false"))
		}
		if len(grep(docs, reRootTrue)) == 0 && len(falses) == 0 {
			out = append(out, newFinding(RuleSecurity, sec[0].file, sec[0].line, "securityContext does not set runAsNonRoot: true"))
		}
	}
	if len(grep(docs, reLive)) == 0 {
		out = append(out, newFinding(RuleProbes, anchor.file, anchor.line, "no livenessProbe defined"))
	}
	if len(grep(docs, reReady)) == 0 {
		out = append(out, newFinding(RuleProbes, anchor.file, anchor.line, "no readinessProbe defined"))
	}
	return out
}

type valEntry struct{ children bool }

type topKey struct {
	name       string
	line       int
	documented bool
}

type valuesInfo struct {
	entries map[string]*valEntry
	top     []topKey
}

func parseValues(text string) valuesInfo {
	info := valuesInfo{entries: map[string]*valEntry{}}
	type frame struct {
		indent int
		path   string
	}
	var stack []frame
	skip := -1
	prevComment := false
	for i, raw := range splitLines(text) {
		line := strings.TrimRight(raw, " \t")
		trim := strings.TrimLeft(line, " \t")
		if trim == "" {
			prevComment = false
			continue
		}
		if strings.HasPrefix(trim, "#") {
			prevComment = true
			continue
		}
		indent := len(line) - len(trim)
		isList := trim == "-" || strings.HasPrefix(trim, "- ")
		if skip >= 0 {
			if indent > skip || (indent == skip && isList) {
				prevComment = false
				continue
			}
			skip = -1
		}
		if isList {
			skip = indent
			prevComment = false
			continue
		}
		m := reKey.FindStringSubmatch(trim)
		if m == nil {
			prevComment = false
			continue
		}
		for len(stack) > 0 && stack[len(stack)-1].indent >= indent {
			stack = stack[:len(stack)-1]
		}
		parent := ""
		if len(stack) > 0 {
			parent = stack[len(stack)-1].path
			info.entries[parent].children = true
		}
		path := parent + "." + m[1]
		info.entries[path] = &valEntry{}
		stack = append(stack, frame{indent, path})
		if indent == 0 {
			documented := prevComment || strings.Contains(" "+m[2], " #")
			info.top = append(info.top, topKey{m[1], i + 1, documented})
		}
		prevComment = false
	}
	return info
}

func missingPath(info valuesInfo, path string) string {
	cur := ""
	for _, s := range strings.Split(path[1:], ".") {
		parent := cur
		cur += "." + s
		if _, ok := info.entries[cur]; ok {
			continue
		}
		if parent == "" || info.entries[parent].children {
			return cur
		}
		return ""
	}
	return ""
}

func numericKey(k string) bool {
	switch k {
	case "replicas", "port", "containerPort", "targetPort", "nodePort", "revisionHistoryLimit",
		"minReplicas", "maxReplicas", "completions", "parallelism", "backoffLimit":
		return true
	}
	return strings.HasSuffix(k, "Seconds") || strings.HasSuffix(k, "Threshold") || strings.HasSuffix(k, "Port")
}

func checkTemplates(tdocs []doc, info valuesInfo) []Finding {
	var out []Finding
	for _, d := range tdocs {
		for i, l := range splitLines(d.text) {
			trim := strings.TrimSpace(l)
			if strings.HasPrefix(trim, "#") || strings.HasPrefix(trim, "{{/*") {
				continue
			}
			for _, m := range reValRef.FindAllStringSubmatch(l, -1) {
				if bad := missingPath(info, m[1]); bad != "" {
					out = append(out, newFinding(RuleMissingVal, d.name, i+1, fmt.Sprintf("value .Values%s is not defined in values.yaml", bad)))
				}
			}
			if m := reUnquoted.FindStringSubmatch(l); m != nil && !numericKey(m[1]) {
				out = append(out, newFinding(RuleUnquoted, d.name, i+1, fmt.Sprintf("key %q renders %s unquoted; pipe it through quote", m[1], m[2])))
			}
		}
	}
	return out
}

// ReviewChart applies every rule to a chart and returns sorted findings.
func ReviewChart(c Chart) []Finding {
	names := make([]string, 0, len(c.Templates))
	for n := range c.Templates {
		names = append(names, n)
	}
	sort.Strings(names)
	vdoc := doc{"values.yaml", c.Values, 0}
	var tdocs []doc
	for _, n := range names {
		tdocs = append(tdocs, doc{n, c.Templates[n], 0})
	}
	info := parseValues(c.Values)
	out := []Finding{}
	if len(grep(tdocs, reKind)) > 0 {
		out = append(out, checkWorkload(append([]doc{vdoc}, tdocs...), loc{file: "values.yaml", line: 1})...)
	}
	out = append(out, checkTemplates(tdocs, info)...)
	for _, k := range info.top {
		if !k.documented {
			out = append(out, newFinding(RuleUndocVal, "values.yaml", k.line, fmt.Sprintf("top-level value %q has no comment", k.name)))
		}
	}
	sortFindings(out)
	return out
}

// ReviewRendered applies rules R01 to R04 to each workload document of rendered YAML.
func ReviewRendered(name, text string) []Finding {
	lines := splitLines(text)
	out := []Finding{}
	start := 0
	flush := func(end int) {
		for i := start; i < end; i++ {
			if reKind.MatchString(lines[i]) {
				seg := strings.Join(lines[start:end], "\n")
				out = append(out, checkWorkload([]doc{{name, seg, start}}, loc{file: name, line: i + 1})...)
				return
			}
		}
	}
	for i, l := range lines {
		if strings.TrimRight(l, " \t") == "---" {
			flush(i)
			start = i + 1
		}
	}
	flush(len(lines))
	sortFindings(out)
	return out
}

type report struct {
	Findings []Finding `json:"findings"`
	Count    int       `json:"count"`
}

// FormatJSON renders findings as indented JSON.
func FormatJSON(findings []Finding) ([]byte, error) {
	if findings == nil {
		findings = []Finding{}
	}
	b, err := json.MarshalIndent(report{findings, len(findings)}, "", "  ")
	if err != nil {
		return nil, err
	}
	return append(b, '\n'), nil
}

func escapeCell(s string) string { return strings.ReplaceAll(s, "|", "\\|") }

// FormatMarkdown renders findings as a Markdown report.
func FormatMarkdown(findings []Finding) string {
	var b strings.Builder
	b.WriteString("# Helm chart review\n\n")
	fmt.Fprintf(&b, "Findings: %d\n\n", len(findings))
	if len(findings) == 0 {
		b.WriteString("No findings.\n")
		return b.String()
	}
	b.WriteString("| Rule | Severity | Location | Message |\n|---|---|---|---|\n")
	for _, f := range findings {
		fmt.Fprintf(&b, "| %s | %s | %s:%d | %s |\n", f.Rule, f.Severity, escapeCell(f.File), f.Line, escapeCell(f.Message))
	}
	return b.String()
}

type options struct{ dir, rendered, format string }

const usageText = "usage: helmrev scan [CHART_DIR] [--rendered FILE] [--format json|md]\n"

func parseArgs(args []string) (options, error) {
	o := options{format: "json"}
	for i := 0; i < len(args); i++ {
		a := args[i]
		name, val, hasVal := a, "", false
		if strings.HasPrefix(a, "--") {
			if k := strings.Index(a, "="); k >= 0 {
				name, val, hasVal = a[:k], a[k+1:], true
			}
		}
		switch name {
		case "--format", "--rendered":
			if !hasVal {
				if i+1 >= len(args) {
					return o, newErr(CodeUsage, name+" requires a value")
				}
				i++
				val = args[i]
			}
			if name == "--format" {
				o.format = val
			} else {
				o.rendered = val
			}
		default:
			if strings.HasPrefix(a, "-") {
				return o, newErr(CodeUsage, "unknown flag "+a)
			}
			if o.dir != "" {
				return o, newErr(CodeUsage, "only one chart directory is allowed")
			}
			o.dir = a
		}
	}
	if o.format != "json" && o.format != "md" {
		return o, newErr(CodeUsage, "format must be json or md")
	}
	if o.dir == "" && o.rendered == "" {
		return o, newErr(CodeUsage, "a chart directory or --rendered FILE is required")
	}
	return o, nil
}

// Run executes the helmrev CLI and returns the process exit code (0, 1 or 2).
func Run(args []string, stdout, stderr io.Writer) int {
	if len(args) == 1 && (args[0] == "-h" || args[0] == "--help" || args[0] == "help") {
		fmt.Fprint(stdout, usageText)
		return 0
	}
	if len(args) == 0 || args[0] != "scan" {
		fmt.Fprint(stderr, usageText)
		return 2
	}
	fail := func(err error) int {
		fmt.Fprintf(stderr, "helmrev: %v\n", err)
		return 2
	}
	o, err := parseArgs(args[1:])
	if err != nil {
		fmt.Fprint(stderr, usageText)
		return fail(err)
	}
	findings := []Finding{}
	if o.dir != "" {
		c, lerr := LoadChart(o.dir)
		if lerr != nil {
			return fail(lerr)
		}
		findings = append(findings, ReviewChart(c)...)
	}
	if o.rendered != "" {
		text, rerr := readLimited(o.rendered)
		if rerr != nil {
			return fail(rerr)
		}
		findings = append(findings, ReviewRendered(filepath.ToSlash(o.rendered), text)...)
	}
	sortFindings(findings)
	if o.format == "md" {
		fmt.Fprint(stdout, FormatMarkdown(findings))
	} else {
		b, jerr := FormatJSON(findings)
		if jerr != nil {
			return fail(jerr)
		}
		_, _ = stdout.Write(b)
	}
	if len(findings) > 0 {
		return 1
	}
	return 0
}
