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
# Keep the last report readable if either capture is interrupted. A sibling
# staging directory also keeps the relative links to the first-round report.
capture="$(mktemp -d "$(dirname "$report")/.yingxia-visual.XXXXXX")"
trap 'rm -rf "$capture"' EXIT
trap 'exit 130' INT
trap 'exit 143' TERM
if [[ "${YINGXIA_VISUAL_REUSE_ART:-}" == 1 ]]; then
  cp -R "$report/art" "$capture/art"
fi
node tools/visual/prototype.cjs "$prototype" "$capture"
if [[ "${YINGXIA_VISUAL_REUSE_ART:-}" != 1 ]]; then
  python3 tools/visual/report.py art "$capture"
fi
mkdir -p "$capture/tango"
YINGXIA_SCREENSHOTS="$capture/tango" YINGXIA_VISUAL_ART="$capture/art" \
  YINGXIA_VISUAL_INTERACTIONS="$capture/prototype/interactions.json" \
  YINGXIA_WINDOW_SCREENSHOTS="$capture/windows" \
  go test ./internal/appui -count=1 -run '^(TestHeadlessPages|TestDesktopWindowChrome)$'
status=0
python3 tools/visual/report.py compare "$capture" "$baseline" || status=$?
# Publish failed visual comparisons for review, provided the report is complete.
for file in index.html scores.json positions.json; do
  if [[ ! -s "$capture/$file" ]]; then
    echo "No complete visual report was generated." >&2
    exit 1
  fi
done
for directory in art prototype tango pair heat windows; do
  if [[ -e "$report/$directory" ]]; then
    mv "$report/$directory" "$capture/$directory.previous"
  fi
  mv "$capture/$directory" "$report/$directory"
done
for file in index.html scores.json positions.json positions-first-round.json; do
  if [[ -f "$capture/$file" ]]; then
    mv "$capture/$file" "$report/$file"
  fi
done
exit "$status"
