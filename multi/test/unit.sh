#!/bin/bash
# Runs the tests of the packages that the multi-instance changes touch.
set -euo pipefail
cd "$(dirname "$0")/../.."
go test "$@" ./client/internal/instance/... ./client/cmd/... ./client/net/... ./client/configs/... \
  ./client/internal/daemonaddr/... ./client/internal/ipcauth/... ./client/internal/profilemanager/... \
  ./client/internal/dns/... ./client/ssh/config/... ./client/server/... \
  ./client/ui ./client/ui/services/... ./client/ui/preferences/... ./client/ui/i18n/...
