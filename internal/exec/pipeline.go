package exec

import (
	"sync"
	"time"
)

// PipelineExecutor는 파이프라인 실행기입니다
// 트랜잭션 처리를 여러 단계로 나누어 파이프라인으로 처리합니다
// 1. 파싱 단계
// 2. 검증 단계
// 3. 실행 단계
type PipelineExecutor struct {
	stages int
}

// NewPipelineExecutor는 새로운 파이프라인 실행기를 생성합니다
func NewPipelineExecutor(stages int) *PipelineExecutor {
	if stages <= 0 {
		stages = 3
	}
	return &PipelineExecutor{
		stages: stages,
	}
}

type pipelineItem struct {
	tx     Tx
	parsed bool
	valid  bool
	key    string
}

// Execute는 트랜잭션을 파이프라인으로 실행합니다
func (e *PipelineExecutor) Execute(state *State, txs []Tx) ([]ExecutionResult, ExecutionStats) {
	start := time.Now()
	results := make([]ExecutionResult, len(txs))

	if len(txs) == 0 {
		return results, ExecutionStats{
			Duration:    time.Since(start),
			TxCount:     0,
			Parallelism: e.stages,
			Mode:        Pipeline,
		}
	}

	// 파이프라인 채널 생성
	parseCh := make(chan pipelineItem, len(txs))
	validateCh := make(chan pipelineItem, len(txs))
	executeCh := make(chan pipelineItem, len(txs))
	doneCh := make(chan ExecutionResult, len(txs))

	var wg sync.WaitGroup

	// Stage 1: 파싱
	wg.Add(1)
	go func() {
		defer wg.Done()
		defer close(validateCh)
		for item := range parseCh {
			// 파싱 시뮬레이션
			item.key = item.tx.NS + "|" + item.tx.K
			item.parsed = true
			validateCh <- item
		}
	}()

	// Stage 2: 검증
	wg.Add(1)
	go func() {
		defer wg.Done()
		defer close(executeCh)
		for item := range validateCh {
			// 검증 시뮬레이션
			item.valid = (item.tx.Op == "put" || item.tx.Op == "get")
			executeCh <- item
		}
	}()

	// Stage 3: 실행
	wg.Add(1)
	go func() {
		defer wg.Done()
		defer close(doneCh)
		for item := range executeCh {
			if !item.valid {
				doneCh <- ExecutionResult{
					Code: 2,
					Log:  "invalid operation",
					Idx:  item.tx.Idx,
				}
				continue
			}

			switch item.tx.Op {
			case "put":
				state.Set(item.key, item.tx.V)
				doneCh <- ExecutionResult{
					Code: 0,
					Log:  "success (pipeline)",
					Idx:  item.tx.Idx,
				}
			case "get":
				_, ok := state.Get(item.key)
				if ok {
					doneCh <- ExecutionResult{
						Code: 0,
						Log:  "found (pipeline)",
						Idx:  item.tx.Idx,
					}
				} else {
					doneCh <- ExecutionResult{
						Code: 0,
						Log:  "not found (pipeline)",
						Idx:  item.tx.Idx,
					}
				}
			default:
				doneCh <- ExecutionResult{
					Code: 2,
					Log:  "unsupported operation",
					Idx:  item.tx.Idx,
				}
			}
		}
	}()

	// 트랜잭션 투입
	go func() {
		for _, tx := range txs {
			parseCh <- pipelineItem{tx: tx}
		}
		close(parseCh)
	}()

	// 결과 수집
	go func() {
		wg.Wait()
	}()

	for i := 0; i < len(txs); i++ {
		result := <-doneCh
		results[result.Idx] = result
	}

	stats := ExecutionStats{
		Duration:    time.Since(start),
		TxCount:     len(txs),
		Conflicts:   0,
		Retries:     0,
		Parallelism: e.stages,
		Mode:        Pipeline,
	}

	return results, stats
}
