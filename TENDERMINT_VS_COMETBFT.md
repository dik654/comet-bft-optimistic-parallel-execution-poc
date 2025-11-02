# Tendermint vs CometBFT: 코드 레벨 비교

## 역사적 배경

### Tendermint (2014-2023)
- **개발사**: Tendermint Inc. (후에 Ignite로 변경)
- **패키지**: `github.com/tendermint/tendermint`
- **마지막 버전**: v0.34.x, v0.35.x
- **ABCI**: 0.17.x

### CometBFT (2023-)
- **개발사**: Informal Systems (커뮤니티 주도)
- **패키지**: `github.com/cometbft/cometbft`
- **현재 버전**: v1.0.x (우리 프로젝트)
- **ABCI**: 2.0 (ABCI++)

**분기 이유**: Tendermint Inc.가 Cosmos SDK 개발에 집중하면서 Tendermint Core의 유지보수가 소홀해짐. 커뮤니티가 포크하여 CometBFT 시작.

---

## ABCI 버전별 비교

### ABCI 0.17.x (Tendermint)

#### 블록 처리 흐름
```
BeginBlock → DeliverTx (N번) → EndBlock → Commit
```

#### 코드 예시 (Tendermint)
```go
// Tendermint ABCI 0.17
type Application interface {
    // 블록 시작
    BeginBlock(RequestBeginBlock) ResponseBeginBlock

    // 트랜잭션 하나씩 실행
    DeliverTx(RequestDeliverTx) ResponseDeliverTx

    // 블록 종료
    EndBlock(RequestEndBlock) ResponseEndBlock

    // 커밋
    Commit() ResponseCommit

    // 트랜잭션 검증
    CheckTx(RequestCheckTx) ResponseCheckTx
}

// 실제 구현
func (app *MyApp) BeginBlock(req RequestBeginBlock) ResponseBeginBlock {
    // 블록 헤더 정보 처리
    app.currentBlock = req.Header
    return ResponseBeginBlock{}
}

func (app *MyApp) DeliverTx(req RequestDeliverTx) ResponseDeliverTx {
    // 트랜잭션 하나 실행
    tx := parseTx(req.Tx)
    err := app.state.Apply(tx)

    if err != nil {
        return ResponseDeliverTx{Code: 1, Log: err.Error()}
    }
    return ResponseDeliverTx{Code: 0}
}

func (app *MyApp) EndBlock(req RequestEndBlock) ResponseEndBlock {
    // Validator 변경 등
    return ResponseEndBlock{
        ValidatorUpdates: app.getValidatorUpdates(),
    }
}

func (app *MyApp) Commit() ResponseCommit {
    // 상태 커밋 및 AppHash 반환
    appHash := app.state.Commit()
    return ResponseCommit{Data: appHash}
}
```

**문제점:**
1. **N+1 호출 문제**: 트랜잭션마다 RPC 호출 (네트워크 오버헤드)
2. **병렬 처리 불가**: DeliverTx가 순차적으로 호출됨
3. **원자성 부족**: BeginBlock, DeliverTx(들), EndBlock이 분리되어 있음

---

### ABCI 1.0 (CometBFT v0.37+)

#### 블록 처리 흐름
```
PrepareProposal → ProcessProposal → FinalizeBlock → Commit
```

#### 코드 예시 (CometBFT ABCI 1.0)
```go
// CometBFT ABCI 1.0
type Application interface {
    // 블록 제안 준비
    PrepareProposal(RequestPrepareProposal) ResponsePrepareProposal

    // 블록 검증
    ProcessProposal(RequestProcessProposal) ResponseProcessProposal

    // 블록 실행 (BeginBlock + DeliverTx + EndBlock 통합!)
    FinalizeBlock(RequestFinalizeBlock) ResponseFinalizeBlock

    // 커밋
    Commit() ResponseCommit

    // 트랜잭션 검증
    CheckTx(RequestCheckTx) ResponseCheckTx
}

// 실제 구현
func (app *MyApp) FinalizeBlock(req RequestFinalizeBlock) ResponseFinalizeBlock {
    // 한 번의 호출로 전체 블록 처리!
    results := make([]ExecTxResult, len(req.Txs))

    for i, rawTx := range req.Txs {
        tx := parseTx(rawTx)
        err := app.state.Apply(tx)

        if err != nil {
            results[i] = ExecTxResult{Code: 1, Log: err.Error()}
        } else {
            results[i] = ExecTxResult{Code: 0}
        }
    }

    appHash := app.state.Commit()

    return ResponseFinalizeBlock{
        TxResults: results,
        AppHash: appHash,
        ValidatorUpdates: app.getValidatorUpdates(),
    }
}
```

