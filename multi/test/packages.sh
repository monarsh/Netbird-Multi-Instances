#!/bin/bash
# Installs the deb packages on a disposable systemd host and checks the instance
# life cycle. Needs root. Usage: multi/test/packages.sh <directory with the debs>
set -euxo pipefail
DIR=$(realpath "$1")
export DEBIAN_FRONTEND=noninteractive
CLIENT=("$DIR"/netbird_*_linux_amd64.deb) UI=("$DIR"/netbird-ui_*_linux_amd64.deb)
active() { systemctl is-active --quiet "$1"; }
wait_active() { for _ in $(seq 20); do active "$1" && return 0; sleep 0.5; done; systemctl status "$1"; return 1; }
# set -e ignores a failure of "! command", so negative checks need a function.
refute() { if "$@"; then echo "unexpected success: $*"; exit 1; fi; }

apt-get update -q

# An upgrade from the last build on NetBird 0.85.2 keeps the instances and their data.
OLD=$(mktemp -d); chmod 755 "$OLD"
for p in netbird netbird-ui; do
  curl -fsSL --retry 5 --max-time 120 -o "$OLD/$p.deb" \
    "https://github.com/monarsh/Netbird-Multi-Instances/releases/download/v1.0.0-beta.2/${p}_0.85.2-multi1.0.0-beta.2_linux_amd64.deb"
done
apt-get install -y -q "$OLD/netbird.deb" "$OLD/netbird-ui.deb"
netbird instance add old --management-url https://old.example.com:443
wait_active netbird-old
KEY=$(grep '"PrivateKey"' /var/lib/netbird-old/default.json)

apt-get install -y -q "${CLIENT[@]}" "${UI[@]}"
wait_active netbird; wait_active netbird-old
[ "$(netbird version)" = "$(cat "$(dirname "$0")/../UPSTREAM_VERSION")" ]
grep -q old.example.com /var/lib/netbird-old/default.json
[ "$KEY" = "$(grep '"PrivateKey"' /var/lib/netbird-old/default.json)" ]
touch /etc/iproute2/rt_tables.d/netbird-old.conf
netbird instance remove old --purge
test ! -e /etc/iproute2/rt_tables.d/netbird-old.conf
netbird instance --version

netbird instance add work
netbird instance add home --management-url https://netbird.example.com:443
wait_active netbird-work; wait_active netbird-home; active netbird
netbird instance list | tee /tmp/list
[ "$(grep -c running /tmp/list)" = 3 ]
netbird --instance work status
test -S /var/run/netbird-work.sock
test -d /var/lib/netbird-work
grep -q 'netbird-ui --instance work' /usr/share/applications/netbird-work.desktop
grep -q netbird.example.com /var/lib/netbird-home/default.json
refute grep -q netbird.example.com /var/lib/netbird/default.json
refute netbird instance add work
refute netbird instance add 'Bad Name'

# An upgrade keeps every instance.
apt-get install -y -q --reinstall "${CLIENT[@]}" "${UI[@]}"
wait_active netbird; wait_active netbird-work; wait_active netbird-home

netbird instance remove home --purge
refute active netbird-home
test ! -e /var/lib/netbird-home
active netbird-work; active netbird

# A removal stops all services, and an installation restores them.
touch /etc/iproute2/rt_tables.d/netbird-work.conf
apt-get remove -y -q netbird netbird-ui
refute active netbird-work
test ! -e /etc/iproute2/rt_tables.d/netbird-work.conf
test ! -e /etc/systemd/system/netbird-work.service
test ! -e /usr/share/applications/netbird-work.desktop
apt-get install -y -q "${CLIENT[@]}"
wait_active netbird-work; wait_active netbird
netbird instance remove work --purge
apt-get remove -y -q netbird
