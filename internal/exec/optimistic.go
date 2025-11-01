package exec

import (
	"sync"
	"sync/atomic"
	"time"
)

// OptimisticExecutor는 낙관적 병렬 실행기입니다
// 트랜잭션을 병렬로 실행하고, 충돌이 발생하면 재실행합니다
type OptimisticExecutor struct {
	workers int
}

// NewOptimisticExecutor는 새로운 낙관적 병렬 실행기를 생성합니다
func NewOptimisticExecutor(workers int) *OptimisticExecutor {
	if workers <= 0 {
		workers = 4
	}
	return &OptimisticExecutor{
		workers: workers,
	}
}

// Execute는 트랜잭션을 낙관적으로 병렬 실행합니다
func (e *OptimisticExecutor) Execute(state *State, txs []Tx) ([]ExecutionResult, ExecutionStats) {
	start := time.Now()
	results := make([]ExecutionResult, len(txs))

	var conflicts, retries atomic.Int32

	// 네임스페이스별로 트랜잭션 그룹화
	nsBuckets := make(map[string][]Tx)
	for _, tx := range txs {
		nsBuckets[tx.NS] = append(nsBuckets[tx.NS], tx)
	}

	// 각 네임스페이스를 병렬로 처리
	var wg sync.WaitGroup
	for ns, nsTxs := range nsBuckets {
		wg.Add(1)
		go func(namespace string, transactions []Tx) {
			defer wg.Done()

			// 네임스페이스 내에서 키 충돌 감지
			writes := make(map[string]struct{})
			hasConflict := false

			for _, tx := range transactions {
				key := namespace + "|" + tx.K
				if _, exists := writes[key]; exists {
					// 같은 키에 대한 중복 쓰기 발견
					hasConflict = true
					conflicts.Add(1)
					break
				}
				if tx.Op == "put" {
					writes[key] = struct{}{}
				}
			}

			if hasConflict {
				// 충돌이 있으면 순차 실행으로 폴백
				retries.Add(int32(len(transactions)))
				for _, tx := range transactions {
					key := namespace + "|" + tx.K
					switch tx.Op {
					case "put":
						state.Set(key, tx.V)
						results[tx.Idx] = ExecutionResult{Code: 0, Log: "success (sequential)", Idx: tx.Idx}
					case "get":
						_, ok := state.Get(key)
						if ok {
							results[tx.Idx] = ExecutionResult{Code: 0, Log: "found (sequential)", Idx: tx.Idx}
						} else {
							results[tx.Idx] = ExecutionResult{Code: 0, Log: "not found (sequential)", Idx: tx.Idx}
						}
					default:
						results[tx.Idx] = ExecutionResult{Code: 2, Log: "unsupported operation", Idx: tx.Idx}
					}
				}
			} else {
				// 충돌이 없으면 병렬로 실행
				var nsWg sync.WaitGroup
				for _, tx := range transactions {
					nsWg.Add(1)
					go func(t Tx) {
						defer nsWg.Done()
						key := namespace + "|" + t.K
						switch t.Op {
						case "put":
							state.Set(key, t.V)
							results[t.Idx] = ExecutionResult{Code: 0, Log: "success (parallel)", Idx: t.Idx}
						case "get":
							_, ok := state.Get(key)
							if ok {
								results[t.Idx] = ExecutionResult{Code: 0, Log: "found (parallel)", Idx: t.Idx}
							} else {
								results[t.Idx] = ExecutionResult{Code: 0, Log: "not found (parallel)", Idx: t.Idx}
							}
						default:
							results[t.Idx] = ExecutionResult{Code: 2, Log: "unsupported operation", Idx: t.Idx}
						}
					}(tx)
				}
				nsWg.Wait()
			}
		}(ns, nsTxs)
	}
	wg.Wait()

	stats := ExecutionStats{
		Duration:    time.Since(start),
		TxCount:     len(txs),
		Conflicts:   int(conflicts.Load()),
		Retries:     int(retries.Load()),
		Parallelism: e.workers,
		Mode:        OptimisticParallel,
	}

	return results, stats
}