**개선점:**
1. ✅ **RPC 호출 감소**: N+1 → 1회
2. ✅ **병렬 처리 가능**: `req.Txs`를 애플리케이션이 자유롭게 처리
3. ✅ **원자성**: 하나의 함수에서 전체 블록 처리

---

### ABCI 2.0 (ABCI++, CometBFT v1.0+)

#### 추가된 기능

```go
// CometBFT ABCI 2.0 (우리 프로젝트가 사용하는 버전)
type Application interface {
    // ABCI 1.0의 모든 메서드 +

    // ⭐ 새로운 기능: Vote Extension
    ExtendVote(RequestExtendVote) ResponseExtendVote
    VerifyVoteExtension(RequestVerifyVoteExtension) ResponseVerifyVoteExtension

    // context.Context 지원 (취소, 타임아웃 처리)
    FinalizeBlock(context.Context, *RequestFinalizeBlock) (*ResponseFinalizeBlock, error)
}
```

**Vote Extension이란?**

Validator들이 투표에 추가 데이터를 포함시킬 수 있는 기능입니다.

```go
// 예: 오라클 가격 데이터 포함
func (app *MyApp) ExtendVote(ctx context.Context, req *RequestExtendVote) (*ResponseExtendVote, error) {
    // 외부 API에서 가격 가져오기
    price := fetchPrice("BTC/USD")

    // Vote에 포함
    return &ResponseExtendVote{
        VoteExtension: encodePrice(price),
    }, nil
}

func (app *MyApp) VerifyVoteExtension(ctx context.Context, req *RequestVerifyVoteExtension) (*ResponseVerifyVoteExtension, error) {
    // 다른 Validator의 Vote Extension 검증
    price := decodePrice(req.VoteExtension)

    if price < 0 || price > 1000000 {
        return &ResponseVerifyVoteExtension{Status: REJECT}, nil
    }

    return &ResponseVerifyVoteExtension{Status: ACCEPT}, nil
}
```

---

## 우리 프로젝트의 코드 분석

### 현재 구현 (`internal/app/app.go`)

```go
// CometBFT v1.0.1 ABCI 2.0 사용
import (
    abci "github.com/cometbft/cometbft/abci/types"
)

type App struct {
    abci.BaseApplication  // ← CometBFT의 기본 구현 상속

    mu      sync.RWMutex
    state   map[string][]byte
    height  int64
    appHash []byte
}

// ✅ ABCI 2.0: context.Context 지원
func (a *App) FinalizeBlock(ctx context.Context, req *abci.FinalizeBlockRequest) (*abci.FinalizeBlockResponse, error) {
    // ⭐ 여기서 우리의 4가지 실행 모드 적용 가능

    // 1. 트랜잭션 파싱
    txs := make([]Tx, 0, len(req.Txs))
    for i, raw := range req.Txs {
        t, err := parseTx(raw)
        if err != nil {
            results[i] = &abci.ExecTxResult{Code: 1, Log: "bad tx"}
            continue
        }
        t.Idx = i
        txs = append(txs, t)
    }

    // 2. 네임스페이스별 그룹화
    buckets := groupByNS(txs)

    // 3. ⭐ 병렬 실행 (ABCI 1.0+에서만 가능!)
    var wg sync.WaitGroup
    for ns, nsTxs := range buckets {
        wg.Add(1)
        go func(namespace string, transactions []Tx) {
            defer wg.Done()
            // 병렬 처리
            processNamespace(namespace, transactions)
        }(ns, nsTxs)
    }
    wg.Wait()

    a.height++
    appHash := computeAppHash(a.state)
    a.appHash = appHash

    return &abci.FinalizeBlockResponse{
        TxResults: results,
        AppHash:   appHash,
    }, nil
}
```

### Tendermint에서는 불가능했던 것

