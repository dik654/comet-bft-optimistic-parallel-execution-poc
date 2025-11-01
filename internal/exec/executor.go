package exec

import (
	"sync"
	"time"
)

// ExecutionMode는 트랜잭션 실행 모드를 나타냅니다
type ExecutionMode int

const (
	Sequential ExecutionMode = iota
	OptimisticParallel
	Pipeline
	Batch
)

func (m ExecutionMode) String() string {
	switch m {
	case Sequential:
		return "Sequential"
	case OptimisticParallel:
		return "OptimisticParallel"
	case Pipeline:
		return "Pipeline"
	case Batch:
		return "Batch"
	default:
		return "Unknown"
	}
}

// Tx는 트랜잭션 구조체입니다
type Tx struct {
	Raw []byte
	NS  string // Namespace
	Op  string // Operation
	K   string // Key
	V   []byte // Value
	Idx int    // Original index
}

// ExecutionResult는 실행 결과입니다
type ExecutionResult struct {
	Code uint32
	Log  string
	Idx  int
}

// ExecutionStats는 실행 통계입니다
type ExecutionStats struct {
	Duration      time.Duration
	TxCount       int
	Conflicts     int
	Retries       int
	Parallelism   int
	Mode          ExecutionMode
}

// State는 애플리케이션 상태입니다
type State struct {
	mu   sync.RWMutex
	data map[string][]byte
}

// NewState는 새로운 State를 생성합니다
func NewState() *State {
	return &State{
		data: make(map[string][]byte),
	}
}

// Get은 키의 값을 읽습니다
func (s *State) Get(key string) ([]byte, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	v, ok := s.data[key]
	if !ok {
		return nil, false
	}
	return append([]byte(nil), v...), true
}

// Set은 키에 값을 씁니다
func (s *State) Set(key string, value []byte) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.data[key] = append([]byte(nil), value...)
}

// Clone은 상태를 복제합니다
func (s *State) Clone() map[string][]byte {
	s.mu.RLock()
	defer s.mu.RUnlock()
	clone := make(map[string][]byte, len(s.data))
	for k, v := range s.data {
		clone[k] = append([]byte(nil), v...)
	}
	return clone
}

// Executor는 트랜잭션 실행기 인터페이스입니다
type Executor interface {
	Execute(state *State, txs []Tx) ([]ExecutionResult, ExecutionStats)
}
