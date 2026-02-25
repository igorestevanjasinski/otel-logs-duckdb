# Audit Log Lake

Pipeline de **audit logs** como data lake: ingestão via OpenTelemetry e Kafka, armazenamento em **Parquet** no S3/MinIO com particionamento Hive, e consulta **SQL** sob demanda com **DuckDB** (CLI).

---

## Arquitetura

```
[logs-generator]  →  output.log (JSON)
         ↓
[OTel Collector]   filelog → batch → Kafka (OTLP JSON)
         ↓
[Kafka]            tópico "logs"
         ↓
[audit-writer]     consome → valida → buffer → Parquet (ZSTD) → S3/MinIO
         ↓
[S3/MinIO]         service=X/year=YYYY/month=MM/day=DD/uuid.parquet
         ↓
[audit-query CLI]  DuckDB in-memory → read_parquet(S3) → filtros → tabela/JSON
```

- **logs-generator:** gera logs estruturados (JSON) em arquivo, simulando eventos de auditoria.
- **OTel Collector:** lê o arquivo (filelog), faz batch e envia para Kafka.
- **Kafka:** fila durável; desacopla ingestão e consumo.
- **audit-writer:** consumer em Go que valida eventos, agrupa por serviço e data, escreve Parquet comprimido (ZSTD) e envia para S3 ou disco local.
- **audit-query:** CLI em Go que usa DuckDB para ler Parquet no S3 (ou em pasta local), aplicar filtros e imprimir tabela ou JSON. Nada é persistido no DuckDB — o lake são os Parquets.

---

## Estrutura do repositório

```
├── docker-compose.yaml          # MinIO, Kafka, Zookeeper, OTel Collector
├── infrastructure/
│   └── observability/
│       └── otel-collector/
│           └── otel-config.yaml # filelog → batch → Kafka
├── services/
│   ├── logs-generator/          # Gerador de logs (genlog)
│   ├── audit-writer/            # Consumer Kafka → Parquet → S3/local
│   └── audit-query/             # CLI DuckDB para consultar Parquets
└── docs/                        # Artigos (Medium, análise, unificado)
```

---

## Pré-requisitos

- **Go** 1.21+
- **Docker** e **Docker Compose**
- Para compilar o **audit-query** (DuckDB com CGO): **GCC** e `CGO_ENABLED=1`; em alguns ambientes use o compilador do sistema (ex.: `CC=/usr/bin/gcc`).

---

## Quick start

### 1. Subir a infraestrutura

```bash
docker compose up -d
```

Sobe: Zookeeper, Kafka, MinIO, OTel Collector. O Collector lê `services/logs-generator/output.log` (volume montado).

### 2. Criar o bucket no MinIO (se usar S3)

- Acesse http://localhost:9001 (MinIO Console)
- Login: `minioadmin` / `minioadmin`
- Crie um bucket chamado `audit-logs`

### 3. Gerar logs (logs-generator)

```bash
cd services/logs-generator
go run ./cmd/main.go
```

Deixe rodando em um terminal; ele escreve em `output.log`, que o OTel Collector lê.

### 4. Consumir e gravar no lake (audit-writer)

Em outro terminal, com Kafka e MinIO no ar:

**Gravar no MinIO (S3):**
```bash
cd services/audit-writer
KAFKA_BROKERS=localhost:9092 S3_ENDPOINT=http://localhost:9000 S3_BUCKET=audit-logs go run ./cmd/main.go
```

**Gravar em disco (desenvolvimento):**
```bash
cd services/audit-writer
KAFKA_BROKERS=localhost:9092 STORAGE_KIND=local LOCAL_BASE_PATH=./data/audit-logs go run ./cmd/main.go
```

O audit-writer expõe `GET /health`, `GET /ready` e `GET /metrics` em `:8080`.

### 5. Compilar e rodar o audit-query (consultar)

```bash
cd services/audit-query
CC=/usr/bin/gcc CGO_ENABLED=1 go build -o audit-query ./cmd/audit-query
```

