package scenario

import (
	"context"
	"fmt"
	"math"
	"runtime"
	"sync/atomic"
	"time"
)

type reportProvider interface {
	calculate(
		testName string,
		results []testResults,
	) TestScenarioStats
}

func NewNormalLoadScenario(
	sequence int,
	reporter reportProvider,
) NormalLoadScenario {
	return NormalLoadScenario{
		sequence: sequence,
		reporter: reporter,
	}
}

func NewHighCPULoadScenario(
	sequence int,
	reporter reportProvider,
	numWorkers int,
) HighCPULoadScenario {
	return HighCPULoadScenario{
		sequence:   sequence,
		reporter:   reporter,
		numWorkers: numWorkers,
	}
}

func NewGCPressureScenario(
	sequence int,
	reporter reportProvider,
	numWorkers int,
) GCPressureScenario {
	return GCPressureScenario{
		sequence: sequence,
		reporter: reporter,
	}
}

func NewCombineCPUMemoryPressureScenario(
	sequence int,
	reporter reportProvider,
	numWorkers int,
) CombineCPUMemoryPressureScenario {
	return CombineCPUMemoryPressureScenario{
		sequence:  sequence,
		numWorker: numWorkers,
		reporter:  reporter,
	}
}

func NewHybridApproachScenario(
	sequence int,
	reporter reportProvider,
	numWorkers int,
) HybridApproachScenario {
	return HybridApproachScenario{
		sequence:   sequence,
		reporter:   reporter,
		numWorkers: numWorkers,
	}
}

type NormalLoadScenario struct {
	sequence int
	reporter reportProvider
}

func (n NormalLoadScenario) Run(
	trials int,
	duration time.Duration,
) TestScenarioStats {
	fmt.Println("\n=== Test Scenario 1: Normal Load (Baseline) ===")
	fmt.Println("Setup: Low CPU, no concurrent processing, with 1ms ticker")

	results := make([]testResults, 0, trials)

	for i := 0; i < trials; i++ {
		targetTime := calculateTargetTime(duration)
		interval := 1 * time.Millisecond
		actualTime := runTimerBasedExecution(targetTime, interval)

		drift := calculateDriftTimeInMicroseconds(actualTime, targetTime)
		results = append(results, testResults{
			targetTime:    targetTime,
			actualTime:    actualTime,
			driftInMicros: drift,
			name:          "Normal Load",
			trialNumber:   i + 1,
		})

		if i == trials-1 {
			fmt.Printf("Completed %d/%d trials\n", i+1, trials)
		}
		time.Sleep(50 * time.Millisecond)
	}

	scenarioName := fmt.Sprintf("Scenario_%d_Normal_Load", n.sequence)
	return n.reporter.calculate(
		scenarioName,
		results,
	)
}

type HighCPULoadScenario struct {
	sequence   int
	reporter   reportProvider
	numWorkers int
}

func (h HighCPULoadScenario) Run(
	trials int,
	duration time.Duration,
) TestScenarioStats {
	fmt.Println("\n=== Test Scenario 2: High Load (Production Simulation) ===")
	fmt.Printf("Setup High CPU usage, %d worker goroutines, 1ms ticker\n", h.numWorkers)

	results := make([]testResults, 0, trials)

	for i := 0; i < trials; i++ {
		targetTime := calculateTargetTime(duration)

		ctx, cancel := context.WithCancel(context.Background())
		startCPULoadWorkers(ctx, h.numWorkers)

		actualTime := runTimerBasedExecution(targetTime, 1*time.Millisecond)

		cancel()
		time.Sleep(50 * time.Millisecond)

		drift := actualTime.Sub(targetTime).Microseconds()
		results = append(results, testResults{
			targetTime:    targetTime,
			actualTime:    actualTime,
			driftInMicros: drift,
			name:          "HighCPULoad",
			trialNumber:   i + 1,
		})

		if i == trials-1 {
			fmt.Printf("Completed %d/%d trials\n", i+1, trials)
		}
		time.Sleep(50 * time.Millisecond)
	}

	scenarioName := fmt.Sprintf("Scenario_%d_High_CPU_Load", h.sequence)
	return h.reporter.calculate(scenarioName, results)
}

type GCPressureScenario struct {
	sequence int
	reporter reportProvider
}

func (g GCPressureScenario) Run(
	trials int,
	duration time.Duration,
) TestScenarioStats {
	fmt.Println("\n=== Test Scenario 3: With GC Pressure ===")
	fmt.Println("Setup: 1GB heap, frequent allocations")

	results := make([]testResults, 0, trials)

	garbage := make([][]byte, 0)
	for i := 0; i < 100; i++ {
		garbage = append(garbage, make([]byte, 10*1024*1024))
	}

	for i := 0; i < trials; i++ {
		targetTime := calculateTargetTime(duration)

		ctx, cancel := context.WithCancel(context.Background())
		startMemoryPressure(ctx)

		actualTime := runTimerBasedExecution(targetTime, 1*time.Millisecond)

		cancel()

		drift := calculateDriftTimeInMicroseconds(actualTime, targetTime)
		results = append(results, testResults{
			targetTime:    targetTime,
			actualTime:    actualTime,
			driftInMicros: drift,
			name:          "GCPressure",
			trialNumber:   i + 1,
		})

		if i == trials-1 {
			fmt.Printf("Completed %d/%d trials\n", i+1, trials)
		}
		time.Sleep(50 * time.Millisecond)
	}

	runtime.KeepAlive(garbage)
	scenarioName := fmt.Sprintf("Scenario_%d_GC_Pressure", g.sequence)
	return g.reporter.calculate(scenarioName, results)
}

