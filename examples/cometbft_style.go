package examples

import (
	"context"
	"crypto/sha256"
	"sort"
	"sync"

	abci "github.com/cometbft/cometbft/abci/types"
)

// ✅ CometBFT ABCI 2.0 스타일 (현대적)
// 이 코드는 실제 우리 프로젝트에서 사용하는 방식입니다

type CometBFTApp struct {
	abci.BaseApplication

	mu    sync.RWMutex
	state map[string][]byte
}

func NewCometBFTApp() *CometBFTApp {
	return &CometBFTApp{
		state: make(map[string][]byte),
	}
}

// ✅ FinalizeBlock: 모든 트랜잭션을 한꺼번에 처리 (1회)
func (app *CometBFTApp) FinalizeBlock(
	ctx context.Context,
	req *abci.FinalizeBlockRequest,
) (*abci.FinalizeBlockResponse, error) {

	// ✅ 모든 트랜잭션을 한 번에 받음
	allTxs := req.Txs // [][]byte

	results := make([]*abci.ExecTxResult, len(allTxs))

	// ━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━
	// 💡 여기서 다양한 실행 전략 선택 가능!
	// ━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━

	// 방법 1: 순차 실행 (Tendermint 스타일)
	// results = app.sequentialExecution(allTxs)

	// 방법 2: 병렬 실행 (우리 프로젝트)
	results = app.parallelExecution(allTxs)

	// 방법 3: 파이프라인 실행
	// results = app.pipelineExecution(allTxs)

	// 방법 4: 배치 실행
	// results = app.batchExecution(allTxs)

	// AppHash 계산
	appHash := app.computeAppHash()

	return &abci.FinalizeBlockResponse{
		TxResults: results,
		AppHash:   appHash,
		// ValidatorUpdates: 필요시 포함
		// Events: 필요시 포함
	}, nil
}

// Commit: FinalizeBlock에서 이미 상태 변경했으므로 간단
func (app *CometBFTApp) Commit(
	ctx context.Context,
	req *abci.CommitRequest,
) (*abci.CommitResponse, error) {
	// ABCI 2.0에서는 AppHash를 FinalizeBlock에서 반환
	return &abci.CommitResponse{}, nil
}

// ━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━
// 실행 전략들
// ━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━

// 방법 1: 순차 실행
func (app *CometBFTApp) sequentialExecution(txs [][]byte) []*abci.ExecTxResult {
	results := make([]*abci.ExecTxResult, len(txs))

	for i, rawTx := range txs {
		tx := parseTx(rawTx)
		key := tx.Namespace + "|" + tx.Key

		app.mu.Lock()
		app.state[key] = tx.Value
		app.mu.Unlock()

		results[i] = &abci.ExecTxResult{Code: 0}
	}

	return results
}

// 방법 2: 병렬 실행 (네임스페이스별)
func (app *CometBFTApp) parallelExecution(txs [][]byte) []*abci.ExecTxResult {
	results := make([]*abci.ExecTxResult, len(txs))

	// 1. 네임스페이스별 그룹화
	type indexedTx struct {
		tx  Tx
		idx int
	}

	nsBuckets := make(map[string][]indexedTx)
	for i, rawTx := range txs {
		tx := parseTx(rawTx)
		nsBuckets[tx.Namespace] = append(nsBuckets[tx.Namespace], indexedTx{tx, i})
	}

	// 2. 각 네임스페이스를 병렬로 처리
	var wg sync.WaitGroup
	for ns, txList := range nsBuckets {
		wg.Add(1)

		go func(namespace string, transactions []indexedTx) {
			defer wg.Done()

			// 충돌 감지
			writeSet := make(map[string][]byte)
			conflict := false

			for _, itx := range transactions {
				key := namespace + "|" + itx.tx.Key
				if _, exists := writeSet[key]; exists {
					conflict = true
					break
				}
				writeSet[key] = itx.tx.Value
			}

			if conflict {
				// 충돌 발생: 순차 실행
				app.mu.Lock()
				for _, itx := range transactions {
					key := namespace + "|" + itx.tx.Key
					app.state[key] = itx.tx.Value
					results[itx.idx] = &abci.ExecTxResult{Code: 0}
				}
				app.mu.Unlock()
			} else {
				// 충돌 없음: 배치 커밋
				app.mu.Lock()
				for k, v := range writeSet {
					app.state[k] = v
				}
				for _, itx := range transactions {
					results[itx.idx] = &abci.ExecTxResult{Code: 0}
				}
				app.mu.Unlock()
			}
		}(ns, txList)
	}

	wg.Wait()
	return results
}

