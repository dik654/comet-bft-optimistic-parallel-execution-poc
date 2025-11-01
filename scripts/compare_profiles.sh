#!/bin/bash

# 프로파일 비교 스크립트
# 여러 실행 모드의 프로파일을 시각적으로 비교합니다

set -e

SCRIPT_DIR="$( cd "$( dirname "${BASH_SOURCE[0]}" )" && pwd )"
PROJECT_DIR="$(dirname "$SCRIPT_DIR")"
PROFILE_DIR="$PROJECT_DIR/profiles"

echo "=== Profile Comparison Tool ==="
echo ""

if [ ! -d "$PROFILE_DIR" ]; then
  echo "Error: Profile directory not found: $PROFILE_DIR"
  echo "Please run benchmarks first using run_all_benchmarks.sh"
  exit 1
fi

# CPU 프로파일 찾기
CPU_PROFILES=($(find "$PROFILE_DIR" -name "cpu_*.prof" | sort))
MEM_PROFILES=($(find "$PROFILE_DIR" -name "mem_*.prof" | sort))

if [ ${#CPU_PROFILES[@]} -eq 0 ]; then
  echo "Error: No CPU profiles found in $PROFILE_DIR"
  echo "Please run benchmarks first using run_all_benchmarks.sh"
  exit 1
fi

echo "Found ${#CPU_PROFILES[@]} CPU profiles"
echo "Found ${#MEM_PROFILES[@]} memory profiles"
echo ""

# 메뉴 표시
echo "Select analysis type:"
echo "  1) CPU Profile (latest)"
echo "  2) Memory Profile (latest)"
echo "  3) CPU Profile (select file)"
echo "  4) Memory Profile (select file)"
echo "  5) Compare multiple CPU profiles"
echo "  6) Generate profile reports"
echo ""
read -p "Enter choice [1-6]: " choice

case $choice in
  1)
    LATEST_CPU="${CPU_PROFILES[-1]}"
    echo "Opening CPU profile: $LATEST_CPU"
    go tool pprof -http=:8080 "$LATEST_CPU"
    ;;
  2)
    LATEST_MEM="${MEM_PROFILES[-1]}"
    echo "Opening memory profile: $LATEST_MEM"
    go tool pprof -http=:8080 "$LATEST_MEM"
    ;;
  3)
    echo ""
    echo "Available CPU profiles:"
    for i in "${!CPU_PROFILES[@]}"; do
      echo "  $i) $(basename ${CPU_PROFILES[$i]})"
    done
    echo ""
    read -p "Select profile number: " idx
    if [ $idx -ge 0 ] && [ $idx -lt ${#CPU_PROFILES[@]} ]; then
      echo "Opening CPU profile: ${CPU_PROFILES[$idx]}"
      go tool pprof -http=:8080 "${CPU_PROFILES[$idx]}"
    else
      echo "Invalid selection"
      exit 1
    fi
    ;;
  4)
    echo ""
    echo "Available memory profiles:"
    for i in "${!MEM_PROFILES[@]}"; do
      echo "  $i) $(basename ${MEM_PROFILES[$i]})"
    done
    echo ""
    read -p "Select profile number: " idx
    if [ $idx -ge 0 ] && [ $idx -lt ${#MEM_PROFILES[@]} ]; then
      echo "Opening memory profile: ${MEM_PROFILES[$idx]}"
      go tool pprof -http=:8080 "${MEM_PROFILES[$idx]}"
    else
      echo "Invalid selection"
      exit 1
    fi
    ;;
  5)
    echo ""
    echo "This will open multiple browser windows for comparison"
    echo "Available CPU profiles:"
    for i in "${!CPU_PROFILES[@]}"; do
      echo "  $(basename ${CPU_PROFILES[$i]})"
    done
    echo ""
    read -p "How many profiles to compare? " count

    ports=()
    for ((i=0; i<count && i<${#CPU_PROFILES[@]}; i++)); do
      port=$((8080 + i))
      ports+=($port)
      echo "Opening ${CPU_PROFILES[$i]} on port $port"
      go tool pprof -http=:$port "${CPU_PROFILES[$i]}" &
    done

    echo ""
    echo "Profiles are running on ports: ${ports[@]}"
    echo "Press Enter to stop all servers..."
    read
    killall pprof || true
    ;;
  6)
    echo ""
    echo "Generating text reports..."
    REPORT_DIR="$PROFILE_DIR/reports"
    mkdir -p "$REPORT_DIR"

    for prof in "${CPU_PROFILES[@]}"; do
      basename=$(basename "$prof" .prof)
      report_file="$REPORT_DIR/${basename}_report.txt"
      echo "Generating report for $basename..."
      go tool pprof -text "$prof" > "$report_file"
      echo "  Saved: $report_file"
    done

    for prof in "${MEM_PROFILES[@]}"; do
      basename=$(basename "$prof" .prof)
      report_file="$REPORT_DIR/${basename}_report.txt"
      echo "Generating report for $basename..."
      go tool pprof -text "$prof" > "$report_file"
      echo "  Saved: $report_file"
    done

    echo ""
    echo "Reports generated in: $REPORT_DIR"
    ;;
  *)
    echo "Invalid choice"
    exit 1
    ;;
esac
