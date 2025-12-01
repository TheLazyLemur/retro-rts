#!/bin/bash
# Run benchmarks with CPU limits to simulate slower hardware

CPU_LIMIT="${1:-0.05}"  # Default 5% of core (~200MHz equivalent on M3)

echo "Step 1: Compiling test binary for Linux ARM64 (full speed)..."
GOOS=linux GOARCH=arm64 go test -c ./game -o /tmp/game_linux.test

echo ""
echo "Step 2: Running benchmarks with --cpus=$CPU_LIMIT"
echo "=================================================="

docker run --rm \
  --cpus="$CPU_LIMIT" \
  -v /tmp/game_linux.test:/game.test:ro \
  arm64v8/debian:stable-slim \
  /game.test -test.bench=. -test.benchmem -test.count=1 -test.timeout=10m
