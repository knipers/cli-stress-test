package report

import (
	"fmt"
	"io"
	"os"
	"sort"

	"github.com/knipers/cli-stress-test/internal/dto"
)

func Print(r dto.Report) {
	PrintTo(r, os.Stdout)
}

func PrintTo(r dto.Report, w io.Writer) {
	fmt.Fprintln(w, "")
	fmt.Fprintln(w, "╔════════════════════════════════════════════════════════════════╗")
	fmt.Fprintln(w, "║              STRESS TEST REPORT                                ║")
	fmt.Fprintln(w, "╚════════════════════════════════════════════════════════════════╝")
	fmt.Fprintln(w, "")

	// Sumário geral
	fmt.Fprintln(w, "📊 SUMMARY")
	fmt.Fprintln(w, "─────────────────────────────────────────────────────────────────")
	fmt.Fprintf(w, "  Total execution time:  %v\n", r.TotalTime)
	fmt.Fprintf(w, "  Total requests:        %d\n", r.Total)
	fmt.Fprintf(w, "  Successful (200):      %d (%.2f%%)\n", r.Success, percentage(r.Success, r.Total))
	fmt.Fprintf(w, "  Failed:                %d (%.2f%%)\n", r.Failed, percentage(r.Failed, r.Total))
	fmt.Fprintf(w, "  Requests/sec:          %.2f\n", r.RequestsPerSec)
	fmt.Fprintln(w, "")

	// Métricas de latência
	fmt.Fprintln(w, "⏱️  LATENCY")
	fmt.Fprintln(w, "─────────────────────────────────────────────────────────────────")
	fmt.Fprintf(w, "  Average:               %v\n", r.AvgDuration)
	fmt.Fprintf(w, "  Minimum:               %v\n", r.MinDuration)
	fmt.Fprintf(w, "  Maximum:               %v\n", r.MaxDuration)
	fmt.Fprintf(w, "  P50 (median):          %v\n", r.P50Duration)
	fmt.Fprintf(w, "  P95:                   %v\n", r.P95Duration)
	fmt.Fprintf(w, "  P99:                   %v\n", r.P99Duration)
	fmt.Fprintln(w, "")

	fmt.Fprintln(w, "📈 STATUS CODE DISTRIBUTION")
	fmt.Fprintln(w, "─────────────────────────────────────────────────────────────────")

	networkErrors := r.ByStatus[0]

	if networkErrors > 0 {
		fmt.Fprintf(w, "  ❌ Network Errors (timeout/connection failed): %d (%.2f%%)\n",
			networkErrors, percentage(networkErrors, r.Total))
	}

	var codes []int
	for code := range r.ByStatus {
		if code != 0 {
			codes = append(codes, code)
		}
	}
	sort.Ints(codes)

	for _, code := range codes {
		count := r.ByStatus[code]
		emoji := getStatusEmoji(code)
		statusText := getStatusText(code)
		fmt.Fprintf(w, "  %s %d (%s): %d (%.2f%%)\n",
			emoji, code, statusText, count, percentage(count, r.Total))
	}

	fmt.Fprintln(w, "")
	fmt.Fprintln(w, "═════════════════════════════════════════════════════════════════")
	fmt.Fprintln(w, "")
}

func percentage(part, total int) float64 {
	if total == 0 {
		return 0
	}
	return float64(part) * 100.0 / float64(total)
}

func getStatusEmoji(statusCode int) string {
	switch {
	case statusCode == 0:
		return "❌"
	case statusCode >= 200 && statusCode < 300:
		return "✅"
	case statusCode >= 300 && statusCode < 400:
		return "↪️"
	case statusCode >= 400 && statusCode < 500:
		return "⚠️"
	case statusCode >= 500 && statusCode < 600:
		return "🔥"
	default:
		return "❓"
	}
}

func getStatusText(statusCode int) string {
	switch statusCode {
	case 200:
		return "OK"
	case 201:
		return "Created"
	case 204:
		return "No Content"
	case 301:
		return "Moved Permanently"
	case 302:
		return "Found"
	case 304:
		return "Not Modified"
	case 400:
		return "Bad Request"
	case 401:
		return "Unauthorized"
	case 403:
		return "Forbidden"
	case 404:
		return "Not Found"
	case 429:
		return "Too Many Requests"
	case 500:
		return "Internal Server Error"
	case 502:
		return "Bad Gateway"
	case 503:
		return "Service Unavailable"
	case 504:
		return "Gateway Timeout"
	default:
		if statusCode >= 200 && statusCode < 300 {
			return "Success"
		} else if statusCode >= 300 && statusCode < 400 {
			return "Redirect"
		} else if statusCode >= 400 && statusCode < 500 {
			return "Client Error"
		} else if statusCode >= 500 && statusCode < 600 {
			return "Server Error"
		}
		return "Unknown"
	}
}
