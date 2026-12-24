#!/bin/sh

# Delete the application menu entries that "netbird instance add" created.
case "$1" in
  "0" | "remove" | "purge")
    for entry in /usr/share/applications/netbird-*.desktop
    do
      if grep -q '^Exec=.*/usr/bin/netbird-ui --instance ' "${entry}" 2>/dev/null; then
        rm -f "${entry}"
      fi
    done
    ;;
esac
exit 0
