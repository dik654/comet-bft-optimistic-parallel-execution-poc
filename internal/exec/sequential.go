package exec

import (
	"time"
)

// SequentialExecutor는 순차 실행기입니다
type SequentialExecutor struct{}

// NewSequentialExecutor는 새로운 순차 실행기를 생성합니다
func NewSequentialExecutor() *SequentialExecutor {
	return &SequentialExecutor{}
}

// Execute는 트랜잭션을 순차적으로 실행합니다
func (e *SequentialExecutor) Execute(state *State, txs []Tx) ([]ExecutionResult, ExecutionStats) {
	start := time.Now()
	results := make([]ExecutionResult, len(txs))

	for i, tx := range txs {
		// 각 트랜잭션을 순차적으로 실행
		key := tx.NS + "|" + tx.K

		switch tx.Op {
		case "put":
			state.Set(key, tx.V)
			results[tx.Idx] = ExecutionResult{
				Code: 0,
				Log:  "success",
				Idx:  tx.Idx,
			}
		case "get":
			_, ok := state.Get(key)
			if ok {
				results[tx.Idx] = ExecutionResult{
					Code: 0,
					Log:  "found",
					Idx:  tx.Idx,
				}
			} else {
				results[tx.Idx] = ExecutionResult{
					Code: 0,
					Log:  "not found",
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

		// 통계용으로 실제 인덱스를 덮어쓰지 않도록 별도 저장
		results[i] = results[tx.Idx]
	}

	stats := ExecutionStats{
		Duration:    time.Since(start),
		TxCount:     len(txs),
		Conflicts:   0,
		Retries:     0,
		Parallelism: 1,
		Mode:        Sequential,
	}

	return results, stats
}
