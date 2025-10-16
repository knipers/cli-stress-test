# 🚀 CLI Stress Test - Go

Uma ferramenta CLI profissional escrita em Go para realizar testes de carga e estresse em serviços web. Oferece métricas detalhadas, progress bar em tempo real, logs estruturados e relatórios completos com análise estatística de performance.

## ✨ Funcionalidades

- ✅ **Testes de carga HTTP** com controle de concorrência
- ✅ **Progress bar em tempo real** durante a execução
- ✅ **Logs estruturados** com níveis e timestamps
- ✅ **Métricas avançadas de latência**:
  - Média, mínimo e máximo
  - Percentis (P50, P95, P99)
  - Requests por segundo
- ✅ **Relatório detalhado** com:
  - Taxa de sucesso e falhas
  - Distribuição de status HTTP
  - Detecção de erros de rede (timeout, connection refused)
  - Análise estatística completa
- ✅ **Connection pooling otimizado** para alta performance
- ✅ **Suporte a HTTP/2** e keep-alive
- ✅ **Timeout configurável** (30s padrão)
- ✅ **CLI-friendly** e pode ser executado via Docker
- ✅ **Totalmente testado** com test suites

## 📋 Parâmetros

| Parâmetro | Descrição | Obrigatório | Padrão |
|-----------|-----------|-------------|--------|
| `--url` | URL alvo para o teste | ✅ Sim | - |
| `--requests` | Número total de requisições | ❌ Não | 1 |
| `--concurrency` | Número de requisições simultâneas | ❌ Não | 1 |

## 🔧 Instalação

### Pré-requisitos
- Go 1.24 ou superior
- Docker (opcional)

### Clone o repositório
```bash
git clone https://github.com/knipers/cli-stress-test.git
cd cli-stress-test
```

### Instalar dependências
```bash
go mod download
```

## 🎯 Uso

### Via Go

#### Teste básico
```bash
go run ./cmd/main.go --url=https://httpbin.org/get --requests=100 --concurrency=10
```

#### Teste com alta concorrência
```bash
go run ./cmd/main.go --url=https://postman-echo.com/get --requests=1000 --concurrency=50
```

#### Teste simulando erros
```bash
go run ./cmd/main.go --url=https://httpbin.org/status/500 --requests=50 --concurrency=5
```

#### Teste de timeout
```bash
go run ./cmd/main.go --url=https://httpbin.org/delay/35 --requests=10 --concurrency=2
```

### Via Docker

#### Build da imagem
```bash
docker build -t cli-stress-test .
```

#### Executar teste
```bash
docker run --rm cli-stress-test \
  --url=https://httpbin.org/get \
  --requests=100 \
  --concurrency=10
```

> **Nota**: O binário Docker é estático e funciona na maioria dos sistemas Linux sem dependências externas.

## 📊 Exemplo de Saída

### Durante a execução
```
[12:25:30] ℹ️ INFO: Starting stress test
[12:25:30] ℹ️ INFO: Target URL: https://api.example.com/health
[12:25:30] ℹ️ INFO: Total requests: 5000
[12:25:30] ℹ️ INFO: Concurrency: 100
[12:25:30] ℹ️ INFO: Using default value for requests: 5000
[12:25:30] ℹ️ INFO: Using default value for concurrency: 100

⏳ Progress: 5000/5000 (100.0%) | ✅ 4892 | ❌ 108 | 523.4 req/s
```

### Relatório final
```
╔════════════════════════════════════════════════════════════════╗
║              STRESS TEST REPORT                                ║
╚════════════════════════════════════════════════════════════════╝

📊 SUMMARY
─────────────────────────────────────────────────────────────────
  Total execution time:  9.553s
  Total requests:        5000
  Successful (200):      4892 (97.84%)
  Failed:                108 (2.16%)
  Requests/sec:          523.42

⏱️  LATENCY
─────────────────────────────────────────────────────────────────
  Average:               187ms
  Minimum:               45ms
  Maximum:               2.8s
  P50 (median):          165ms
  P95:                   425ms
  P99:                   1.2s

📈 STATUS CODE DISTRIBUTION
─────────────────────────────────────────────────────────────────
  ❌ Network Errors (timeout/connection failed): 15 (0.30%)
  ✅ 200 (OK): 4892 (97.84%)
  ⚠️ 429 (Too Many Requests): 58 (1.16%)
  ⚠️ 404 (Not Found): 12 (0.24%)
  🔥  500 (Internal Server Error): 18 (0.36%)
  🔥  503 (Service Unavailable): 5 (0.10%)

═════════════════════════════════════════════════════════════════

[12:25:40] ℹ️ INFO: Stress test completed successfully
```

## 🏗️ Arquitetura

```
cli-stress-test/
├── cmd/
│   └── main.go              # Entry point da aplicação
├── internal/
│   ├── config/              # Carregamento e validação de configuração
│   ├── dto/                 # Data Transfer Objects
│   ├── logger/              # Logger estruturado
│   ├── progress/            # Progress bar em tempo real
│   ├── report/              # Formatação e exibição de relatórios
│   └── worker/              # Execução dos testes de carga
├── Dockerfile               # Container Docker otimizado
├── go.mod                   # Dependências Go
└── README.md
```

## 🧪 Testes

### Executar todos os testes
```bash
go test ./...
```

### Executar testes com cobertura
```bash
go test -cover ./...
```

### Executar testes verbosos
```bash
go test -v ./...
```

## 🚀 Performance

A ferramenta foi otimizada para alta performance:

- **Connection pooling**: Reutilização de conexões HTTP
- **Keep-alive habilitado**: Reduz overhead de handshake
- **HTTP/2 support**: Quando disponível
- **Progress bar throttled**: Atualização limitada a 100ms para evitar overhead
- **Non-blocking progress**: Canal assíncrono não bloqueia requests
- **Goroutines eficientes**: Controle de concorrência via semáforo

### Benchmarks
- Overhead do progress bar: < 0.2%
- Suporta milhares de requests simultâneas
- Baixo uso de memória com streaming de resultados

## 🛠️ Tecnologias

- **Go 1.24**: Linguagem principal
- **net/http**: Cliente HTTP nativo otimizado
- **crypto/tls**: Suporte a HTTPS
- **testify**: Framework de testes
