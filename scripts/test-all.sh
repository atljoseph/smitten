#!/bin/bash
# The full test run: every test, then go vet, then whether the
# README and the guides are what guide/ gives. Prints only failures, unexpected skips and a
# total. Exits 1 when a test, a build, vet or that check fails, or when a test skips that should not.
cd "$(dirname "$0")/.." || exit 1
export PATH="$HOME/.local/bin:$PATH" SMITTEN_REQUIRE_TOOLS=1
log=$(mktemp) || exit 1
trap 'rm -f "$log"' EXIT

go test -count=1 -json ./... >"$log" 2>&1
tests=$?
python3 - "$log" "$tests" <<'PY'
import collections, json, sys
allowed = {"TestMakeJPEG", "TestMakeFixtures"}
out, n = collections.defaultdict(list), collections.Counter()
failed, skipped, other = [], [], []
for line in open(sys.argv[1], errors="replace"):
    try:
        e = json.loads(line)
        action = e["Action"]
    except (ValueError, KeyError, TypeError):
        other.append(line)  # go's own errors are plain text
        continue
    key = (e.get("Package") or e.get("ImportPath", ""), e.get("Test", ""))
    if action in ("output", "build-output"):
        out[key].append(e.get("Output", ""))
    elif action in ("fail", "build-fail"):
        failed.append(key)
    elif action == "skip" and key[1] and key[1] not in allowed:
        skipped.append(key)
    if key[1] and "/" not in key[1] and action in ("pass", "fail", "skip"):
        n[action] += 1
for key in failed:
    print("FAIL", *key)
    print("".join(out[key]))
for key in skipped:
    print("SKIP", *key)
    print("".join(out[key]))
print("".join(other), end="")
print(f"tests: {n['pass']} passed, {n['fail']} failed, {n['skip']} skipped; go test exit {sys.argv[2]}")
sys.exit(1 if failed or skipped or sys.argv[2] != "0" else 0)
PY
report=$?

go vet ./...
vet=$?
echo "go vet exit $vet"

python3 scripts/guide.py --check
guide=$?
echo "guide exit $guide"
[ "$tests" -eq 0 ] && [ "$report" -eq 0 ] && [ "$vet" -eq 0 ] && [ "$guide" -eq 0 ]
