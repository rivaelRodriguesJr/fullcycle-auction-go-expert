# Leilões com fechamento automático (Go)

Ao criar um leilão, uma goroutine é agendada (`internal/infra/database/auction/create_auction.go`)
e, após `AUCTION_DURATION`, atualiza o status para fechado (`Completed`). Lances em leilões fechados são descartados.

## Variáveis de ambiente
| Variável | Descrição | Exemplo |
|---|---|---|
| `AUCTION_DURATION` | Duração do leilão (formato Go: `30s`, `5m`, `1h`). Padrão `5m` | `2m` |
| `BATCH_INSERT_INTERVAL` | Intervalo de gravação de lances em lote | `1s` |
| `MAX_BATCH_SIZE` | Tamanho máximo do lote | `10` |
| `MONGODB_URL` / `MONGODB_DB` | Conexão MongoDB | ver `cmd/auction/.env` |

Local: edite `cmd/auction/.env`. Docker: edite `environment` do serviço `app` em `docker-compose.yaml`.

## Rodando com Docker
```
docker compose up --build
```
API em http://localhost:8081 (mude o mapeamento de porta no compose se estiver ocupada).

## Rodando localmente
```
docker compose up -d mongodb
go run ./cmd/auction     # a partir da raiz do repositório
```

## Testes
Requer MongoDB em execução (`docker compose up -d mongodb`); o teste é ignorado se ele não estiver acessível.
```
go test ./internal/infra/database/auction/ -run TestAuctionAutoClose -v
```
