package metrics

import (
	"fmt"
	"sync"
	"time"
)

// Metrics는 성능 메트릭을 수집합니다
type Metrics struct {
	mu sync.RWMutex

	// 실행 통계
	TotalTxs      int64
	TotalBlocks   int64
	TotalConflict int64
	TotalRetries  int64

	// 레이턴시 통계
	BlockLatencies []time.Duration
	TxLatencies    []time.Duration

	// 처리량 통계
	TPS float64

	// 모드별 통계
	ModeStats map[string]*ModeMetrics
}

// ModeMetrics는 실행 모드별 메트릭입니다
type ModeMetrics struct {
	Name        string
	TxCount     int64
	BlockCount  int64
	TotalTime   time.Duration
	AvgBlockTime time.Duration
	AvgTPS      float64
	Conflicts   int64
	Retries     int64
}

// NewMetrics는 새로운 Metrics를 생성합니다
func NewMetrics() *Metrics {
	return &Metrics{
		BlockLatencies: make([]time.Duration, 0),
		TxLatencies:    make([]time.Duration, 0),
		ModeStats:      make(map[string]*ModeMetrics),
	}
}

// RecordBlock은 블록 실행 메트릭을 기록합니다
func (m *Metrics) RecordBlock(mode string, txCount int, duration time.Duration, conflicts, retries int) {
	m.mu.Lock()
	defer m.mu.Unlock()

	m.TotalTxs += int64(txCount)
	m.TotalBlocks++
	m.TotalConflict += int64(conflicts)
	m.TotalRetries += int64(retries)
	m.BlockLatencies = append(m.BlockLatencies, duration)

	// 모드별 통계 업데이트
	if _, ok := m.ModeStats[mode]; !ok {
		m.ModeStats[mode] = &ModeMetrics{
			Name: mode,
		}
	}
	modeMetrics := m.ModeStats[mode]
	modeMetrics.TxCount += int64(txCount)
	modeMetrics.BlockCount++
	modeMetrics.TotalTime += duration
	modeMetrics.Conflicts += int64(conflicts)
	modeMetrics.Retries += int64(retries)

	// TPS 계산
	if duration > 0 {
		tps := float64(txCount) / duration.Seconds()
		m.TPS = (m.TPS*float64(m.TotalBlocks-1) + tps) / float64(m.TotalBlocks)
		modeMetrics.AvgTPS = (modeMetrics.AvgTPS*float64(modeMetrics.BlockCount-1) + tps) / float64(modeMetrics.BlockCount)
	}

	// 평균 블록 시간 계산
	if modeMetrics.BlockCount > 0 {
		modeMetrics.AvgBlockTime = modeMetrics.TotalTime / time.Duration(modeMetrics.BlockCount)
	}
}

// GetSummary는 메트릭 요약을 반환합니다
func (m *Metrics) GetSummary() string {
	m.mu.RLock()
	defer m.mu.RUnlock()

	summary := fmt.Sprintf("=== Overall Metrics ===\n")
	summary += fmt.Sprintf("Total Blocks: %d\n", m.TotalBlocks)
	summary += fmt.Sprintf("Total Txs: %d\n", m.TotalTxs)
	summary += fmt.Sprintf("Total Conflicts: %d\n", m.TotalConflict)
	summary += fmt.Sprintf("Total Retries: %d\n", m.TotalRetries)
	summary += fmt.Sprintf("Average TPS: %.2f\n", m.TPS)

	if len(m.BlockLatencies) > 0 {
		var sum time.Duration
		min := m.BlockLatencies[0]
		max := m.BlockLatencies[0]
		for _, lat := range m.BlockLatencies {
			sum += lat
			if lat < min {
				min = lat
			}
			if lat > max {
				max = lat
			}
		}
		avg := sum / time.Duration(len(m.BlockLatencies))
		summary += fmt.Sprintf("Block Latency - Avg: %v, Min: %v, Max: %v\n", avg, min, max)
	}

	summary += fmt.Sprintf("\n=== Mode Statistics ===\n")
	for _, mode := range m.ModeStats {
		summary += fmt.Sprintf("\n[%s]\n", mode.Name)
		summary += fmt.Sprintf("  Blocks: %d\n", mode.BlockCount)
		summary += fmt.Sprintf("  Txs: %d\n", mode.TxCount)
		summary += fmt.Sprintf("  Total Time: %v\n", mode.TotalTime)
		summary += fmt.Sprintf("  Avg Block Time: %v\n", mode.AvgBlockTime)
		summary += fmt.Sprintf("  Avg TPS: %.2f\n", mode.AvgTPS)
		summary += fmt.Sprintf("  Conflicts: %d\n", mode.Conflicts)
		summary += fmt.Sprintf("  Retries: %d\n", mode.Retries)
		if mode.TxCount > 0 {
			summary += fmt.Sprintf("  Conflict Rate: %.2f%%\n", float64(mode.Conflicts)/float64(mode.TxCount)*100)
		}
	}

	return summary
}

// Reset은 메트릭을 초기화합니다
func (m *Metrics) Reset() {
	m.mu.Lock()
	defer m.mu.Unlock()

	m.TotalTxs = 0
	m.TotalBlocks = 0
	m.TotalConflict = 0
	m.TotalRetries = 0
	m.TPS = 0
	m.BlockLatencies = make([]time.Duration, 0)
	m.TxLatencies = make([]time.Duration, 0)
	m.ModeStats = make(map[string]*ModeMetrics)
}
