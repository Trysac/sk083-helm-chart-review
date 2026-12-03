#!/bin/sh
# SK083-R05: .Values.x used in a template but missing from values.yaml (top-level keys).
# Usage: check-values-refs.sh CHART_DIR  (prints file:line: RULE message; exit 0/1/2)
if [ "$#" -ne 1 ] || [ ! -f "$1/values.yaml" ]; then
  echo "usage: check-values-refs.sh CHART_DIR (needs values.yaml)" >&2
  exit 2
fi
vals="$1/values.yaml"
chart="$1"
set --
for file in "$chart"/templates/*.yaml "$chart"/templates/*.yml; do
  if [ -f "$file" ]; then set -- "$@" "$file"; fi
done
if [ "$#" -eq 0 ]; then
  exit 0
fi
out=$(awk -v vals="$vals" '
  BEGIN { skip = -1; depth = 0 }
  FILENAME == vals {
    if ($0 ~ /^[ \t]*(#|$)/) next
    text = $0
    sub(/[ \t]+$/, "", text)
    t = text
    sub(/^[ \t]+/, "", t)
    ind = length(text) - length(t)
    if (skip >= 0) {
      if (ind > skip || (ind == skip && t ~ /^-( |$)/)) next
      skip = -1
    }
    if (t ~ /^-( |$)/) { skip = ind; next }
    if (t !~ /^[A-Za-z0-9_.-]+:/) next
    k = t
    sub(/:.*/, "", k)
    while (depth > 0 && ind <= indents[depth]) depth--
    depth++
    indents[depth] = ind
    if (depth > 1) { path[depth] = path[depth - 1] "." k; haschild[path[depth - 1]] = 1 }
    else path[depth] = k
    known[path[depth]] = 1
    next
  }
  /^[ \t]*(#|\{\{\/\*)/ { next }
  {
    line = $0
    while (match(line, /\.Values(\.[A-Za-z_][A-Za-z0-9_]*)+/)) {
      ref = substr(line, RSTART + 8, RLENGTH - 8)
      n = split(ref, parts, ".")
      cur = ""
      for (i = 1; i <= n; i++) {
        cur = (i == 1) ? parts[i] : cur "." parts[i]
        if (!(cur in known)) {
          print FILENAME ":" FNR ": SK083-R05 value .Values." cur " is not defined in values.yaml"
          break
        }
        if (!(cur in haschild)) break
      }
      line = substr(line, RSTART + RLENGTH)
    }
  }
' "$vals" "$@")
if [ -n "$out" ]; then
  printf '%s\n' "$out"
  exit 1
fi
exit 0
