#!/bin/bash
set -eu
cd "$(dirname "$0")"
check=$(mktemp -d)
trap 'rm -f "$check"/*.service "$check"/*.timer "$check/ascii-aquarium-tv" "$check/ascii-hotspot-portal"; rmdir "$check"' EXIT
install -m755 ascii-aquarium-tv ascii-hotspot-portal "$check/"
for f in *.service *.timer; do
    sed -e "s|/usr/local/bin/ascii-aquarium-tv|$check/ascii-aquarium-tv|" -e "s|/usr/local/libexec/ascii-hotspot-portal|$check/ascii-hotspot-portal|" "$f" > "$check/$f"
done
systemd-analyze verify "$check"/*.service "$check"/*.timer