```go
// ❌ Tendermint ABCI 0.17에서는 이렇게 할 수 없었음
func (app *MyApp) DeliverTx(req RequestDeliverTx) ResponseDeliverTx {
    // 문제: 다른 트랜잭션 정보를 모름
    // req.Tx 하나만 받음

    // 불가능: 병렬 처리
    // 불가능: 트랜잭션 재정렬
    // 불가능: 배치 처리

    return processOne(req.Tx)
}

// ✅ CometBFT ABCI 1.0+에서는 가능
func (app *MyApp) FinalizeBlock(req RequestFinalizeBlock) ResponseFinalizeBlock {
    // 모든 트랜잭션을 한꺼번에 받음
    allTxs := req.Txs  // [][]byte

    // ✅ 가능: 병렬 처리
    results := parallelExecute(allTxs)

    // ✅ 가능: 트랜잭션 재정렬
    reordered := optimizeOrder(allTxs)

    // ✅ 가능: 배치 처리
    batches := createBatches(allTxs, batchSize)

    return ResponseFinalizeBlock{TxResults: results}
}
```

---

## 패키지 임포트 차이

### Tendermint
```go
import (
    abci "github.com/tendermint/tendermint/abci/types"
    "github.com/tendermint/tendermint/libs/log"
    "github.com/tendermint/tendermint/node"
)
```

### CometBFT
```go
import (
    abci "github.com/cometbft/cometbft/abci/types"
    "github.com/cometbft/cometbft/libs/log"
    "github.com/cometbft/cometbft/node"
)
```

**주의**: 단순히 패키지 경로만 다른 것이 아니라 API도 변경됨!

---

## ABCI 서버 초기화 차이

### Tendermint
```go
// Tendermint
import "github.com/tendermint/tendermint/abci/server"

func main() {
    app := NewMyApp()

    // SocketServer 사용
    server := server.NewSocketServer("tcp://0.0.0.0:26658", app)
    server.SetLogger(logger)

    if err := server.Start(); err != nil {
        panic(err)
    }

    defer server.Stop()
}
```

### CometBFT
```go
// CometBFT (우리 프로젝트)
import (
    abciserver "github.com/cometbft/cometbft/abci/server"
)

func main() {
    app := NewApp()

    // ⭐ NewServer API 변경
    server := abciserver.NewServer(
        abciserver.WithAddress("tcp://0.0.0.0:26658"),
        abciserver.WithApplication(app),
    )

    if err := server.Start(); err != nil {
        panic(err)
    }

    defer server.Stop()
}
```

---

## PrepareProposal과 ProcessProposal

ABCI 1.0+에서 추가된 핵심 기능입니다.

### PrepareProposal
**목적**: Proposer가 블록에 들어갈 트랜잭션을 선택/정렬

```go
// CometBFT
func (a *App) PrepareProposal(ctx context.Context, req *abci.PrepareProposalRequest) (*abci.PrepareProposalResponse, error) {
    // req.Txs: Mempool의 트랜잭션들
    // req.MaxTxBytes: 블록 크기 제한

    // ✅ 가능한 작업들:
    // 1. 트랜잭션 재정렬 (우선순위, 가스 가격 등)
    // 2. 트랜잭션 제거 (유효하지 않은 것)
    // 3. 트랜잭션 추가 (시스템 트랜잭션)

    selectedTxs := [][]byte{}
    totalSize := 0

    // 예: 가스 가격 높은 순으로 정렬
    sortByGasPrice(req.Txs)

    for _, tx := range req.Txs {
        if totalSize + len(tx) > int(req.MaxTxBytes) {
            break
        }
        selectedTxs = append(selectedTxs, tx)
        totalSize += len(tx)
    }

    return &abci.PrepareProposalResponse{
        Txs: selectedTxs,
    }, nil
}
```

### ProcessProposal
**목적**: 다른 노드들이 제안된 블록을 검증

```go
// CometBFT
func (a *App) ProcessProposal(ctx context.Context, req *abci.ProcessProposalRequest) (*abci.ProcessProposalResponse, error) {
    // req.Txs: Proposer가 제안한 트랜잭션들

    // 검증 예시:
    // 1. 블록 크기 확인
    if len(req.Txs) > maxTxCount {
        return &abci.ProcessProposalResponse{
            Status: abci.PROCESS_PROPOSAL_STATUS_REJECT,
        }, nil
    }

    // 2. 트랜잭션 순서 검증
    if !isValidOrder(req.Txs) {
        return &abci.ProcessProposalResponse{
            Status: abci.PROCESS_PROPOSAL_STATUS_REJECT,
        }, nil
    }

    // 3. 각 트랜잭션 유효성 검증
    for _, tx := range req.Txs {
        if !isValid(tx) {
            return &abci.ProcessProposalResponse{
                Status: abci.PROCESS_PROPOSAL_STATUS_REJECT,
            }, nil
        }
    }

    return &abci.ProcessProposalResponse{
        Status: abci.PROCESS_PROPOSAL_STATUS_ACCEPT,
    }, nil
}
```

