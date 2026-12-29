#!/usr/bin/env bash
# Builds each report figure as its own cropped PDF (vector, fonts embedded),
# for use with \includegraphics in another document.
#
#   docs/report/build-figures.sh            # writes to docs/report/figures/pdf/
#   docs/report/build-figures.sh OUT_DIR
set -euo pipefail
cd "$(dirname "$0")"
out="${1:-figures/pdf}"
mkdir -p "$out"
tmp="$(mktemp -d)"
trap 'rm -rf "$tmp"' EXIT

# output name : source in figures/
for pair in er-diagram:er prereq-chain:prereq-chain write-skew:write-skew \
            architecture:architecture search-latency:search-latency; do
  name=${pair%%:*} src=${pair#*:}
  xelatex -interaction=nonstopmode -halt-on-error -output-directory="$tmp" -jobname="$name" \
    "\def\figname{$src}\input{figures/standalone}" > "$tmp/$name.out" \
    || { tail -30 "$tmp/$name.out"; exit 1; }
  cp "$tmp/$name.pdf" "$out/"
  echo "built $out/$name.pdf"
done
