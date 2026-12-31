#!/bin/sh
# VUS, DURATION and MODES tune the load. Set GATEWAY_PID to sample the gateway each second.
set -eu
image=grafana/k6@sha256:3d8e5c7f1d53ec59408c2ffbd9943602a0985ffcbd4a2430ec00f3ffca89796e
samples=$(mktemp)
trap 'rm -f "$samples"' EXIT
result=0
for mode in ${MODES:-direct pinned auto stream shadow}; do
echo "$mode"
: > "$samples"
sampler=
if [ -n "${GATEWAY_PID:-}" ]; then
(while :; do
n=$(curl -s -H "Authorization: Bearer ${ADMIN_KEY:-demo-admin}" http://127.0.0.1:8787/metrics | awk '$1=="stratos_goroutines"{print $2}')
echo "$(ps -o %cpu=,rss= -p "$GATEWAY_PID") ${n:-0}"
sleep 1
done) > "$samples" & sampler=$!
fi
status=0
docker run --rm -i --add-host host.docker.internal:host-gateway -e MODE="$mode" -e VUS="${VUS:-10}" -e DURATION="${DURATION:-5s}" "$image" run --quiet - < benchmarks/load.js || status=$?
if [ -n "$sampler" ]; then
kill "$sampler"; wait "$sampler" 2>/dev/null || true
awk 'NF==3{if($1>c)c=$1;if($2>r)r=$2;if($3>g)g=$3;n++}END{printf "gateway peak over %d samples: cpu %s%% rss %.1f MiB goroutines %d\n",n,c,r/1024,g}' "$samples"
fi
if [ "$status" -ne 0 ]; then
echo "k6 exit $status, see the failed checks above"
result=$status
fi
done
exit "$result"