// AppHash 계산
func (app *CometBFTApp) computeAppHash() []byte {
	app.mu.RLock()
	defer app.mu.RUnlock()

	// 키 정렬 (결정성)
	keys := make([]string, 0, len(app.state))
	for k := range app.state {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	// SHA256 해시
	h := sha256.New()
	for _, k := range keys {
		h.Write([]byte(k))
		h.Write(app.state[k])
	}

	return h.Sum(nil)
}

// ━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━
// ABCI 2.0 추가 메서드들
// ━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━

// PrepareProposal: 블록 제안 준비
func (app *CometBFTApp) PrepareProposal(
	ctx context.Context,
	req *abci.PrepareProposalRequest,
) (*abci.PrepareProposalResponse, error) {

	// ✅ 여기서 트랜잭션 재정렬, 선택 가능!

	// 예시 1: 그대로 통과
	return &abci.PrepareProposalResponse{
		Txs: req.Txs,
	}, nil

	// 예시 2: 가스 가격 높은 순으로 정렬
	/*
		sortedTxs := sortByGasPrice(req.Txs)
		return &abci.PrepareProposalResponse{
			Txs: sortedTxs,
		}, nil
	*/

	// 예시 3: 블록 크기 제한
	/*
		selectedTxs := selectTxsWithinLimit(req.Txs, req.MaxTxBytes)
		return &abci.PrepareProposalResponse{
			Txs: selectedTxs,
		}, nil
	*/
}

// ProcessProposal: 블록 검증
func (app *CometBFTApp) ProcessProposal(
	ctx context.Context,
	req *abci.ProcessProposalRequest,
) (*abci.ProcessProposalResponse, error) {

	// ✅ 제안된 블록이 유효한지 검증

	// 예시: 모든 트랜잭션 유효성 검증
	for _, rawTx := range req.Txs {
		tx := parseTx(rawTx)
		if !app.isValid(tx) {
			return &abci.ProcessProposalResponse{
				Status: abci.PROCESS_PROPOSAL_STATUS_REJECT,
			}, nil
		}
	}

	return &abci.ProcessProposalResponse{
		Status: abci.PROCESS_PROPOSAL_STATUS_ACCEPT,
	}, nil
}

// CheckTx: Mempool 검증
func (app *CometBFTApp) CheckTx(
	ctx context.Context,
	req *abci.CheckTxRequest,
) (*abci.CheckTxResponse, error) {

	tx := parseTx(req.Tx)
	if !app.isValid(tx) {
		return &abci.CheckTxResponse{
			Code: 1,
			Log:  "invalid transaction",
		}, nil
	}

	return &abci.CheckTxResponse{
		Code: 0,
	}, nil
}

// ━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━
// 헬퍼 함수들
// ━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━

type Tx struct {
	Namespace string
	Key       string
	Value     []byte
}

func parseTx(raw []byte) Tx {
	// 간단한 파싱: "namespace|key|value"
	// 실제로는 더 복잡한 로직
	return Tx{
		Namespace: "default",
		Key:       "key",
		Value:     raw,
	}
}

func (app *CometBFTApp) isValid(tx Tx) bool {
	// 트랜잭션 유효성 검증
	return true
}

// ━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━
// ✅ CometBFT의 장점
// ━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━
//
// 1. RPC 호출 횟수: 2번만!
//    - FinalizeBlock: 1회
//    - Commit: 1회
//
// 2. 병렬 처리 가능
//    - 모든 트랜잭션을 한꺼번에 받음
//    - 네임스페이스별 병렬 실행
//    - 워커 풀 활용
//
// 3. 트랜잭션 재정렬
//    - PrepareProposal에서 자유롭게 정렬
//    - 가스 가격, 우선순위 등
//
// 4. 성능 향상
//    - 10,000 트랜잭션 블록
//    - Tendermint: 10,003번 RPC (10초)
//    - CometBFT: 2번 RPC (0.1초)
//    - 100배 개선!
//
// 5. Context 지원
//    - 타임아웃 처리
//    - 취소 처리
//
// ━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━

func CometBFTBlockProcessingExample() {
	/*
	// CometBFT 노드에서 호출하는 순서

	app := NewCometBFTApp()

	// 1. 블록 제안 (Proposer만)
	prepareResp := app.PrepareProposal(ctx, &PrepareProposalRequest{
		Txs: mempoolTxs,
		MaxTxBytes: 1000000,
	})

	// 2. 블록 검증 (모든 노드)
	processResp := app.ProcessProposal(ctx, &ProcessProposalRequest{
		Txs: prepareResp.Txs,
	})

	// 3. 블록 실행 (모든 노드, 합의 후)
	finalizeResp := app.FinalizeBlock(ctx, &FinalizeBlockRequest{
		Txs: prepareResp.Txs,
		Height: 100,
	})

	// 4. 커밋
	app.Commit(ctx, &CommitRequest{})

	// ⏱️ 총 4번의 호출만! (트랜잭션 개수와 무관)
	// Tendermint와 비교하면 2,500배 적은 호출!
	*/
}
