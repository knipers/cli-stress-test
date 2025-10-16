package worker

import (
	"context"
	"crypto/tls"
	"net/http"
	"sort"
	"sync"
	"time"

	"github.com/knipers/cli-stress-test/internal/config"
	"github.com/knipers/cli-stress-test/internal/dto"
)

const (
	DefaultTimeout         = 30 * time.Second
	DefaultKeepAlive       = 30 * time.Second
	DefaultMaxIdleConns    = 100
	DefaultIdleConnTimeout = 90 * time.Second
)

// ProgressCallback é uma função callback para reportar progresso
type ProgressCallback func(completed, success, failed int)

// Runner executa testes de carga HTTP
type Runner struct {
	client *http.Client
	config config.Config
}

// NewRunner cria uma nova instância de Runner com cliente HTTP otimizado
func NewRunner(cfg config.Config) *Runner {
	return &Runner{
		client: createHTTPClient(),
		config: cfg,
	}
}

// RunTest executa o teste de carga e retorna o relatório
func (r *Runner) RunTest(ctx context.Context) dto.Report {
	return r.RunTestWithProgress(ctx, nil)
}

// RunTestWithProgress executa o teste de carga com callback de progresso
func (r *Runner) RunTestWithProgress(ctx context.Context, progressCb ProgressCallback) dto.Report {
	results := make(chan dto.Result, r.config.Requests)
	progress := make(chan bool, r.config.Requests) // true = success, false = failed
	var wg sync.WaitGroup
	start := time.Now()

	// Goroutine separada para atualizar progresso (não bloqueia requests)
	if progressCb != nil {
		go func() {
			completed, success, failed := 0, 0, 0
			ticker := time.NewTicker(50 * time.Millisecond)
			defer ticker.Stop()

			for {
				select {
				case isSuccess, ok := <-progress:
					if !ok {
						// Canal fechado, fazer última atualização
						progressCb(completed, success, failed)
						return
					}
					completed++
					if isSuccess {
						success++
					} else {
						failed++
					}
				case <-ticker.C:
					// Atualizar apenas a cada 50ms
					if completed > 0 {
						progressCb(completed, success, failed)
					}
				}
			}
		}()
	}

	semaphore := make(chan struct{}, r.config.Concurrency)

	for i := 0; i < r.config.Requests; i++ {
		wg.Add(1)
		semaphore <- struct{}{}

		go func() {
			defer wg.Done()
			defer func() { <-semaphore }()

			result := r.executeRequest(ctx)
			results <- result

			// Enviar progresso sem bloquear (non-blocking send)
			if progressCb != nil {
				isSuccess := result.Error == nil && result.StatusCode == http.StatusOK
				select {
				case progress <- isSuccess:
				default:
					// Se o canal estiver cheio, ignorar (não bloquear)
				}
			}
		}()
	}

	wg.Wait()
	close(results)
	if progressCb != nil {
		close(progress)
		time.Sleep(100 * time.Millisecond) // Aguardar última atualização
	}

	return aggregate(results, time.Since(start))
}

// executeRequest executa uma única requisição HTTP
func (r *Runner) executeRequest(ctx context.Context) dto.Result {
	startReq := time.Now()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, r.config.URL, nil)
	if err != nil {
		return dto.Result{
			StatusCode: 0,
			Duration:   time.Since(startReq),
			Error:      err,
		}
	}

	resp, err := r.client.Do(req)
	duration := time.Since(startReq)

	if err != nil {
		return dto.Result{
			StatusCode: 0,
			Duration:   duration,
			Error:      err,
		}
	}
	defer resp.Body.Close()

	return dto.Result{
		StatusCode: resp.StatusCode,
		Duration:   duration,
	}
}

// createHTTPClient cria um cliente HTTP otimizado para testes de carga
func createHTTPClient() *http.Client {
	transport := &http.Transport{
		TLSClientConfig: &tls.Config{
			InsecureSkipVerify: true,
		},
		MaxIdleConns:       DefaultMaxIdleConns,
		IdleConnTimeout:    DefaultIdleConnTimeout,
		DisableKeepAlives:  false,
		DisableCompression: false,
		ForceAttemptHTTP2:  true,
	}

	return &http.Client{
		Transport: transport,
		Timeout:   DefaultTimeout,
	}
}

// aggregate agrega os resultados individuais em um relatório consolidado
func aggregate(results chan dto.Result, totalTime time.Duration) dto.Report {
	report := dto.Report{
		TotalTime:   totalTime,
		ByStatus:    make(map[int]int),
		MinDuration: time.Duration(1<<63 - 1), // Max int64
	}

	var durations []time.Duration
	var totalDuration time.Duration

	for r := range results {
		report.Total++

		if r.Error != nil {
			report.Failed++
		} else if r.StatusCode == http.StatusOK {
			report.Success++
		}

		report.ByStatus[r.StatusCode]++

		// Coletar durações para cálculos estatísticos
		durations = append(durations, r.Duration)
		totalDuration += r.Duration

		// Atualizar min/max
		if r.Duration < report.MinDuration {
			report.MinDuration = r.Duration
		}
		if r.Duration > report.MaxDuration {
			report.MaxDuration = r.Duration
		}
	}

	// Calcular média
	if report.Total > 0 {
		report.AvgDuration = totalDuration / time.Duration(report.Total)
		report.RequestsPerSec = float64(report.Total) / totalTime.Seconds()
	}

	// Calcular percentis
	if len(durations) > 0 {
		sort.Slice(durations, func(i, j int) bool {
			return durations[i] < durations[j]
		})

		report.P50Duration = calculatePercentile(durations, 50)
		report.P95Duration = calculatePercentile(durations, 95)
		report.P99Duration = calculatePercentile(durations, 99)
	}

	// Se não houve requests, zerar MinDuration
	if report.Total == 0 {
		report.MinDuration = 0
	}

	return report
}

// calculatePercentile calcula o percentil de uma lista ordenada de durações
func calculatePercentile(sortedDurations []time.Duration, percentile int) time.Duration {
	if len(sortedDurations) == 0 {
		return 0
	}

	index := int(float64(len(sortedDurations)) * float64(percentile) / 100.0)
	if index >= len(sortedDurations) {
		index = len(sortedDurations) - 1
	}

	return sortedDurations[index]
}

// RunTest é uma função de conveniência que mantém compatibilidade com a API anterior
func RunTest(cfg config.Config) dto.Report {
	runner := NewRunner(cfg)
	return runner.RunTest(context.Background())
}
