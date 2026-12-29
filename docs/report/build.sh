#!/usr/bin/env bash
# Builds report.pdf: the figures first (XeLaTeX, see build-figures.sh), then
# the paper (pdfLaTeX, run twice so cross-references resolve).
#
# Needs a TeX Live with IEEEtran and the CJK package and fonts. On BasicTeX:
#   tlmgr --usermode install ieeetran cjk arphic enumitem preprint multirow courier
set -euo pipefail
cd "$(dirname "$0")"
./build-figures.sh > /dev/null
for pass in 1 2; do
  pdflatex -interaction=nonstopmode -halt-on-error report.tex > build.log || { tail -40 build.log; exit 1; }
done
grep -E "LaTeX Warning: (Reference|Citation)|Overfull" build.log || true
echo "Built $(pwd)/report.pdf"
