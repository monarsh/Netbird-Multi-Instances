#!/bin/bash
# Runs the tests of the packages that the multi-instance changes touch.
set -uo pipefail
cd "$(dirname "$0")/../.."
LOG=$(mktemp); trap 'rm -f "$LOG"' EXIT

# The other tests of this package change the routes of the host.
go test -run 'TestEntryExists|RoutingTableName|DropIn' ./client/internal/routemanager/systemops || exit 1

go test ./client/internal/instance/... ./client/cmd/... ./client/net/... ./client/configs/... \
  ./client/internal/daemonaddr/... ./client/internal/ipcauth/... ./client/internal/profilemanager/... \
  ./client/internal/dns/... ./client/internal/updater/... ./client/mdm/... ./client/ssh/config/... ./client/server/... \
  ./client/ui ./client/ui/services/... ./client/ui/preferences/... ./client/ui/i18n/... 2>&1 | tee "$LOG" && exit 0

# Some upstream tests pick a random port that another process can take first. A
# second failure of the same package is a real one.
mapfile -t failed < <(awk '$1 == "FAIL" && NF > 1 { print $2 }' "$LOG" | sort -u)
[ ${#failed[@]} -gt 0 ] || exit 1
echo "RETRY ${failed[*]}"
go test -count=1 "${failed[@]}"
