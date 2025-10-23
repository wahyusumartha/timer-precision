package main

import (
	"fmt"
	"runtime"
	"time"

	"com.wahyusumartha/m/scenario"
)

func main() {
	fmt.Println("Timer Precision Test Suite")
	fmt.Println("===========================")
	fmt.Printf("Go Version: %s\n", runtime.Version())
	fmt.Printf("OS: %s\n", runtime.GOOS)
	fmt.Printf("Arch: %s\n", runtime.GOARCH)
	fmt.Printf("CPUs: %d\n", runtime.NumCPU())
	fmt.Printf("GOMAXPROCS: %d\n", runtime.GOMAXPROCS(0))

	trials := 10
	durationInSeconds := 3 * time.Second

	reportProvider := scenario.NewReportProvider()
	normalLoadScenario := scenario.NewNormalLoadScenario(
		1,
		reportProvider,
	)
	highLoadScenario := scenario.NewHighCPULoadScenario(
		2,
		reportProvider,
		20,
	)
	gcPressureScenario := scenario.NewGCPressureScenario(
		3,
		reportProvider,
		20,
	)
	combineCPUMemoryPressureScenario := scenario.NewCombineCPUMemoryPressureScenario(
		4,
		reportProvider,
		20,
	)
	hybridApproachScenario := scenario.NewHybridApproachScenario(
		5,
		reportProvider,
		20,
	)

	scenarios := []func(int, time.Duration) scenario.TestScenarioStats{
		normalLoadScenario.Run,
		highLoadScenario.Run,
		gcPressureScenario.Run,
		combineCPUMemoryPressureScenario.Run,
		hybridApproachScenario.Run,
	}

	fmt.Printf("\nRunning %d trials per scenario...\n", trials)
	fmt.Printf("NOTE: Each trial uses a %.0f-second target for faster testing\n", durationInSeconds.Seconds())
	fmt.Printf("Estimated time: ~%d minutes\n\n", trials*int(durationInSeconds.Seconds())*len(scenarios)/60)

	allStats := make([]scenario.TestScenarioStats, 0, len(scenarios))
	for _, scenario := range scenarios {
		stat := scenario(
			trials,
			durationInSeconds,
		)
		allStats = append(
			allStats,
			stat,
		)
		stat.Print()
	}

	scenario.PrintComparison(allStats)
}
