package report

import (
	"bytes"
	"testing"
	"time"

	"github.com/knipers/cli-stress-test/internal/dto"
	"github.com/stretchr/testify/suite"
)

type ReportTestSuite struct {
	suite.Suite
	buf *bytes.Buffer
}

func (suite *ReportTestSuite) SetupTest() {
	suite.buf = new(bytes.Buffer)
}

func (suite *ReportTestSuite) TestPrintOutput() {
	r := dto.Report{
		TotalTime:      2 * time.Second,
		Total:          5,
		Success:        3,
		Failed:         2,
		ByStatus:       map[int]int{200: 3, 404: 2},
		RequestsPerSec: 2.5,
		AvgDuration:    400 * time.Millisecond,
		MinDuration:    100 * time.Millisecond,
		MaxDuration:    800 * time.Millisecond,
		P50Duration:    350 * time.Millisecond,
		P95Duration:    750 * time.Millisecond,
		P99Duration:    780 * time.Millisecond,
	}

	PrintTo(r, suite.buf)

	output := suite.buf.String()

	// Verificar seções do relatório
	suite.Contains(output, "STRESS TEST REPORT")
	suite.Contains(output, "SUMMARY")
	suite.Contains(output, "LATENCY")
	suite.Contains(output, "STATUS CODE DISTRIBUTION")

	// Verificar dados do sumário
	suite.Contains(output, "Total execution time")
	suite.Contains(output, "Total requests:        5")
	suite.Contains(output, "Successful (200):      3")
	suite.Contains(output, "Failed:                2")
	suite.Contains(output, "Requests/sec:          2.50")

	// Verificar métricas de latência
	suite.Contains(output, "Average:")
	suite.Contains(output, "Minimum:")
	suite.Contains(output, "Maximum:")
	suite.Contains(output, "P50 (median):")
	suite.Contains(output, "P95:")
	suite.Contains(output, "P99:")

	// Verificar distribuição de status codes com descrição
	suite.Contains(output, "200 (OK)")
	suite.Contains(output, "404 (Not Found)")
}

func (suite *ReportTestSuite) TestPrintOutputWithNetworkErrors() {
	r := dto.Report{
		TotalTime:      3 * time.Second,
		Total:          10,
		Success:        7,
		Failed:         3,
		ByStatus:       map[int]int{0: 3, 200: 7},
		RequestsPerSec: 3.33,
		AvgDuration:    300 * time.Millisecond,
		MinDuration:    50 * time.Millisecond,
		MaxDuration:    1 * time.Second,
		P50Duration:    280 * time.Millisecond,
		P95Duration:    900 * time.Millisecond,
		P99Duration:    980 * time.Millisecond,
	}

	PrintTo(r, suite.buf)

	output := suite.buf.String()

	// Verificar que erros de rede são exibidos separadamente
	suite.Contains(output, "Network Errors (timeout/connection failed)")
	suite.Contains(output, "200 (OK)")
}

func (suite *ReportTestSuite) TestPrintOutputWithMultipleStatusCodes() {
	r := dto.Report{
		TotalTime:      5 * time.Second,
		Total:          100,
		Success:        85,
		Failed:         15,
		ByStatus:       map[int]int{200: 85, 404: 5, 500: 8, 503: 2},
		RequestsPerSec: 20.0,
		AvgDuration:    250 * time.Millisecond,
		MinDuration:    80 * time.Millisecond,
		MaxDuration:    2 * time.Second,
		P50Duration:    220 * time.Millisecond,
		P95Duration:    600 * time.Millisecond,
		P99Duration:    1500 * time.Millisecond,
	}

	PrintTo(r, suite.buf)

	output := suite.buf.String()
	suite.Contains(output, "200 (OK)")
	suite.Contains(output, "404 (Not Found)")
	suite.Contains(output, "500 (Internal Server Error)")
	suite.Contains(output, "503 (Service Unavailable)")
	suite.Contains(output, "(85.00%)")
	suite.Contains(output, "(5.00%)")
	suite.Contains(output, "(8.00%)")
	suite.Contains(output, "(2.00%)")
}

func (suite *ReportTestSuite) TestPercentageFunction() {
	suite.Equal(50.0, percentage(50, 100))
	suite.Equal(25.0, percentage(25, 100))
	suite.Equal(0.0, percentage(0, 100))
	suite.Equal(0.0, percentage(10, 0)) // Divisão por zero
	suite.Equal(100.0, percentage(100, 100))
}

func (suite *ReportTestSuite) TestGetStatusEmoji() {
	suite.Equal("❌", getStatusEmoji(0))
	suite.Equal("✅", getStatusEmoji(200))
	suite.Equal("✅", getStatusEmoji(201))
	suite.Equal("↪️", getStatusEmoji(301))
	suite.Equal("↪️", getStatusEmoji(302))
	suite.Equal("⚠️", getStatusEmoji(400))
	suite.Equal("⚠️", getStatusEmoji(404))
	suite.Equal("🔥", getStatusEmoji(500))
	suite.Equal("🔥", getStatusEmoji(503))
	suite.Equal("🔥", getStatusEmoji(599)) // Server Error
	suite.Equal("❓", getStatusEmoji(100)) // Informational (não coberto)
	suite.Equal("❓", getStatusEmoji(600)) // Fora do range HTTP
}

func (suite *ReportTestSuite) TestGetStatusText() {
	// Testes de status específicos
	suite.Equal("OK", getStatusText(200))
	suite.Equal("Created", getStatusText(201))
	suite.Equal("Not Found", getStatusText(404))
	suite.Equal("Internal Server Error", getStatusText(500))
	suite.Equal("Service Unavailable", getStatusText(503))
	suite.Equal("Too Many Requests", getStatusText(429))
	suite.Equal("Gateway Timeout", getStatusText(504))

	// Testes de categorias genéricas
	suite.Equal("Success", getStatusText(299))
	suite.Equal("Redirect", getStatusText(399))
	suite.Equal("Client Error", getStatusText(499))
	suite.Equal("Server Error", getStatusText(599))
	suite.Equal("Unknown", getStatusText(100)) // Informational
	suite.Equal("Unknown", getStatusText(600)) // Fora do range
}

func TestReportTestSuite(t *testing.T) {
	suite.Run(t, new(ReportTestSuite))
}
