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
if [[ "$baseline" == "$report" ]]; then
  echo 'The report and first-round directories must be different.' >&2
  exit 2
fi
if [[ -L "$report/prototype" ]]; then
  echo 'Use a report directory with its own prototype captures.' >&2
  exit 2
fi
node tools/visual/prototype.cjs "$prototype" "$report"
if [[ "${YINGXIA_VISUAL_REUSE_ART:-}" != 1 ]]; then
  python3 tools/visual/report.py art "$report"
fi
mkdir -p "$report/tango"
YINGXIA_SCREENSHOTS="$report/tango" YINGXIA_VISUAL_ART="$report/art" \
  YINGXIA_VISUAL_INTERACTIONS="$report/prototype/interactions.json" \
  go test ./internal/appui -count=1 -run '^TestHeadlessPages$'
python3 tools/visual/report.py compare "$report" "$baseline"
