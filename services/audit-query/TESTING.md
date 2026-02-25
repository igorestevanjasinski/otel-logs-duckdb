# Como testar o audit-query CLI

## Pré-requisito: ter Parquets para consultar

O audit-query lê arquivos Parquet escritos pelo **audit-writer**, no layout Hive:
`service=<nome>/year=YYYY/month=MM/day=DD/<uuid>.parquet`.

Você pode testar de duas formas: **S3/MinIO** ou **arquivos locais**.

---

## Opção 1: Testar contra S3 (MinIO)

1. **Subir a stack** (MinIO + Kafka + Zookeeper; opcionalmente OTel + logs-generator + audit-writer):
   ```bash
   cd /home/igorjasinski/otel-logs-duckdb
   docker compose up -d minio   # mínimo para só testar query
   ```

2. **Criar o bucket no MinIO** (se o audit-writer ainda não tiver criado):
   - Abra http://localhost:9001 (MinIO Console)
   - Login: `minioadmin` / `minioadmin`
   - Crie um bucket chamado `audit-logs`

3. **Gerar dados** (para ter o que consultar):
   - Suba Kafka, logs-generator, otel-collector e audit-writer
   - Configure o audit-writer com `S3_ENDPOINT=http://minio:9000`, `S3_BUCKET=audit-logs`
   - Deixe rodar até gravar alguns Parquets no MinIO

4. **Rodar o audit-query** (na sua máquina, com o binário que você compilou):
   ```bash
   cd /home/igorjasinski/otel-logs-duckdb/services/audit-query
   ./audit-query --endpoint http://localhost:9000 --format table
   ./audit-query --endpoint http://localhost:9000 --service "nome-do-serviço" --format json
   ./audit-query --endpoint http://localhost:9000 --search "login" --limit 10
   ```

---

## Opção 2: Testar com Parquets locais (mais rápido)

1. **Fazer o audit-writer gravar em disco** (em vez de S3):
   ```bash
   STORAGE_KIND=local LOCAL_BASE_PATH=./data/audit-logs go run ./cmd/main.go
   ```
   (rode a partir do diretório do audit-writer; ajuste Kafka/MinIO se precisar.)

2. **Aguardar** até existirem arquivos em `./data/audit-logs` (ex.: `service=foo/year=2025/month=02/day=23/xxx.parquet`).

3. **Consultar com o audit-query** usando `--path`:
   ```bash
   cd /home/igorjasinski/otel-logs-duckdb/services/audit-query
   ./audit-query --path ./data/audit-logs --format table
   ./audit-query --path ./data/audit-logs --search "login" --format json --limit 5
   ```
   (Use o caminho real da pasta onde estão os Parquets; pode ser relativo ao audit-query ou absoluto.)

---

## Buckets grandes (muitos GB no S3)

Com muito dado no MinIO/S3, listar e ler tudo pode causar timeout ("Failed to read connection"). O CLI reduz o problema de duas formas:

1. **Prefixo restrito**  
   Se você passar `--service` e `--from` / `--to`, o DuckDB só lista e lê as partições daquele serviço e dos meses no intervalo (ex.: `service=api-gateway/year=2025/month=02`, `month=03`, …). Assim ele toca em menos arquivos.

2. **Menos conexões em paralelo**  
   O DuckDB é configurado com `threads=4` para não abrir muitas conexões ao mesmo tempo no MinIO.

**Recomendação para muitos dados:** use sempre `--service` e um intervalo de datas razoável, por exemplo:
```bash
./audit-query --service api-gateway --from 2025-02-01T00:00:00Z --to 2025-02-28T23:59:59Z --search "limit" --format table
```

### Se ainda der "Failed to read connection"

O DuckDB lê cada Parquet via HTTP; MinIO ou a rede podem fechar a conexão em transferências longas. **Workaround:** baixe a partição para disco e consulte com `--path` (sem HTTP na leitura):

1. **Com MinIO Client (mc):**
   ```bash
   mc alias set myminio http://localhost:9000 minioadmin minioadmin
   mkdir -p ./data/audit-logs
   mc cp --recursive myminio/audit-logs/service=api-gateway/ ./data/audit-logs/
   ./audit-query --path ./data/audit-logs --service api-gateway --from 2025-02-01T00:00:00Z --to 2026-02-28T23:59:59Z --search limit --format table
   ```

2. **Com AWS CLI (compatível com MinIO):**
   ```bash
   export AWS_ACCESS_KEY_ID=minioadmin AWS_SECRET_ACCESS_KEY=minioadmin
   aws s3 cp --endpoint-url http://localhost:9000 s3://audit-logs/ ./data/audit-logs/ --recursive
   ./audit-query --path ./data/audit-logs --from 2025-02-01T00:00:00Z --to 2026-02-28T23:59:59Z --format table
   ```

