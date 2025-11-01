# CometBFT Optimistic Parallel Execution POC

CometBFT(Tendermint 개선 버전)의 여러 트랜잭션 실행 모드를 구현하고 성능을 비교하는 Proof of Concept입니다.

## 🎯 개요

이 프로젝트는 블록체인 트랜잭션 처리의 다양한 최적화 방법을 구현하고 비교합니다:

1. **Sequential (순차 실행)**: 전통적인 순차 처리 방식
2. **Optimistic Parallel (낙관적 병렬 실행)**: 충돌 감지 및 재실행을 통한 병렬 처리
3. **Pipeline (파이프라인)**: 파싱, 검증, 실행 단계를 분리한 파이프라인 처리
4. **Batch (배치)**: 여러 트랜잭션을 배치로 묶어서 처리

## 📊 실행 모드 비교

### 1. Sequential (순차 실행)
- **장점**: 간단하고 예측 가능
- **단점**: 멀티코어 활용 불가
- **사용 케이스**: 충돌이 많은 워크로드

### 2. Optimistic Parallel (낙관적 병렬 실행)
- **장점**: 충돌이 적을 때 높은 성능
- **단점**: 충돌 시 재실행 오버헤드
- **사용 케이스**: 네임스페이스 분리가 잘 된 워크로드

### 3. Pipeline (파이프라인)
- **장점**: 각 단계를 병렬로 처리
- **단점**: 파이프라인 깊이에 따른 레이턴시 증가
- **사용 케이스**: 각 단계의 비용이 비슷한 워크로드

### 4. Batch (배치)
- **장점**: 배치 단위로 최적화 가능
- **단점**: 배치 크기 튜닝 필요
- **사용 케이스**: 대용량 트랜잭션 처리

## 🚀 빠른 시작

### 사전 요구사항

- Go 1.24 이상
- Git

### 설치 및 빌드

```bash
# 저장소 클론
git clone https://github.com/dik654/comet-bft-optimistic-parallel-execution-poc.git
cd comet-bft-optimistic-parallel-execution-poc

# 의존성 설치
go mod download

# 벤치마크 도구 빌드
go build -o bin/benchmark ./cmd/benchmark

# (선택) ABCI 애플리케이션 빌드
go build -o bin/appd ./cmd/appd
```

## 📈 벤치마크 실행

### 기본 벤치마크 (모든 모드 비교)

```bash
./bin/benchmark -mode all -txs 10000 -blocks 10
```

### 특정 모드만 실행

```bash
# 순차 실행
./bin/benchmark -mode sequential -txs 10000 -blocks 10

# 낙관적 병렬 실행
./bin/benchmark -mode optimistic -txs 10000 -blocks 10 -workers 8

# 파이프라인 실행
./bin/benchmark -mode pipeline -txs 10000 -blocks 10

# 배치 실행
./bin/benchmark -mode batch -txs 10000 -blocks 10 -batch 100 -workers 8
```

### CPU 프로파일링과 함께 실행

```bash
./bin/benchmark -mode all -txs 10000 -blocks 10 \
  -cpuprofile cpu.prof \
  -memprofile mem.prof
```

### pprof HTTP 서버와 함께 실행

```bash
# pprof 서버를 6060 포트에서 실행
./bin/benchmark -mode all -txs 10000 -blocks 10 -pprof :6060

# 다른 터미널에서 프로파일 확인
go tool pprof http://localhost:6060/debug/pprof/profile
go tool pprof http://localhost:6060/debug/pprof/heap
```

### 고급 옵션

```bash
./bin/benchmark \
  -mode all \
  -txs 50000 \           # 블록당 트랜잭션 수
  -blocks 20 \           # 실행할 블록 수
  -workers 8 \           # 병렬 워커 수
  -batch 200 \           # 배치 크기
  -ns 10 \               # 네임스페이스 수
  -conflict 0.2 \        # 충돌률 (0.0-1.0)
  -cpuprofile cpu.prof \ # CPU 프로파일 파일
  -memprofile mem.prof   # 메모리 프로파일 파일
```

