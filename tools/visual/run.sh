#!/usr/bin/env bash
set -euo pipefail

if [[ $# -ne 2 && $# -ne 3 ]]; then
  echo 'Usage: tools/visual/run.sh PROTOTYPE REPORT_DIR [BASELINE_DIR]' >&2
  exit 2
fi
prototype="$(cd "$(dirname "$1")" && pwd)/$(basename "$1")"
mkdir -p "$2"
report="$(cd "$2" && pwd)"
baseline=
if [[ $# -eq 3 ]]; then
  baseline="$(cd "$3" && pwd)"
fi
cd "$(dirname "$0")/../.."
if [[ -z "$baseline" ]]; then
  node tools/visual/prototype.cjs "$prototype" "$report"
  python3 tools/visual/report.py art "$report"
else
  test "$baseline" != "$report"
  if [[ -L "$report/prototype" ]]; then
    rm "$report/prototype"
  fi
  if [[ -e "$report/prototype" ]]; then
    echo "Refusing to replace existing $report/prototype" >&2
    exit 2
  fi
  ln -s "$baseline/prototype" "$report/prototype"
fi
art_root="${baseline:-$report}/art"
mkdir -p "$report/tango"
YINGXIA_SCREENSHOTS="$report/tango" YINGXIA_VISUAL_ART="$art_root" \
  go test ./internal/appui -count=1 -run '^TestHeadlessPages$'
python3 tools/visual/report.py compare "$report" "$baseline"