Assim o DuckDB lê os arquivos locais e o erro de conexão HTTP deixa de ocorrer.

---

## Flags úteis

| Flag        | Exemplo                    | Uso |
|------------|----------------------------|-----|
| `--endpoint` | `http://localhost:9000`   | MinIO (obrigatório para S3) |
| `--path`     | `./data/audit-logs`       | Parquets locais (dispensa S3) |
| `--bucket`   | `audit-logs`              | Bucket S3 (default: audit-logs) |
| `--tenant`   | `tenant-acme`             | Filtro por tenant_id |
| `--service`  | `api-gateway`             | Filtro por service |
| `--action`   | `user.login`               | Filtro por action |
| `--from` / `--to` | `2025-02-23T00:00:00Z` | Intervalo de tempo (RFC3339) |
| `--search`   | `login`                   | Texto em message, action, resource, actor_id |
| `--limit`    | `100`                     | Máximo de linhas (default: 1000) |
| `--format`   | `table` ou `json`         | Saída em tabela ou JSON |

---

## Exemplo completo (local)

```bash
# Terminal 1: audit-writer escrevendo em disco
cd /home/igorjasinski/otel-logs-duckdb/services/audit-writer
STORAGE_KIND=local LOCAL_BASE_PATH=./data/audit-logs go run ./cmd/main.go

# Terminal 2: depois de existirem Parquets em audit-writer/data/audit-logs
cd /home/igorjasinski/otel-logs-duckdb/services/audit-query
./audit-query --path ../audit-writer/data/audit-logs --format table --limit 20
./audit-query --path ../audit-writer/data/audit-logs --search "order" --format json
```

Resumo: você precisa **ter Parquets** (via audit-writer em S3 ou em `--path`) e então rodar `./audit-query` com `--endpoint` (S3) ou `--path` (local).

---

## Exemplos de consulta

Use `--endpoint http://localhost:9000` para S3/MinIO ou `--path <pasta>` para Parquets locais em todos os exemplos abaixo.

### 1. Buscar uma string em qualquer campo (message, action, resource, actor_id)

```bash
./audit-query --search "login"
./audit-query --search "login" --format json --limit 50
./audit-query --search "order.created" --format table
./audit-query --search "erro" --limit 20
```

### 2. Filtrar por um mês específico (fevereiro de 2025)

```bash
./audit-query --from 2025-02-01T00:00:00Z --to 2025-02-28T23:59:59Z --format table
./audit-query --from 2025-02-01T00:00:00Z --to 2025-02-28T23:59:59Z --format json --limit 100
```

### 3. Filtrar por um dia específico

```bash
./audit-query --from 2025-02-23T00:00:00Z --to 2025-02-23T23:59:59Z
./audit-query --from 2025-02-23T00:00:00Z --to 2025-02-23T23:59:59Z --search "payment"
```

### 4. Filtrar por um range de meses (jan a mar 2025)

```bash
./audit-query --from 2025-01-01T00:00:00Z --to 2025-03-31T23:59:59Z --format table
./audit-query --from 2025-01-01T00:00:00Z --to 2025-03-31T23:59:59Z --limit 500
```

### 5. Buscar string dentro de um mês (ex.: “login” em fev/2025)

```bash
./audit-query --search "login" --from 2025-02-01T00:00:00Z --to 2025-02-28T23:59:59Z
./audit-query --search "login" --from 2025-02-01T00:00:00Z --to 2025-02-28T23:59:59Z --format json --limit 200
```

### 6. Buscar string em um range de dias (ex.: uma semana)

```bash
./audit-query --search "order" --from 2025-02-17T00:00:00Z --to 2025-02-23T23:59:59Z --format table
```

### 7. Combinar tenant + service + intervalo de datas

```bash
./audit-query --tenant tenant-acme --service api-gateway --from 2025-02-01T00:00:00Z --to 2025-02-28T23:59:59Z
./audit-query --tenant tenant-acme --action user.login --from 2025-02-01T00:00:00Z --to 2025-02-28T23:59:59Z --limit 50
```

### 8. Resumo rápido (datas em UTC)

| Objetivo              | --from / --to (RFC3339) |
|-----------------------|--------------------------|
| Um dia                | `--from 2025-02-23T00:00:00Z --to 2025-02-23T23:59:59Z` |
| Um mês                | `--from 2025-02-01T00:00:00Z --to 2025-02-28T23:59:59Z` |
| Vários meses          | `--from 2025-01-01T00:00:00Z --to 2025-03-31T23:59:59Z` |
| String nesse período  | Adicione `--search "texto"` aos comandos acima. |