## 📊 프로파일 분석

### CPU 프로파일 분석

```bash
# CPU 프로파일 분석
go tool pprof cpu.prof

# 상위 함수 확인
(pprof) top

# 특정 함수의 호출 그래프
(pprof) list Execute

# 웹 인터페이스로 시각화
go tool pprof -http=:8080 cpu.prof
```

### 메모리 프로파일 분석

```bash
# 메모리 프로파일 분석
go tool pprof mem.prof

# 메모리 사용량 상위 항목
(pprof) top

# 웹 인터페이스로 시각화
go tool pprof -http=:8080 mem.prof
```

### 라이브 프로파일링

```bash
# 실시간 CPU 프로파일
go tool pprof http://localhost:6060/debug/pprof/profile?seconds=30

# 실시간 메모리 프로파일
go tool pprof http://localhost:6060/debug/pprof/heap

# 고루틴 프로파일
go tool pprof http://localhost:6060/debug/pprof/goroutine

# 블록 프로파일
go tool pprof http://localhost:6060/debug/pprof/block
```

## 📁 프로젝트 구조

```
.
├── cmd/
│   ├── appd/          # ABCI 애플리케이션 서버
│   ├── bench/         # RPC 벤치마크 클라이언트
│   └── benchmark/     # 실행 모드 벤치마크 도구
├── internal/
│   ├── app/           # ABCI 애플리케이션 로직
│   ├── exec/          # 실행 모드 구현
│   │   ├── executor.go    # 공통 인터페이스
│   │   ├── sequential.go  # 순차 실행
│   │   ├── optimistic.go  # 낙관적 병렬 실행
│   │   ├── pipeline.go    # 파이프라인 실행
│   │   └── batch.go       # 배치 실행
│   └── metrics/       # 성능 메트릭 수집
├── scripts/           # 유틸리티 스크립트
└── README.md
```

## 🔬 벤치마크 결과 예시

```
=== Overall Metrics ===
Total Blocks: 40
Total Txs: 400000
Total Conflicts: 1234
Total Retries: 567
Average TPS: 125432.56
Block Latency - Avg: 79.234ms, Min: 45.123ms, Max: 156.789ms

=== Mode Statistics ===

[Sequential]
  Blocks: 10
  Txs: 100000
  Total Time: 1.234s
  Avg Block Time: 123.4ms
  Avg TPS: 81003.24
  Conflicts: 0
  Retries: 0
  Conflict Rate: 0.00%

[OptimisticParallel]
  Blocks: 10
  Txs: 100000
  Total Time: 456ms
  Avg Block Time: 45.6ms
  Avg TPS: 219298.25
  Conflicts: 823
  Retries: 234
  Conflict Rate: 0.82%

[Pipeline]
  Blocks: 10
  Txs: 100000
  Total Time: 678ms
  Avg Block Time: 67.8ms
  Avg TPS: 147492.63
  Conflicts: 0
  Retries: 0
  Conflict Rate: 0.00%

[Batch]
  Blocks: 10
  Txs: 100000
  Total Time: 543ms
  Avg Block Time: 54.3ms
  Avg TPS: 184162.06
  Conflicts: 0
  Retries: 0
  Conflict Rate: 0.00%
```

## 🛠️ 스크립트

### 전체 벤치마크 실행

```bash
./scripts/run_all_benchmarks.sh
```

### 프로파일 비교

```bash
./scripts/compare_profiles.sh
```

## 📚 참고 자료

- [CometBFT Documentation](https://docs.cometbft.com/)
- [Go pprof Documentation](https://golang.org/pkg/net/http/pprof/)
- [Optimistic Concurrency Control](https://en.wikipedia.org/wiki/Optimistic_concurrency_control)

## 🤝 기여

이슈와 풀 리퀘스트를 환영합니다!

## 📄 라이선스

MIT License