**Tendermint에는 없었던 기능!**

---

## Context 지원

### Tendermint (ABCI 0.17)
```go
// context 없음
func (app *MyApp) DeliverTx(req RequestDeliverTx) ResponseDeliverTx {
    // 취소 불가능
    // 타임아웃 불가능
    result := processForever(req.Tx)
    return ResponseDeliverTx{Code: 0}
}
```

### CometBFT (ABCI 2.0)
```go
// context.Context 지원
func (a *App) FinalizeBlock(ctx context.Context, req *abci.FinalizeBlockRequest) (*abci.FinalizeBlockResponse, error) {
    // ✅ 타임아웃 처리 가능
    done := make(chan *abci.FinalizeBlockResponse)

    go func() {
        result := a.processBlock(req)
        done <- result
    }()

    select {
    case result := <-done:
        return result, nil
    case <-ctx.Done():
        // ✅ Context 취소 감지
        return nil, ctx.Err()
    }
}
```

---

## 성능 비교

### Tendermint ABCI 0.17
```
블록 처리 시간 =
    RPC(BeginBlock) +
    RPC(DeliverTx) × N +
    RPC(EndBlock) +
    RPC(Commit)

예: 1000개 트랜잭션
= 4ms + (1ms × 1000) + 2ms + 3ms
= 1009ms
```

### CometBFT ABCI 1.0+
```
블록 처리 시간 =
    RPC(FinalizeBlock) +
    RPC(Commit)

예: 1000개 트랜잭션 (병렬 처리)
= 50ms + 3ms
= 53ms

⚡ 약 19배 개선!
```

---

## 마이그레이션 가이드

### Tendermint → CometBFT 코드 변환

#### 1. 패키지 임포트 변경
```bash
# 자동 변환 (find & replace)
find . -type f -name "*.go" -exec sed -i \
  's|github.com/tendermint/tendermint|github.com/cometbft/cometbft|g' {} +
```

#### 2. ABCI 메서드 통합
```go
// Before (Tendermint)
func (app *MyApp) BeginBlock(req RequestBeginBlock) ResponseBeginBlock {
    app.currentBlockHeader = req.Header
    return ResponseBeginBlock{}
}

func (app *MyApp) DeliverTx(req RequestDeliverTx) ResponseDeliverTx {
    tx := parseTx(req.Tx)
    app.state.Apply(tx)
    return ResponseDeliverTx{Code: 0}
}

func (app *MyApp) EndBlock(req RequestEndBlock) ResponseEndBlock {
    return ResponseEndBlock{
        ValidatorUpdates: app.validatorUpdates,
    }
}

func (app *MyApp) Commit() ResponseCommit {
    hash := app.state.Commit()
    return ResponseCommit{Data: hash}
}

// After (CometBFT)
func (a *App) FinalizeBlock(ctx context.Context, req *abci.FinalizeBlockRequest) (*abci.FinalizeBlockResponse, error) {
    // BeginBlock 로직
    a.currentBlockHeader = req.Header

    // DeliverTx 로직 (모든 트랜잭션)
    results := make([]*abci.ExecTxResult, len(req.Txs))
    for i, rawTx := range req.Txs {
        tx := parseTx(rawTx)
        a.state.Apply(tx)
        results[i] = &abci.ExecTxResult{Code: 0}
    }

    // EndBlock 로직
    validatorUpdates := a.validatorUpdates

    // Commit 로직
    hash := a.state.Commit()

    return &abci.FinalizeBlockResponse{
        TxResults: results,
        ValidatorUpdates: validatorUpdates,
        AppHash: hash,
    }, nil
}

func (a *App) Commit(ctx context.Context, req *abci.CommitRequest) (*abci.CommitResponse, error) {
    // ABCI 2.0에서는 FinalizeBlock에서 AppHash 반환
    return &abci.CommitResponse{}, nil
}
```

#### 3. PrepareProposal/ProcessProposal 추가
```go
// CometBFT에서 필수 구현
func (a *App) PrepareProposal(ctx context.Context, req *abci.PrepareProposalRequest) (*abci.PrepareProposalResponse, error) {
    // 최소 구현: 그대로 통과
    return &abci.PrepareProposalResponse{Txs: req.Txs}, nil
}

func (a *App) ProcessProposal(ctx context.Context, req *abci.ProcessProposalRequest) (*abci.ProcessProposalResponse, error) {
    // 최소 구현: 모두 수락
    return &abci.ProcessProposalResponse{
        Status: abci.PROCESS_PROPOSAL_STATUS_ACCEPT,
    }, nil
}
```