type CombineCPUMemoryPressureScenario struct {
	sequence  int
	numWorker int
	reporter  reportProvider
}

func (c CombineCPUMemoryPressureScenario) Run(
	trials int,
	duration time.Duration,
) TestScenarioStats {
	fmt.Println("\n=== Test Scenario 4: Combined Load (CPU + GC) ===")
	fmt.Println("Setup: High CPU + Memory pressure + GC")

	results := make([]testResults, 0, trials)

	garbage := make([][]byte, 0)
	for i := 0; i < 100; i++ {
		garbage = append(garbage, make([]byte, 10*1024*1024))
	}

	for i := 0; i < trials; i++ {
		targetTime := calculateTargetTime(duration)

		ctx, cancel := context.WithCancel(context.Background())
		startCPULoadWorkers(ctx, c.numWorker)
		startMemoryPressure(ctx)

		actualTime := runTimerBasedExecution(targetTime, 1*time.Millisecond)

		cancel()
		time.Sleep(50 * time.Millisecond)

		drift := calculateDriftTimeInMicroseconds(actualTime, targetTime)
		results = append(results, testResults{
			targetTime:    targetTime,
			actualTime:    actualTime,
			driftInMicros: drift,
			name:          "CombinedHighCPUAndMemoryPressure",
			trialNumber:   i + 1,
		})

		if i == trials-1 {
			fmt.Printf("Completed %d/%d trials\n", i+1, trials)
		}
		time.Sleep(50 * time.Millisecond)
	}

	runtime.KeepAlive(garbage)
	scenarioName := fmt.Sprintf("Scenario_%d_CombinedHighCPUAndMemoryPressure", c.sequence)
	return c.reporter.calculate(scenarioName, results)
}

type HybridApproachScenario struct {
	sequence   int
	numWorkers int
	reporter   reportProvider
}

func (h HybridApproachScenario) Run(
	trials int,
	duration time.Duration,
) TestScenarioStats {
	fmt.Println("\n=== Test Scenario 5: Hybrid Approach (Busy-Wait) ===")
	fmt.Println("Setup: Load during monitoring, stopped before execution")

	results := make([]testResults, 0, trials)
	garbage := make([][]byte, 0)
	for i := 0; i < 100; i++ {
		garbage = append(garbage, make([]byte, 10*1024*1024))
	}

	for i := 0; i < trials; i++ {
		targetTime := calculateTargetTime(duration)

		ctx, cancel := context.WithCancel(context.Background())
		startCPULoadWorkers(ctx, h.numWorkers)
		startMemoryPressure(ctx)

		time.Sleep(2900 * time.Millisecond)
		cancel()
		time.Sleep(10 * time.Millisecond)

		actualTime := runHybridExecution(targetTime)

		drift := calculateDriftTimeInMicroseconds(actualTime, targetTime)
		results = append(results, testResults{
			targetTime:    targetTime,
			actualTime:    actualTime,
			driftInMicros: drift,
			name:          "HybridApproach",
			trialNumber:   i + 1,
		})

		if i == trials-1 {
			fmt.Printf("Completed %d/%d trials\n", i+1, trials)
		}
		time.Sleep(50 * time.Millisecond)
	}

	runtime.KeepAlive(garbage)
	scenarioName := fmt.Sprintf("Scenario_%d_HybridApproachExecution", h.sequence)
	return h.reporter.calculate(scenarioName, results)
}

func runTimerBasedExecution(
	targetTime time.Time,
	interval time.Duration,
) time.Time {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for {
		<-ticker.C
		now := time.Now()
		if now.After(targetTime) || now.Equal(targetTime) {
			return now
		}
	}
}

func runHybridExecution(targetTime time.Time) time.Time {
	// Phase 1: 10 ms intervals polling
	phase2Start := targetTime.Add(-100 * time.Millisecond)
	if waitUntil := time.Until(phase2Start); waitUntil > 0 {
		ticker := time.NewTicker(10 * time.Millisecond)
		defer ticker.Stop()

		for time.Now().Before(phase2Start) {
			<-ticker.C
		}
	}

	// Phase 2: 1ms interval polling
	// wait until 10ms before target time
	phase3Start := targetTime.Add(-10 * time.Millisecond)
	if waitUntil := time.Until(phase3Start); waitUntil > 0 {
		ticker := time.NewTicker(1 * time.Millisecond)
		defer ticker.Stop()

		for time.Now().Before(phase3Start) {
			<-ticker.C
		}
	}

	// Phase 3: Busy-wait for microsecond precision
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	targetNanos := targetTime.UnixNano()
	for time.Now().UnixNano() < targetNanos {
		// Tight loop - no sleep
	}

	return time.Now()
}

func startCPULoadWorkers(ctx context.Context, numWorker int) {
	for i := 0; i < numWorker; i++ {
		go func() {
			counter := uint64(0)
			for {
				select {
				case <-ctx.Done():
					return
				default:
					for j := 0; j < 10000; j++ {
						atomic.AddUint64(&counter, 1)
						_ = math.Sqrt(float64(counter))
					}
				}
			}
		}()
	}
}

func startMemoryPressure(ctx context.Context) {
	go func() {
		ticker := time.NewTicker(100 * time.Millisecond)
		defer ticker.Stop()

		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				temp := make([][]byte, 100)
				for i := range temp {
					temp[i] = make([]byte, 1024*1024)
				}
				runtime.KeepAlive(temp)
			}
		}
	}()
}

func calculateTargetTime(duration time.Duration) time.Time {
	return time.Now().Add(duration)
}

func calculateDriftTimeInMicroseconds(actualTime time.Time, targetTime time.Time) int64 {
	return targetTime.Sub(actualTime).Microseconds()
}
