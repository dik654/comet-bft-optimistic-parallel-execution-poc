package exec

import (
	"sync"
	"time"
)

// BatchExecutor는 배치 실행기입니다
// 트랜잭션을 배치 단위로 묶어서 처리합니다
type BatchExecutor struct {
	batchSize int
	workers   int
}

// NewBatchExecutor는 새로운 배치 실행기를 생성합니다
func NewBatchExecutor(batchSize, workers int) *BatchExecutor {
	if batchSize <= 0 {
		batchSize = 100
	}
	if workers <= 0 {
		workers = 4
	}
	return &BatchExecutor{
		batchSize: batchSize,
		workers:   workers,
	}
}

// Execute는 트랜잭션을 배치로 실행합니다
func (e *BatchExecutor) Execute(state *State, txs []Tx) ([]ExecutionResult, ExecutionStats) {
	start := time.Now()
	results := make([]ExecutionResult, len(txs))

	if len(txs) == 0 {
		return results, ExecutionStats{
			Duration:    time.Since(start),
			TxCount:     0,
			Parallelism: e.workers,
			Mode:        Batch,
		}
	}

	// 트랜잭션을 배치로 분할
	batches := make([][]Tx, 0)
	for i := 0; i < len(txs); i += e.batchSize {
		end := i + e.batchSize
		if end > len(txs) {
			end = len(txs)
		}
		batches = append(batches, txs[i:end])
	}

	// 배치를 워커 풀로 처리
	batchCh := make(chan []Tx, len(batches))
	var wg sync.WaitGroup

	// 워커 시작
	for i := 0; i < e.workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for batch := range batchCh {
				// 배치 내의 트랜잭션을 순차 처리
				for _, tx := range batch {
					key := tx.NS + "|" + tx.K
					switch tx.Op {
					case "put":
						state.Set(key, tx.V)
						results[tx.Idx] = ExecutionResult{
							Code: 0,
							Log:  "success (batch)",
							Idx:  tx.Idx,
						}
					case "get":
						_, ok := state.Get(key)
						if ok {
							results[tx.Idx] = ExecutionResult{
								Code: 0,
								Log:  "found (batch)",
								Idx:  tx.Idx,
							}
						} else {
							results[tx.Idx] = ExecutionResult{
								Code: 0,
								Log:  "not found (batch)",
								Idx:  tx.Idx,
							}
						}
					default:
						results[tx.Idx] = ExecutionResult{
							Code: 2,
							Log:  "unsupported operation",
							Idx:  tx.Idx,
						}
					}
				}
			}
		}()
	}

	// 배치 투입
	for _, batch := range batches {
		batchCh <- batch
	}
	close(batchCh)

	// 모든 워커 완료 대기
	wg.Wait()

	stats := ExecutionStats{
		Duration:    time.Since(start),
		TxCount:     len(txs),
		Conflicts:   0,
		Retries:     0,
		Parallelism: e.workers,
		Mode:        Batch,
	}

	return results, stats
}
