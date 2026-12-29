#!/usr/bin/env bash
# Builds report.pdf with XeLaTeX (twice, so cross-references resolve).
set -euo pipefail
cd "$(dirname "$0")"
for pass in 1 2; do
  xelatex -interaction=nonstopmode -halt-on-error report.tex > build.log || { tail -40 build.log; exit 1; }
done
grep -E "LaTeX Warning: (Reference|Citation)" build.log || true
echo "Built $(pwd)/report.pdf"
