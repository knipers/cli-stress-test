package dto

import "time"

// Report contém as métricas consolidadas do teste de carga
type Report struct {
	TotalTime      time.Duration
	Total          int
	Success        int
	Failed         int
	ByStatus       map[int]int
	RequestsPerSec float64
	AvgDuration    time.Duration
	MinDuration    time.Duration
	MaxDuration    time.Duration
	P50Duration    time.Duration
	P95Duration    time.Duration
	P99Duration    time.Duration
}
