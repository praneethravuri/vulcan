#!/usr/bin/env bash
# Smoke-check the vu binary against the framing DoD.
set -euo pipefail

ROOT="$(cd "$(dirname "$0")/.." && pwd)"
BIN="${VU_BIN:-$ROOT/bin/vu}"

if [[ ! -x "$BIN" ]]; then
  mkdir -p "$ROOT/bin"
  (cd "$ROOT" && GOTOOLCHAIN="${GOTOOLCHAIN:-local}" go build -o "$BIN" .)
fi

echo "== help =="
"$BIN" --help >/dev/null

echo "== list --json (547) =="
count="$("$BIN" list --json | python3 -c 'import json,sys; d=json.load(sys.stdin); assert d["schema"]=="vu.v1" and d["ok"]; print(len(d["data"]["tools"]))')"
[[ "$count" == "547" ]] || { echo "want 547 tools, got $count"; exit 1; }

echo "== describe =="
"$BIN" describe json-formatter --json | python3 -c 'import json,sys; d=json.load(sys.stdin); assert d["ok"] and d["data"]["status"]=="implemented"'

echo "== stub =="
set +e
"$BIN" --json run image-border >/tmp/vu-stub.json
code=$?
set -e
[[ "$code" -ne 0 ]] || { echo "stub should fail"; exit 1; }
python3 -c 'import json; d=json.load(open("/tmp/vu-stub.json")); assert d["ok"] is False and d["error"]["code"]=="stub"'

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

IMG_TMP="$(mktemp -d)"
python3 - <<'PY' "$IMG_TMP/in.png"
import struct, sys, zlib
path = sys.argv[1]
def chunk(tag, data):
    return struct.pack(">I", len(data)) + tag + data + struct.pack(">I", zlib.crc32(tag + data) & 0xffffffff)
raw = b"".join(b"\x00" + bytes([255,0,0,0,255,0,0,0,255]) for _ in range(3))
open(path, "wb").write(
    b"\x89PNG\r\n\x1a\n"
    + chunk(b"IHDR", struct.pack(">IIBBBBB", 3, 3, 8, 2, 0, 0, 0))
    + chunk(b"IDAT", zlib.compress(raw))
    + chunk(b"IEND", b"")
)
PY
echo "== run image-dimensions =="
"$BIN" --json run image-dimensions --in "$IMG_TMP/in.png" | python3 -c 'import json,sys; d=json.load(sys.stdin); assert d["ok"], d; m=d["data"]["meta"]; assert m["width"]==3 and m["height"]==3, m'
echo "== run image-resize =="
"$BIN" --json run image-resize --in "$IMG_TMP/in.png" --out "$IMG_TMP/out.png" --width 6 --height 6 | python3 -c 'import json,sys; d=json.load(sys.stdin); assert d["ok"], d'
rm -rf "$IMG_TMP"

echo "smoke ok"
