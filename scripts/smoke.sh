#!/usr/bin/env bash
set -euo pipefail

ROOT="$(cd "$(dirname "$0")/.." && pwd)"
BIN="${VU_BIN:-$ROOT/bin/vu}"

if [[ ! -x "$BIN" ]]; then
  mkdir -p "$ROOT/bin"
  (cd "$ROOT" && GOTOOLCHAIN="${GOTOOLCHAIN:-local}" go build -o "$BIN" .)
fi

echo "== help =="
"$BIN" --help >/dev/null

echo "== list --json (unavailable hidden) =="
"$BIN" list --json | python3 -c 'import json,sys; d=json.load(sys.stdin); assert d["schema"]=="vu.v1" and d["ok"]; total=d["data"]["total"]; tools=d["data"]["tools"]; assert total>0; assert all(t["status"]!="unavailable" for t in tools), "unavailable leaked"; assert all(t["category"] not in {"business","social","utilities","text"} for t in tools); assert len(tools)<total'
echo "== list --category business empty =="
"$BIN" list --json --category business | python3 -c 'import json,sys; d=json.load(sys.stdin); assert d["ok"] and d["data"]["count"]==0, d'
echo "== unavailable pdf-redact =="
set +e
"$BIN" --json run pdf-redact >/tmp/vu-unavail.json
code=$?
set -e
[[ "$code" -ne 0 ]] || { echo "pdf-redact should fail"; exit 1; }
python3 -c 'import json; d=json.load(open("/tmp/vu-unavail.json")); assert d["ok"] is False and d["error"]["code"]=="unavailable", d'
echo "== unavailable voice-recorder =="
set +e
"$BIN" --json run voice-recorder >/tmp/vu-voice.json
code=$?
set -e
[[ "$code" -ne 0 ]] || { echo "voice-recorder should fail"; exit 1; }
python3 -c 'import json; d=json.load(open("/tmp/vu-voice.json")); assert d["ok"] is False and d["error"]["code"]=="unavailable", d; assert "microphone" in d["error"]["message"].lower()'

echo "== describe =="
"$BIN" describe json-formatter --json | python3 -c 'import json,sys; d=json.load(sys.stdin); assert d["ok"] and d["data"]["status"]=="implemented"'

echo "== implemented image-border (needs --in) =="
set +e
"$BIN" --json run image-border >/tmp/vu-image-border.json
code=$?
set -e
[[ "$code" -ne 0 ]] || { echo "image-border without --in should fail"; exit 1; }
python3 -c 'import json; d=json.load(open("/tmp/vu-image-border.json")); assert d["ok"] is False and d["error"]["code"]!="stub", d'

run() {
  local id="$1"; shift
  echo "== run $id =="
  "$BIN" --json run "$id" "$@" | python3 -c 'import json,sys; d=json.load(sys.stdin); assert d["ok"], d; print(d["data"].get("stdout","")[:80])'
}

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
run password-generator --length 12
run pin-generator --length 4
run passphrase-generator --count 3
run jwt-decoder "eyJhbGciOiJub25lIn0.eyJzdWIiOiIxIn0."

echo "== run json-path exact int =="
"$BIN" --json run json-path --path '$.id' '{"id":9007199254740993}' | python3 -c 'import json,sys; d=json.load(sys.stdin); assert d["ok"], d; assert "9007199254740993" in d["data"]["stdout"], d'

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

WAVE3_TMP="$(mktemp -d)"
echo "hello wave3" > "$WAVE3_TMP/a.txt"
echo "other" > "$WAVE3_TMP/b.txt"
echo "== run zip-create =="
"$BIN" --json run zip-create "$WAVE3_TMP/a.txt" "$WAVE3_TMP/b.txt" --out "$WAVE3_TMP/out.zip" | python3 -c 'import json,sys; d=json.load(sys.stdin); assert d["ok"], d'
echo "== run zip-browser =="
"$BIN" --json run zip-browser --in "$WAVE3_TMP/out.zip" | python3 -c 'import json,sys; d=json.load(sys.stdin); assert d["ok"], d; assert d["data"]["meta"]["count"]==2, d'
echo "== run file-hash =="
"$BIN" --json run file-hash --in "$WAVE3_TMP/a.txt" --algo sha256 | python3 -c 'import json,sys; d=json.load(sys.stdin); assert d["ok"], d; assert len(d["data"]["meta"]["hex"])==64'
echo "== run mime-lookup =="
"$BIN" --json run mime-lookup .png | python3 -c 'import json,sys; d=json.load(sys.stdin); assert d["ok"], d; assert "image/png" in d["data"]["stdout"]'
echo "== run text-to-pdf =="
"$BIN" --json run text-to-pdf "smoke pdf" --out "$WAVE3_TMP/smoke.pdf" | python3 -c 'import json,sys; d=json.load(sys.stdin); assert d["ok"], d'
echo "== run pdf-page-counter =="
"$BIN" --json run pdf-page-counter --in "$WAVE3_TMP/smoke.pdf" | python3 -c 'import json,sys; d=json.load(sys.stdin); assert d["ok"], d; assert d["data"]["meta"]["pages"]==1, d'
echo "== run pdf-to-text =="
"$BIN" --json run pdf-to-text --in "$WAVE3_TMP/smoke.pdf" | python3 -c 'import json,sys; d=json.load(sys.stdin); assert d["ok"], d; assert "smoke pdf" in d["data"]["stdout"], d'
echo "== run images-to-pdf =="
"$BIN" --json run images-to-pdf --in "$IMG_TMP/in.png" --out "$WAVE3_TMP/from-img.pdf" | python3 -c 'import json,sys; d=json.load(sys.stdin); assert d["ok"], d'