**Consultar no MinIO:**
```bash
./audit-query --endpoint http://localhost:9000 --format table
./audit-query --service api-gateway --from 2025-02-01T00:00:00Z --to 2025-02-28T23:59:59Z --search "login" --format table
```

**Consultar em arquivos locais (se usou STORAGE_KIND=local no writer):**
```bash
./audit-query --path ../audit-writer/data/audit-logs --format table
```

Ao final da execução o CLI imprime no stderr: `Query time: Xs (N rows)`.

---

## Configuração

### audit-writer (variáveis de ambiente)

| Variável | Default | Descrição |
|----------|---------|-----------|
| `KAFKA_BROKERS` | `localhost:9092` | Brokers Kafka |
| `KAFKA_TOPIC` | `logs` | Tópico de entrada |
| `KAFKA_GROUP_ID` | `audit-writer` | Consumer group |
| `STORAGE_KIND` | `s3` | `s3` ou `local` |
| `S3_ENDPOINT` | `http://localhost:9000` | Endpoint MinIO/S3 |
| `S3_BUCKET` | `audit-logs` | Bucket |
| `S3_ACCESS_KEY` / `S3_SECRET_KEY` | `minioadmin` | Credenciais |
| `LOCAL_BASE_PATH` | `./data/audit-logs` | Base path quando `STORAGE_KIND=local` |
| `FLUSH_SIZE_BYTES` | 32KB (dev) | Tamanho do buffer para flush |
| `FLUSH_INTERVAL` | 30s (dev) | Intervalo máximo entre flushes |
| `HTTP_ADDR` | `:8080` | Endereço do servidor HTTP (health, metrics) |

### audit-query (flags)

| Flag | Descrição |
|------|-----------|
| `--tenant`, `--service`, `--action` | Filtros por coluna |
| `--from`, `--to` | Intervalo de tempo (RFC3339) |
| `--search` | Busca por string em message, action, resource, actor_id |
| `--limit` | Máximo de linhas (default: 1000) |
| `--bucket` | Bucket S3 (default: audit-logs) |
| `--path` | Caminho local para Parquets (dispensa S3) |
| `--endpoint` | Endpoint S3/MinIO (default: http://localhost:9000) |
| `--format` | `table` ou `json` |

---

## Exemplos de consulta

```bash
# Últimos eventos (tabela)
./audit-query --endpoint http://localhost:9000 --format table --limit 20

# Por serviço e mês
./audit-query --service api-gateway --from 2025-02-01T00:00:00Z --to 2025-02-28T23:59:59Z --format table

# Busca por texto
./audit-query --search "login" --format json --limit 50

# Tenant + intervalo
./audit-query --tenant tenant-acme --from 2025-01-01T00:00:00Z --to 2025-03-31T23:59:59Z --format table
```

Com muitos dados no S3, use `--service` e `--from`/`--to` para restringir partições e evitar timeouts. Detalhes e workaround (sync para local + `--path`) em [services/audit-query/TESTING.md](services/audit-query/TESTING.md).

---

## Layout dos dados no S3 / disco

Particionamento Hive usado pelo audit-writer:

```
bucket ou LOCAL_BASE_PATH/
  service=<nome>/
    year=YYYY/
      month=MM/
        day=DD/
          <uuid>.parquet
          <uuid>.parquet.sha256   # metadado de integridade
```

---

## Documentação adicional

- **[services/audit-query/TESTING.md](services/audit-query/TESTING.md)** — Como testar o CLI (S3 vs local, buckets grandes, exemplos).
- **[docs/ARTICLE_AUDIT_LOG_LAKE_UNIFICADO.md](docs/ARTICLE_AUDIT_LOG_LAKE_UNIFICADO.md)** — Artigo unificado: problema de processo, por que Parquet/Kafka/DuckDB, arquitetura e implementação.

---

## Licença

[Definir licença do projeto.]
