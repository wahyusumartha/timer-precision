package scenario

import (
	"fmt"
	"sort"
	"strings"
	"time"
)

type testResults struct {
	targetTime    time.Time
	actualTime    time.Time
	driftInMicros int64
	name          string
	trialNumber   int
}

type TestScenarioStats struct {
	name             string
	totalTrials      int
	averageDrift     float64
	p50Drift         int64
	p95Drift         int64
	p99Drift         int64
	worstCase        int64
	successRate50us  float64
	successRate100us float64
	results          []testResults
}

func (t TestScenarioStats) Print() {
	fmt.Printf("\n=== Results for %s ===\n", t.name)
	fmt.Printf("Total Trials: %d\n", t.totalTrials)
	fmt.Printf("Average Drift: ±%.0fμs (%.3fms)\n", t.averageDrift, t.averageDrift/1000)
	fmt.Printf("P50 Drift: ±%dμs (%.3fms)\n", t.p50Drift, float64(t.p50Drift)/1000)
	fmt.Printf("P95 Drift: ±%dμs (%.3fms)\n", t.p95Drift, float64(t.p95Drift)/1000)
	fmt.Printf("P99 Drift: ±%dμs (%.3fms)\n", t.p99Drift, float64(t.p99Drift)/1000)
	fmt.Printf("Worst Case: ±%dμs (%.3fms)\n", t.worstCase, float64(t.worstCase)/1000)
	fmt.Printf("Success Rate (±50μs):  %.1f%% [Excellence]\n", t.successRate50us)
	fmt.Printf("Success Rate (±100μs): %.1f%% [High Performance]\n", t.successRate100us)

	if len(t.results) > 0 {
		fmt.Println("\nWorst 5 executions:")
		sortedResults := make([]testResults, len(t.results))
		copy(sortedResults, t.results)
		sort.Slice(sortedResults, func(i, j int) bool {
			return abs(sortedResults[i].driftInMicros) > abs(sortedResults[j].driftInMicros)
		})

		for i := 0; i < 5 && i < len(sortedResults); i++ {
			r := sortedResults[i]
			fmt.Printf("  Trial %d: %+dμs (%.3fms)\n",
				r.trialNumber, r.driftInMicros, float64(r.driftInMicros)/1000)
		}
	}
}

func NewReportProvider() TestScenarioStatsProvider {
	return TestScenarioStatsProvider{}
}

type TestScenarioStatsProvider struct{}

func (t TestScenarioStatsProvider) calculate(
	testName string,
	results []testResults,
) TestScenarioStats {
	if len(results) == 0 {
		return TestScenarioStats{
			name: testName,
		}
	}

	averageDriftInMicros := calculateAverageDriftInMicros(results)
	sortedDrifts := sortDrifts(results)

	p50 := sortedDrifts[len(sortedDrifts)*50/100]
	p95 := sortedDrifts[len(sortedDrifts)*95/100]
	p99 := sortedDrifts[len(sortedDrifts)*99/100]
	worst := sortedDrifts[len(sortedDrifts)-1]

	succesRate50Microseconds := 0
	succesRate100Microseconds := 0
	for _, s := range sortedDrifts {
		if s <= 50 {
			succesRate50Microseconds++
		}
		if s <= 100 {
			succesRate100Microseconds++
		}
	}

	return TestScenarioStats{
		name:             testName,
		averageDrift:     averageDriftInMicros,
		p50Drift:         p50,
		p95Drift:         p95,
		p99Drift:         p99,
		worstCase:        worst,
		successRate50us:  float64(succesRate50Microseconds) / float64(len(results)) * 100,
		successRate100us: float64(succesRate100Microseconds) / float64(len(results)) * 100,
		results:          results,
	}
}

func calculateAverageDriftInMicros(results []testResults) float64 {
	var sum int64
	for _, r := range results {
		sum += abs(r.driftInMicros)
	}

	return float64(sum) / float64(len(results))
}

func sortDrifts(results []testResults) []int64 {
	drift := make([]int64, len(results))
	for i, r := range results {
		drift[i] = abs(r.driftInMicros)
	}
	sort.Slice(drift, func(i, j int) bool {
		return drift[i] < drift[j]
	})
	return drift
}

func abs(n int64) int64 {
	if n < 0 {
		return -n
	}

	return n
}

func PrintComparison(stats []TestScenarioStats) {
	const separatorCount = 115
	fmt.Println("\n" + strings.Repeat("=", separatorCount))
	fmt.Println("COMPARISON SUMMARY")
	fmt.Println(strings.Repeat("=", separatorCount))
	fmt.Printf("%-30s | %10s | %10s | %10s | %11s | %12s\n",
		"Scenario", "Avg Drift", "P95 Drift", "P99 Drift", "±50μs", "±100μs")
	fmt.Println(strings.Repeat("-", separatorCount))

	for _, stat := range stats {
		fmt.Printf("%-30s | %8.0fμs | %8.0fμs | %8.0fμs | %9.1f%% | %10.1f%%\n",
			stat.name,
			stat.averageDrift,
			float64(stat.p95Drift),
			float64(stat.p99Drift),
			stat.successRate50us,
			stat.successRate100us,
		)
	}

	fmt.Println(strings.Repeat("=", separatorCount))
	fmt.Println("\nSuccess Criteria Legend:")
	fmt.Println("  ±50μs:  Excellence - Institutional-grade precision")
	fmt.Println("  ±100μs: High Performance - Competitive advantage")
}
