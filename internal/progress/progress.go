package progress

import (
	"fmt"
	"sync"
	"time"
)

type Bar struct {
	total     int
	completed int
	success   int
	failed    int
	mu        sync.Mutex
	lastPrint time.Time
	startTime time.Time
}

func New(total int) *Bar {
	now := time.Now()
	return &Bar{
		total:     total,
		lastPrint: now,
		startTime: now,
	}
}

// Update atualiza e imprime apenas se passou 100ms (throttling)
func (b *Bar) Update(completed, success, failed int) {
	b.mu.Lock()
	defer b.mu.Unlock()

	b.completed = completed
	b.success = success
	b.failed = failed

	now := time.Now()
	if now.Sub(b.lastPrint) >= 100*time.Millisecond || completed >= b.total {
		b.print()
		b.lastPrint = now
	}
}

func (b *Bar) Finish() {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.print()
	fmt.Println()
}

func (b *Bar) print() {
	percent := float64(b.completed) * 100 / float64(b.total)
	elapsed := time.Since(b.startTime)
	rate := float64(b.completed) / elapsed.Seconds()

	fmt.Printf("\r⏳ Progress: %d/%d (%.1f%%) | ✅ %d | ❌ %d | %.1f req/s   ",
		b.completed, b.total, percent, b.success, b.failed, rate)
}
