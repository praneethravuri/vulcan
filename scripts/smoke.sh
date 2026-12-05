#!/usr/bin/env bash
# Smoke-check the at binary against the framing DoD.
set -euo pipefail

ROOT="$(cd "$(dirname "$0")/.." && pwd)"
BIN="${AT_BIN:-$ROOT/bin/at}"

if [[ ! -x "$BIN" ]]; then
  mkdir -p "$ROOT/bin"
  (cd "$ROOT" && GOTOOLCHAIN=go1.25.0 go build -o "$BIN" .)
fi

echo "== help =="
"$BIN" --help >/dev/null

echo "== list --json (547) =="
count="$("$BIN" list --json | python3 -c 'import json,sys; d=json.load(sys.stdin); assert d["schema"]=="at.v1" and d["ok"]; print(len(d["data"]["tools"]))')"
[[ "$count" == "547" ]] || { echo "want 547 tools, got $count"; exit 1; }

echo "== describe =="
"$BIN" describe json-formatter --json | python3 -c 'import json,sys; d=json.load(sys.stdin); assert d["ok"] and d["data"]["status"]=="implemented"'

echo "== stub =="
set +e
"$BIN" --json run image-border >/tmp/at-stub.json
code=$?
set -e
[[ "$code" -ne 0 ]] || { echo "stub should fail"; exit 1; }
python3 -c 'import json; d=json.load(open("/tmp/at-stub.json")); assert d["ok"] is False and d["error"]["code"]=="stub"'

run() {
  local id="$1"; shift
  echo "== run $id =="
  "$BIN" --json run "$id" "$@" | python3 -c 'import json,sys; d=json.load(sys.stdin); assert d["ok"], d; print(d["data"].get("stdout","")[:80])'
}

run character-counter "hello world"
run case-converter --case camel "hello_world"
run lowercase "ABC"
run uppercase "abc"
printf '{"z":1,"a":2}' | run json-formatter
printf '{"a":1}' | run json-validator
printf '{"a":1,"b":2}' | run json-minifier
printf 'name,age\nbob,2\n' | run csv-to-json
printf 'a: 1\nb: two\n' | run yaml-json --to json
run base64 "hi"
run base64-decode "aGk="
run hash-generator --algo sha256 "abc"
run uuid-generator
run url-encoder "a b"
run url-decoder "a%20b"
run bytes-converter "1024"
run unix-timestamp
run password-generator --length 12
run pin-generator --length 4
run passphrase-generator --count 3
run jwt-decoder "eyJhbGciOiJub25lIn0.eyJzdWIiOiIxIn0."

echo "smoke ok"
