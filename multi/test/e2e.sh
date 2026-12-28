#!/bin/bash
# End-to-end test of two instances on one host. Needs root. Everything runs in
# its own network and mount namespaces, so the machine itself is not changed.
# Usage: multi/test/e2e.sh <netbird binary> <netbird combined server binary>
set -u
for t in ip nft ping curl python3; do command -v $t >/dev/null || { echo "missing tool: $t"; exit 2; }; done
NB=$(realpath "$1") SRV=$(realpath "$2")
ROOT=$(cd "$(dirname "$0")/../.." && pwd)
W=$(mktemp -d); PIDS=(); FAILED=0
NS=(nbt-srv nbt-host nbt-pa nbt-pb nbt-srvb)
cleanup() {
  kill "${PIDS[@]}" 2>/dev/null; sleep 2; kill -9 "${PIDS[@]}" 2>/dev/null
  for n in "${NS[@]}"; do ip netns del "$n" 2>/dev/null; done
  ip link del nbt-br 2>/dev/null
  if [ "$FAILED" = 0 ]; then rm -rf "$W"; else echo "logs: $W"; fi
}
trap cleanup EXIT
check() { local d=$1; shift; if "$@" >/dev/null 2>&1; then echo "PASS $d"; else echo "FAIL $d"; FAILED=1; fi; }
retry() { for _ in $(seq ${TRIES:-40}); do "$@" >/dev/null 2>&1 && return 0; sleep 0.5; done; return 1; }

# One bridge connects both servers, the host under test and one peer per network.
ip netns add nbt-srv
ip -n nbt-srv link add br0 type bridge; ip -n nbt-srv addr add 10.99.0.1/24 dev br0; ip -n nbt-srv link set br0 up; ip -n nbt-srv link set lo up
i=2
for n in nbt-host nbt-pa nbt-pb nbt-srvb; do
  ip netns add $n
  ip -n nbt-srv link add v$i type veth peer name eth0 netns $n
  ip -n nbt-srv link set v$i master br0 up
  ip -n $n addr add 10.99.0.$i/24 dev eth0; ip -n $n link set eth0 up; ip -n $n link set lo up
  ip -n $n route add default via 10.99.0.1
  i=$((i+1))
done

# box runs a command in a namespace with private state directories.
box() {
  local ns=$1; shift; mkdir -p "$W/$ns"/{run,lib,log,etc}
  ip netns exec "$ns" unshare -m bash -c '
    d=$1; shift; mount --make-rprivate /
    mkdir -p "$d/etcfs/u" "$d/etcfs/w"; mount -t tmpfs none "$d/etcfs"; mkdir -p "$d/etcfs/u" "$d/etcfs/w"
    mount --bind "$d/run" /var/run; mount --bind "$d/lib" /var/lib; mount --bind "$d/log" /var/log
    [ -f "$d/etc/resolv.conf" ] || echo "nameserver 10.99.0.1" > "$d/etc/resolv.conf"
    if [ -d "$d/etcdir" ] ; then :; else cp -a /etc "$d/etcdir"; rm -f "$d/etcdir/resolv.conf"; cp "$d/etc/resolv.conf" "$d/etcdir/resolv.conf"; fi
    umount -l /etc/resolv.conf 2>/dev/null; mount --bind "$d/etcdir" /etc
    unset HTTP_PROXY HTTPS_PROXY http_proxy https_proxy ALL_PROXY all_proxy
    exec "$@"' _ "$W/$ns" "$@"
}

server() { # name port namespace address
  mkdir -p "$W/$1"
  # The server downloads these databases when they are missing.
  cp "$ROOT"/management/server/testdata/{GeoLite2-City_20240305.mmdb,geonames_20240305.db} "$W/$1/"
  cat > "$W/$1/config.yaml" <<Y
server:
  listenAddress: ":$2"
  exposedAddress: "http://$4:$2"
  metricsPort: $(($2+1))
  healthcheckAddress: ":$(($2+2))"
  stunPorts: [$(($2+3))]
  logLevel: "info"
  logFile: "console"
  authSecret: "test-secret"
  dataDir: "$W/$1"
  disableAnonymousMetrics: true
  disableGeoliteUpdate: true
  auth: {issuer: "http://$4:$2/oauth2"}
  store: {engine: sqlite, encryptionKey: "$(head -c32 /dev/urandom | base64)"}
Y
  env -u HTTP_PROXY -u HTTPS_PROXY -u http_proxy -u https_proxy NB_SETUP_PAT_ENABLED=true \
    ip netns exec "$3" "$SRV" --config "$W/$1/config.yaml" > "$W/$1/log" 2>&1 & PIDS+=($!)
}
api() { # address:port method path body
  ip netns exec nbt-srv curl -sS --noproxy '*' -X "$2" -H "Authorization: Token ${TOKEN:-}" -H 'Content-Type: application/json' "http://$1/api$3" ${4:+-d "$4"}
}
field() { python3 -Ic "import json,sys;print(json.load(sys.stdin)['$1'])"; }
setupkey() { # address:port
  retry api "$1" GET /instance
  TOKEN=$(api "$1" POST /setup '{"email":"a@example.com","password":"Passw0rd!Passw0rd!","name":"a","create_pat":true}' | field personal_access_token)
  api "$1" POST /setup-keys '{"name":"k","type":"reusable","expires_in":86400,"auto_groups":[],"usage_limit":0,"ephemeral":false}' | field key
}

