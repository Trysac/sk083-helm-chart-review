#!/bin/sh
# SK083-R02: image tag is latest or empty.
# Usage: check-image-tags.sh CHART_DIR  (prints file:line: RULE message; exit 0/1/2)
if [ "$#" -ne 1 ] || [ ! -d "$1" ]; then
  echo "usage: check-image-tags.sh CHART_DIR" >&2
  exit 2
fi
chart="$1"
out=$(
  for file in "$chart/values.yaml" "$chart"/templates/*.yaml "$chart"/templates/*.yml; do
    [ -f "$file" ] || continue
    awk -v file="$file" '
      function clean(s,   q) {
        q = "\047"
        sub(/[ \t]+#.*$/, "", s)
        gsub(/^[ \t]+|[ \t]+$/, "", s)
        gsub("^[\"" q "]|[\"" q "]$", "", s)
        return s
      }
      /^[ \t]*tag:/ {
        v = $0; sub(/^[ \t]*tag:/, "", v); v = clean(v)
        if (v == "" || v == "latest" || v == "null" || v == "~")
          print file ":" NR ": SK083-R02 image tag is latest or empty"
      }
      /^[ \t]*(- +)?image:[ \t]*[^ \t]/ {
        v = $0; sub(/^[ \t]*(- +)?image:/, "", v); v = clean(v)
        if (v == "") { print file ":" NR ": SK083-R02 image is empty"; next }
        if (index(v, "{{") > 0) {
          if (v ~ /:latest$/) print file ":" NR ": SK083-R02 image uses the latest tag"
          next
        }
        if (substr(v, 1, 1) ~ /[{|>[]/ || index(v, "@") > 0) next
        n = split(v, parts, "/"); last = parts[n]
        if (index(last, ":") == 0 || last ~ /:latest$/) print file ":" NR ": SK083-R02 image has no tag or uses latest"
      }
    ' "$file"
  done
)
if [ -n "$out" ]; then
  printf '%s\n' "$out"
  exit 1
fi
exit 0
