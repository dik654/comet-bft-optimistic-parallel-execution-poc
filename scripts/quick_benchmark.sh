#!/bin/bash

# 빠른 벤치마크 실행 스크립트
# 기본 설정으로 모든 모드를 빠르게 비교합니다

set -e

SCRIPT_DIR="$( cd "$( dirname "${BASH_SOURCE[0]}" )" && pwd )"
PROJECT_DIR="$(dirname "$SCRIPT_DIR")"
BIN_DIR="$PROJECT_DIR/bin"
PROFILE_DIR="$PROJECT_DIR/profiles"

# 디렉토리 생성
mkdir -p "$BIN_DIR"
mkdir -p "$PROFILE_DIR"

echo "=== Quick Benchmark ==="
echo ""

# 벤치마크 빌드
echo "Building benchmark tool..."
cd "$PROJECT_DIR"
go build -o "$BIN_DIR/benchmark" ./cmd/benchmark
echo "✓ Build complete"
echo ""

# 기본 설정
TX_COUNT=${1:-10000}
BLOCK_COUNT=${2:-10}
CONFLICT_RATE=${3:-0.1}

echo "Configuration:"
echo "  Transactions per block: $TX_COUNT"
echo "  Blocks: $BLOCK_COUNT"
echo "  Conflict rate: $CONFLICT_RATE"
echo ""

# 프로파일 파일
CPU_PROF="$PROFILE_DIR/quick_cpu.prof"
MEM_PROF="$PROFILE_DIR/quick_mem.prof"

# 벤치마크 실행
"$BIN_DIR/benchmark" \
  -mode all \
  -txs "$TX_COUNT" \
  -blocks "$BLOCK_COUNT" \
  -workers 8 \
  -batch 100 \
  -ns 10 \
  -conflict "$CONFLICT_RATE" \
  -cpuprofile "$CPU_PROF" \
  -memprofile "$MEM_PROF"

echo ""
echo "=== Quick Benchmark Complete ==="
echo ""
echo "Profiles saved:"
echo "  CPU: $CPU_PROF"
echo "  Memory: $MEM_PROF"
echo ""
echo "To visualize CPU profile:"
echo "  go tool pprof -http=:8080 $CPU_PROF"
echo ""
echo "To visualize memory profile:"
echo "  go tool pprof -http=:8080 $MEM_PROF"