---

## 실제 프로젝트 적용

### 우리 프로젝트가 CometBFT를 활용한 방식

```go
// internal/app/app.go:68
func (a *App) FinalizeBlock(ctx context.Context, req *abci.FinalizeBlockRequest) (*abci.FinalizeBlockResponse, error) {
    start := time.Now()

    results := make([]*abci.ExecTxResult, len(req.Txs))

    // 1. 파싱
    txs := make([]Tx, 0, len(req.Txs))
    for i, raw := range req.Txs {
        t, err := parseTx(raw)
        if err != nil {
            results[i] = &abci.ExecTxResult{Code: 1, Log: "bad tx format"}
            continue
        }
        t.Idx = i
        txs = append(txs, t)
    }

    // 2. 네임스페이스별 그룹화
    buckets := groupByNS(txs)

    // 3. ⭐ 병렬 실행 (CometBFT ABCI 1.0+ 덕분에 가능!)
    var wg sync.WaitGroup
    for ns, nsTxs := range buckets {
        wg.Add(1)
        go func(namespace string, transactions []Tx) {
            defer wg.Done()

            // 충돌 감지
            writes := make(map[string][]byte)
            conflict := false

            for _, t := range transactions {
                key := namespace + "|" + t.K
                if _, exists := writes[key]; exists {
                    conflict = true
                    break
                }
                writes[key] = t.V
            }

            if conflict {
                // 순차 처리
                a.mu.Lock()
                for _, t := range transactions {
                    a.state[t.NS+"|"+t.K] = t.V
                    results[t.Idx] = &abci.ExecTxResult{Code: 0}
                }
                a.mu.Unlock()
            } else {
                // 병렬 처리
                a.mu.Lock()
                for k, v := range writes {
                    a.state[k] = v
                }
                for _, t := range transactions {
                    results[t.Idx] = &abci.ExecTxResult{Code: 0}
                }
                a.mu.Unlock()
            }
        }(ns, nsTxs)
    }
    wg.Wait()

    a.height++
    appHash := computeAppHash(a.state)
    a.appHash = appHash

    return &abci.FinalizeBlockResponse{
        TxResults: results,
        AppHash:   appHash,
    }, nil
}
```

**핵심**: `FinalizeBlock`에서 모든 트랜잭션을 한꺼번에 받기 때문에 네임스페이스별 병렬 처리가 가능했습니다.

---

## 요약 비교표

| 항목 | Tendermint (ABCI 0.17) | CometBFT (ABCI 2.0) |
|------|------------------------|---------------------|
| **패키지** | `github.com/tendermint/tendermint` | `github.com/cometbft/cometbft` |
| **블록 실행** | BeginBlock → DeliverTx × N → EndBlock → Commit | FinalizeBlock → Commit |
| **RPC 호출** | N+3 | 2 |
| **병렬 처리** | ❌ 불가능 | ✅ 가능 |
| **트랜잭션 재정렬** | ❌ 불가능 | ✅ PrepareProposal에서 가능 |
| **Context 지원** | ❌ 없음 | ✅ 있음 (타임아웃, 취소) |
| **Vote Extension** | ❌ 없음 | ✅ 있음 (ABCI 2.0) |
| **성능** | 느림 (RPC 오버헤드) | 빠름 (배치 처리) |

---

## 결론

**CometBFT의 주요 개선점:**

1. ✅ **성능**: FinalizeBlock으로 RPC 호출 횟수 대폭 감소
2. ✅ **유연성**: 애플리케이션이 트랜잭션 처리 방식을 자유롭게 선택
3. ✅ **병렬성**: 네임스페이스별, 배치별 병렬 처리 가능
4. ✅ **확장성**: Vote Extension으로 합의에 추가 데이터 포함
5. ✅ **안정성**: Context 기반 취소/타임아웃 처리

**우리 프로젝트가 CometBFT를 선택한 이유:**

병렬 실행 모드 구현을 위해서는 **FinalizeBlock에서 모든 트랜잭션을 한꺼번에 받는 것**이 필수적이었습니다. Tendermint의 DeliverTx로는 불가능했을 것입니다.
