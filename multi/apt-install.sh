#!/bin/bash
# Installs build packages on a runner. A package mirror sometimes stalls, so
# every attempt has a time limit. Usage: multi/apt-install.sh <package>...
export DEBIAN_FRONTEND=noninteractive
OPTS=(-q -o Acquire::Retries=3 -o Acquire::http::Timeout=20 -o Acquire::https::Timeout=20)
for attempt in 1 2 3; do
  timeout -k 10 90 apt-get "${OPTS[@]}" update &&
    timeout -k 10 300 apt-get "${OPTS[@]}" install -y --no-install-recommends "$@" && exit 0
  echo "attempt $attempt failed"
  dpkg --configure -a
done
exit 1
