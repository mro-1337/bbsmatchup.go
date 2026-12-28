#!/bin/bash
# Builds every download. The version comes from main.go and nowhere else.
set -e
cd "$(dirname "$0")/.."; SRC=$PWD; GO=${GO:-go}; export CGO_ENABLED=0
V=$(sed -n 's/^const version = "\(.*\)"/\1/p' main.go)
grep -q "^$V " docs/WHATSNEW.txt || { echo "Add $V to docs/WHATSNEW.txt first"; exit 1; }
O=${1:?usage: release.sh output-folder}/v$V; mkdir -p "$O"; P=$(mktemp -d)
b(){ GOOS=$1 GOARCH=$2 GOARM=$3 $GO build -trimpath -ldflags "-s -w" -o "$4" .; }
docs(){ for f in docs/*.txt install-xtrn.ini; do sed "s/@VERSION@/$V/;s/\$/$2/" $f > "$1/$(basename $f)"; done; }
for w in 32:386 64:amd64; do
  d=$P/win${w%:*}; mkdir -p $d; b windows ${w#*:} "" $d/bbsmatchup.exe; docs $d '\r'
  (cd $d && zip -q -9 "$O/bbsmatchup-$V-windows-${w%:*}bit.zip" *.exe *.txt *.ini)
done
L=$P/bbsmatchup; mkdir -p $L
b linux amd64 "" $L/bbsmatchup; b linux 386 "" $L/bbsmatchup-i386; b linux arm64 "" $L/bbsmatchup-arm64; b linux arm 6 $L/bbsmatchup-armv6
docs $L ''; cat >> $L/README.txt <<'T'

LINUX BUILDS IN THIS PACKAGE
  bbsmatchup          64-bit Intel/AMD
  bbsmatchup-i386     32-bit Intel/AMD
  bbsmatchup-arm64    64-bit ARM, such as Raspberry Pi 3 and later
  bbsmatchup-armv6    32-bit ARM, such as older Raspberry Pi systems
  Keep the one that fits your machine and rename it to "bbsmatchup".
T
tar -C $P -czf "$O/bbsmatchup-$V-linux.tar.gz" bbsmatchup
(cd "$SRC/.." && zip -q -9 -r "$O/bbsmatchup-$V-source.zip" "$(basename "$SRC")" -x '*__pycache__*' '*/data/*')
ls -la "$O"
