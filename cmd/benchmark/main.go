package main

import (
	"flag"
	"fmt"
	"log"
	"math/rand"
	"net/http"
	_ "net/http/pprof"
	"os"
	"runtime"
	"runtime/pprof"
	"time"

	"github.com/dik654/comet-bft-optimistic-parallel-execution-poc/internal/exec"
	"github.com/dik654/comet-bft-optimistic-parallel-execution-poc/internal/metrics"
)

func main() {
	// 커맨드라인 플래그
	mode := flag.String("mode", "all", "Execution mode: sequential, optimistic, pipeline, batch, all")
	txCount := flag.Int("txs", 10000, "Number of transactions per block")
	blockCount := flag.Int("blocks", 10, "Number of blocks to execute")
	workers := flag.Int("workers", 4, "Number of workers for parallel execution")
	batchSize := flag.Int("batch", 100, "Batch size for batch execution")
	namespaces := flag.Int("ns", 10, "Number of namespaces")
	conflictRate := flag.Float64("conflict", 0.1, "Conflict rate (0.0-1.0)")
	cpuProfile := flag.String("cpuprofile", "", "Write CPU profile to file")
	memProfile := flag.String("memprofile", "", "Write memory profile to file")
	pprofPort := flag.String("pprof", "", "Enable pprof server on port (e.g., :6060)")

	flag.Parse()

	// pprof HTTP 서버 시작
	if *pprofPort != "" {
		go func() {
			log.Printf("Starting pprof server on %s", *pprofPort)
			log.Println(http.ListenAndServe(*pprofPort, nil))
		}()
	}

	// CPU 프로파일링 시작
	if *cpuProfile != "" {
		f, err := os.Create(*cpuProfile)
		if err != nil {
			log.Fatal("Could not create CPU profile: ", err)
		}
		defer f.Close()
		if err := pprof.StartCPUProfile(f); err != nil {
			log.Fatal("Could not start CPU profile: ", err)
		}
		defer pprof.StopCPUProfile()
		log.Printf("CPU profiling enabled: %s", *cpuProfile)
	}

	// 메트릭 초기화
	m := metrics.NewMetrics()

	// 실행할 모드 결정
	modes := []string{}
	switch *mode {
	case "all":
		modes = []string{"sequential", "optimistic", "pipeline", "batch"}
	default:
		modes = []string{*mode}
	}

	log.Printf("=== Benchmark Configuration ===")
	log.Printf("Modes: %v", modes)
	log.Printf("Transactions per block: %d", *txCount)
	log.Printf("Blocks: %d", *blockCount)
	log.Printf("Workers: %d", *workers)
	log.Printf("Batch size: %d", *batchSize)
	log.Printf("Namespaces: %d", *namespaces)
	log.Printf("Conflict rate: %.2f", *conflictRate)
	log.Printf("===============================\n")

	// 각 모드별로 벤치마크 실행
	for _, modeName := range modes {
		log.Printf("\n>>> Running benchmark for mode: %s <<<\n", modeName)
		runBenchmark(modeName, m, *txCount, *blockCount, *workers, *batchSize, *namespaces, *conflictRate)
		time.Sleep(time.Second) // 모드 간 간격
	}

	// 최종 결과 출력
	log.Printf("\n\n%s", m.GetSummary())

	// 메모리 프로파일링
	if *memProfile != "" {
		f, err := os.Create(*memProfile)
		if err != nil {
			log.Fatal("Could not create memory profile: ", err)
		}
		defer f.Close()
		runtime.GC() // 가비지 컬렉션 실행
		if err := pprof.WriteHeapProfile(f); err != nil {
			log.Fatal("Could not write memory profile: ", err)
		}
		log.Printf("Memory profile written to: %s", *memProfile)
	}

	log.Println("\n=== Benchmark completed ===")
}

func runBenchmark(mode string, m *metrics.Metrics, txCount, blockCount, workers, batchSize, namespaces int, conflictRate float64) {
	// Executor 생성
	var executor exec.Executor
	switch mode {
	case "sequential":
		executor = exec.NewSequentialExecutor()
	case "optimistic":
		executor = exec.NewOptimisticExecutor(workers)
	case "pipeline":
		executor = exec.NewPipelineExecutor(3)
	case "batch":
		executor = exec.NewBatchExecutor(batchSize, workers)
	default:
		log.Printf("Unknown mode: %s", mode)
		return
	}

	// State 초기화
	state := exec.NewState()

	// 각 블록 실행
	for b := 0; b < blockCount; b++ {
		// 트랜잭션 생성
		txs := generateTransactions(txCount, namespaces, conflictRate)

		// 블록 실행
		start := time.Now()
		results, stats := executor.Execute(state, txs)
		duration := time.Since(start)

		// 결과 검증
		if len(results) != len(txs) {
			log.Printf("Warning: result count mismatch: expected %d, got %d", len(txs), len(results))
		}

		// 성공/실패 카운트
		successCount := 0
		for _, r := range results {
			if r.Code == 0 {
				successCount++
			}
		}

		// 메트릭 기록
		m.RecordBlock(mode, txCount, duration, stats.Conflicts, stats.Retries)

		// 진행 상황 출력
		if (b+1)%max(1, blockCount/10) == 0 || b == blockCount-1 {
			log.Printf("  [%s] Block %d/%d: %d txs, %v, %.2f TPS, conflicts: %d, retries: %d, success: %d/%d",
				mode, b+1, blockCount, txCount, duration,
				float64(txCount)/duration.Seconds(),
				stats.Conflicts, stats.Retries,
				successCount, len(txs))
		}
	}
}

func generateTransactions(count, namespaces int, conflictRate float64) []exec.Tx {
	txs := make([]exec.Tx, count)

	for i := 0; i < count; i++ {
		ns := fmt.Sprintf("ns%d", rand.Intn(namespaces))

		// 충돌률에 따라 키 생성
		var key string
		if rand.Float64() < conflictRate {
			// 충돌을 유발하는 키 (작은 범위)
			key = fmt.Sprintf("key%d", rand.Intn(count/10))
		} else {
			// 고유한 키 (큰 범위)
			key = fmt.Sprintf("key%d", i)
		}

		value := []byte(fmt.Sprintf("value%d", i))
		raw := []byte(fmt.Sprintf("put|%s|%s|%s", ns, key, value))

		txs[i] = exec.Tx{
			Raw: raw,
			NS:  ns,
			Op:  "put",
			K:   key,
			V:   value,
			Idx: i,
		}
	}

	return txs
}

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}
