#!/bin/sh

set -e
set -u

/usr/bin/netbird instance apply-all desktop-entries || true

# Restart every netbird-ui process that is running, one per instance.
for pid in $(pgrep -f '^/usr/bin/netbird-ui( --instance [a-z0-9-]+)?$' || true)
do
  command="$(tr '\0' ' ' < /proc/"${pid}"/cmdline)"
  uid="$(cat /proc/"${pid}"/loginuid)"
  # loginuid can be 4294967295 (-1) if not set, fall back to process uid
  if [ "${uid}" = "4294967295" ] || [ "${uid}" = "-1" ]; then
    uid="$(stat -c '%u' /proc/"${pid}")"
  fi
  username="$(id -nu "${uid}")"
  # Only re-run if it was already running
  kill "${pid}" 2>/dev/null || true
  su - "${username}" -c "nohup ${command} > /dev/null 2>&1 &"
done
