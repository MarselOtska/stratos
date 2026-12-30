#!/bin/sh
set -eu
for mode in direct pinned auto stream shadow; do
echo "$mode"
docker run --rm -i --add-host host.docker.internal:host-gateway -e MODE="$mode" -e VUS="${VUS:-10}" -e DURATION="${DURATION:-5s}" grafana/k6@sha256:3d8e5c7f1d53ec59408c2ffbd9943602a0985ffcbd4a2430ec00f3ffca89796e run --quiet - < benchmarks/load.js
done