A=10.99.0.1:18000 B=10.99.0.5:18100
server srvA 18000 nbt-srv 10.99.0.1; server srvB 18100 nbt-srvb 10.99.0.5
KA=$(setupkey $A); KB=$(setupkey $B)
[ -n "$KA" ] && [ -n "$KB" ] || { echo "FAIL server setup"; FAILED=1; tail -n 5 "$W/srvA/log" "$W/srvB/log"; exit 1; }

daemon() { local ns=$1; shift; box "$ns" "$NB" "$@" service run --log-level debug >> "$W/$ns.out" 2>&1 & PIDS+=($!); }
box nbt-host bash -c 'printf "{\"work\": 1}" > /etc/netbird-instances.json'
box nbt-host "$NB" --instance work instance configure --management-url "http://$B"
daemon nbt-host; daemon nbt-host --instance work; daemon nbt-pa; daemon nbt-pb
for s in nbt-host/run/netbird.sock nbt-host/run/netbird-work.sock nbt-pa/run/netbird.sock nbt-pb/run/netbird.sock; do check "socket $s" retry test -S "$W/$s"; done

up() { local ns=$1; shift; box "$ns" timeout 60 "$NB" "$@"; }
check "peer A up" up nbt-pa up --hostname peera --management-url http://$A --setup-key "$KA"
check "peer B up" up nbt-pb up --hostname peerb --management-url http://$B --setup-key "$KB"
check "default instance up" up nbt-host up --hostname hosta --management-url http://$A --setup-key "$KA"
check "work instance up" up nbt-host --instance work up --hostname hostb --setup-key "$KB"
ipof() { ip -n "$1" -4 -o addr show "$2" | awk '{print $4}' | cut -d/ -f1; }
PA=$(ipof nbt-pa wt0) PB=$(ipof nbt-pb wt0) HA=$(ipof nbt-host wt0) HB=$(ipof nbt-host wt-work)
echo "networks: A $HA->$PA  B $HB->$PB"
png() { ip netns exec "$1" ping -c1 -W1 "$2"; }
check "host reaches peer A" retry png nbt-host "$PA"
check "host reaches peer B" retry png nbt-host "$PB"
check "peer A reaches host" retry png nbt-pa "$HA"
check "peer B reaches host" retry png nbt-pb "$HB"
if [ -n "${VERBOSE:-}" ]; then
  box nbt-host "$NB" status; box nbt-host "$NB" --instance work status
  ip netns exec nbt-host bash -c 'ip rule; ip route show table 7120; ip route show table 7121; nft list ruleset; ip -br addr'
  cat "$W/nbt-host/etcdir/resolv.conf"
fi
for t in 7120:netbird 7121:netbird-work; do
  check "routing table name ${t#*:}" grep -qxP "${t%:*}\t${t#*:}" "$W/nbt-host/etcdir/iproute2/rt_tables.d/${t#*:}.conf"
done
check "work down" up nbt-host --instance work down
check "default instance survives work down" retry png nbt-host "$PA"
check "work rules are gone" bash -c '! ip netns exec nbt-host nft list ruleset | grep -q netbird-work'
check "default rules remain" bash -c 'ip netns exec nbt-host nft list ruleset | grep -qi "netbird-rt"'
check "work up again" up nbt-host --instance work up
check "default down" up nbt-host down
check "work instance survives default down" retry png nbt-host "$PB"
check "resolv.conf restored after both go down" bash -c "$(declare -f box); W=$W; box nbt-host $NB --instance work down; ! grep -qi netbird $W/nbt-host/etcdir/resolv.conf"
exit $FAILED