echo "== run checksum-verify fail =="
python3 - <<PY >"$WAVE3_TMP/bad.sha256"
print("0"*64 + "  $WAVE3_TMP/a.txt")
PY
set +e
"$BIN" --json run checksum-verify --algo sha256 --in "$WAVE3_TMP/bad.sha256" >/tmp/vu-checksum.json
code=$?
set -e
[[ "$code" -ne 0 ]] || { echo "checksum mismatch should fail"; exit 1; }
python3 -c 'import json; d=json.load(open("/tmp/vu-checksum.json")); assert d["ok"] is False; assert d["data"]["meta"]["ok"] is False; assert "stdout" in d["data"]'
echo "== run checksum-verify fail plain =="
set +e
"$BIN" run checksum-verify --algo sha256 --in "$WAVE3_TMP/bad.sha256" >/tmp/vu-checksum-plain.out
code=$?
set -e
[[ "$code" -ne 0 ]] || { echo "plain checksum mismatch should fail"; exit 1; }
python3 -c 't=open("/tmp/vu-checksum-plain.out").read(); assert "\"ok\": false" in t and "mismatch" in t, t[:400]'
echo "== run pdf-validate fail =="
echo "not a pdf" >"$WAVE3_TMP/bad.pdf"
set +e
"$BIN" --json run pdf-validate --in "$WAVE3_TMP/bad.pdf" >/tmp/vu-pdf-validate.json
code=$?
set -e
[[ "$code" -ne 0 ]] || { echo "invalid pdf should fail"; exit 1; }
python3 -c 'import json; d=json.load(open("/tmp/vu-pdf-validate.json")); assert d["ok"] is False; assert d["data"]["meta"]["valid"] is False; assert "stdout" in d["data"]'
MEDIA_TMP="$(mktemp -d)"
echo "== run tone-generator =="
"$BIN" --json run tone-generator --freq 440 --seconds 0.05 --rate 8000 --out "$MEDIA_TMP/tone.wav" | python3 -c 'import json,sys; d=json.load(sys.stdin); assert d["ok"], d'
python3 -c 'import pathlib; b=pathlib.Path("'"$MEDIA_TMP"'/tone.wav").read_bytes(); assert b[:4]==b"RIFF" and b[8:12]==b"WAVE"'
echo "== run noise-generator =="
"$BIN" --json run noise-generator --seconds 0.05 --rate 8000 --out "$MEDIA_TMP/noise.wav" | python3 -c 'import json,sys; d=json.load(sys.stdin); assert d["ok"], d'
echo "== run dtmf-generator =="
"$BIN" --json run dtmf-generator --seconds 0.05 --rate 8000 --out "$MEDIA_TMP/dtmf.wav" "12" | python3 -c 'import json,sys; d=json.load(sys.stdin); assert d["ok"], d'
echo "== run gif-maker =="
"$BIN" --json run gif-maker --delay 100 --out "$MEDIA_TMP/out.gif" "$IMG_TMP/in.png" "$IMG_TMP/in.png" | python3 -c 'import json,sys; d=json.load(sys.stdin); assert d["ok"], d'
echo "== run gif-frames =="
"$BIN" --json run gif-frames --in "$MEDIA_TMP/out.gif" --out "$MEDIA_TMP/frames" | python3 -c 'import json,sys; d=json.load(sys.stdin); assert d["ok"] and d["data"]["meta"]["frames"]>=1, d'
rm -rf "$IMG_TMP" "$WAVE3_TMP" "$MEDIA_TMP"

run json-diff '{"a":1}' '{"a":2}'

echo "== catalog regen check =="
python3 "$ROOT/scripts/gen-catalog.py"

echo "smoke ok"
