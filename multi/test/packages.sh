#!/bin/bash
# Installs the deb packages on a disposable systemd host and checks the instance
# life cycle. Needs root. Usage: multi/test/packages.sh <directory with the debs>
set -euxo pipefail
DIR=$(realpath "$1")
export DEBIAN_FRONTEND=noninteractive
CLIENT=("$DIR"/netbird_*_linux_amd64.deb) UI=("$DIR"/netbird-ui_*_linux_amd64.deb)
# set -e ignores a failure of "! command", so negative checks need a function.
refute() { if "$@"; then echo "unexpected success: $*"; exit 1; fi; }
active() { systemctl is-active --quiet "$1"; }
wait_# set -e ignores a failure of "! command", so negative checks need a function.
refute() { if "$@"; then echo "unexpected success: $*"; exit 1; fi; }
active() { for _ in $(seq 20); do active "$1" && return 0; sleep 0.5; done; systemctl status "$1"; return 1; }

apt-get update -q
apt-get install -y -q "${CLIENT[@]}" "${UI[@]}"
wait_active netbird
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
apt-get remove -y -q netbird netbird-ui
refute active netbird-work
test ! -e /etc/systemd/system/netbird-work.service
test ! -e /usr/share/applications/netbird-work.desktop
apt-get install -y -q "${CLIENT[@]}"
wait_active netbird-work; wait_active netbird
netbird instance remove work --purge
apt-get remove -y -q netbird
