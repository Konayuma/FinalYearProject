#!/usr/bin/env bash
# Compare two clean runs without overwriting the analyst's database.
set -euo pipefail
out=${1:-docs/evidence}
mkdir -p "$out"
work=$(mktemp -d)
pid=
cleanup() {
  if [[ -n $pid ]]; then kill "$pid" 2>/dev/null || true; fi
  rm -rf "$work"
}
trap cleanup EXIT
for n in 1 2; do
  ./bin/controlplane -port 0 -db "$work/$n.sqlite" 2>"$work/$n.log" &
  pid=$!
  for i in {1..100}; do
    grep -q 'listening at' "$work/$n.log" && break
    sleep 0.05
  done
  port=$(sed -n 's|.*127.0.0.1:\([0-9]*\) .*|\1|p' "$work/$n.log")
  if [[ -z $port ]]; then cat "$work/$n.log" >&2; exit 1; fi
  ./bin/simulator -port "$port" -run benchmark -streams 8 -seed 42 > "$work/report$n.json"
  ./bin/simulator -port "$port" -check "$work/report$n.json"
  kill "$pid"
  wait "$pid" || true
  pid=
done
python3 - "$work" <<'PY'
import json,sys,pathlib
runs=[json.loads((pathlib.Path(sys.argv[1])/f"report{i}.json").read_text()) for i in (1,2)]
for run in runs:
    m=run["Metrics"]
    assert run["Sent"]==m["Total"]==104 and m["Decisions"]==dict(allow=72,flag=16,block=16)
    assert m["Detected"]==24 and m["FalsePositives"]==8 and m["AllowedLegitimate"]==40 and m["Verified"]==16
    assert [m[k] for k in ("DetectionRate","FalsePositiveRate","ContainmentSuccess","Availability")]==[3/7,1/6,1,5/6]
    assert m["Seal"]["count"]==184 and m["MissingActions"]==m["Unclassified"]==0
    print("104 events reconciled, mean latency (ms)",m["MeanLatencyMS"])
    assert 0<m["MeanLatencyMS"]<100
assert runs[0]["DecisionDigest"]==runs[1]["DecisionDigest"]
print("Both runs match the expected decisions, denominators and rates.")
PY
cp "$work"/report*.json "$out/"
