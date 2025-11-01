#!/bin/bash

# CometBFT 벤치마크 실행 스크립트
# 모든 실행 모드를 비교하고 프로파일링 데이터를 생성합니다

set -e

SCRIPT_DIR="$( cd "$( dirname "${BASH_SOURCE[0]}" )" && pwd )"
PROJECT_DIR="$(dirname "$SCRIPT_DIR")"
BIN_DIR="$PROJECT_DIR/bin"
PROFILE_DIR="$PROJECT_DIR/profiles"

# 디렉토리 생성
mkdir -p "$BIN_DIR"
mkdir -p "$PROFILE_DIR"

echo "=== CometBFT Benchmark Suite ==="
echo ""

# 벤치마크 빌드
echo "Building benchmark tool..."
cd "$PROJECT_DIR"
go build -o "$BIN_DIR/benchmark" ./cmd/benchmark
echo "✓ Build complete"
echo ""

# 벤치마크 설정
TX_COUNTS=(1000 5000 10000)
BLOCK_COUNT=10
WORKERS=8
BATCH_SIZE=100
NAMESPACES=10
CONFLICT_RATES=(0.05 0.1 0.2)

# 결과 파일
RESULTS_FILE="$PROFILE_DIR/benchmark_results_$(date +%Y%m%d_%H%M%S).txt"

echo "Results will be saved to: $RESULTS_FILE"
echo ""

# 각 설정에 대해 벤치마크 실행
for TX_COUNT in "${TX_COUNTS[@]}"; do
  for CONFLICT_RATE in "${CONFLICT_RATES[@]}"; do
    echo "========================================" | tee -a "$RESULTS_FILE"
    echo "Configuration:" | tee -a "$RESULTS_FILE"
    echo "  Transactions: $TX_COUNT" | tee -a "$RESULTS_FILE"
    echo "  Blocks: $BLOCK_COUNT" | tee -a "$RESULTS_FILE"
    echo "  Conflict Rate: $CONFLICT_RATE" | tee -a "$RESULTS_FILE"
    echo "========================================" | tee -a "$RESULTS_FILE"
    echo "" | tee -a "$RESULTS_FILE"

    # 프로파일 파일명
    CPU_PROF="$PROFILE_DIR/cpu_tx${TX_COUNT}_conf${CONFLICT_RATE}.prof"
    MEM_PROF="$PROFILE_DIR/mem_tx${TX_COUNT}_conf${CONFLICT_RATE}.prof"

    # 벤치마크 실행
    "$BIN_DIR/benchmark" \
      -mode all \
      -txs "$TX_COUNT" \
      -blocks "$BLOCK_COUNT" \
      -workers "$WORKERS" \
      -batch "$BATCH_SIZE" \
      -ns "$NAMESPACES" \
      -conflict "$CONFLICT_RATE" \
      -cpuprofile "$CPU_PROF" \
      -memprofile "$MEM_PROF" \
      2>&1 | tee -a "$RESULTS_FILE"

    echo "" | tee -a "$RESULTS_FILE"
    echo "Profiles saved:" | tee -a "$RESULTS_FILE"
    echo "  CPU: $CPU_PROF" | tee -a "$RESULTS_FILE"
    echo "  Memory: $MEM_PROF" | tee -a "$RESULTS_FILE"
    echo "" | tee -a "$RESULTS_FILE"
  done
done

echo ""
echo "=== Benchmark Complete ==="
echo "Results saved to: $RESULTS_FILE"
echo ""
echo "To analyze CPU profile:"
echo "  go tool pprof $PROFILE_DIR/cpu_*.prof"
echo ""
echo "To analyze memory profile:"
echo "  go tool pprof $PROFILE_DIR/mem_*.prof"
echo ""
echo "To visualize in web browser:"
echo "  go tool pprof -http=:8080 $PROFILE_DIR/cpu_*.prof"
