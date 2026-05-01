# Labs Auction GoExpert

API de leiloes do desafio GoExpert com fechamento automatico de auction usando goroutine.

## Requisitos

- Docker
- Docker Compose
- Go 1.20 ou superior, caso queira rodar testes localmente

## Configuracao

As variaveis de ambiente ficam em `cmd/auction/.env`.

```env
BATCH_INSERT_INTERVAL=20s
MAX_BATCH_SIZE=4
AUCTION_DURATION=20s
MONGO_INITDB_ROOT_USERNAME=admin
MONGO_INITDB_ROOT_PASSWORD=admin
MONGODB_URL=mongodb://admin:admin@mongodb:27017/auctions?authSource=admin
MONGODB_DB=auctions
```

`AUCTION_DURATION` define por quanto tempo um leilao fica ativo. O valor deve usar o formato aceito pelo Go em `time.ParseDuration`, como `10s`, `2m`, `1h`.

Para compatibilidade com a base original, `AUCTION_INTERVAL` tambem e aceito caso `AUCTION_DURATION` nao esteja configurado.

## Rodando com Docker Compose

```bash
docker compose up --build
```

A API ficara disponivel em:

```text
http://localhost:8080
```

## Endpoints principais

Criar leilao:

```bash
curl -X POST http://localhost:8080/auction \
  -H "Content-Type: application/json" \
  -d '{
    "product_name": "Notebook",
    "category": "Eletronicos",
    "description": "Notebook em excelente estado",
    "condition": 1
  }'
```

Buscar leilao por ID:

```bash
curl http://localhost:8080/auction/{auctionId}
```

Criar lance:

```bash
curl -X POST http://localhost:8080/bid \
  -H "Content-Type: application/json" \
  -d '[
    {
      "user_id": "user-id",
      "auction_id": "auction-id",
      "amount": 100
    }
  ]'
```

## Fechamento automatico

Ao criar um leilao, o repository agenda uma goroutine. Quando a duracao configurada em `AUCTION_DURATION` expira, ela atualiza o documento no MongoDB para `status = Completed`.

## Testes

```bash
go test ./...
```

O teste `TestCreateAuctionClosesAutomaticallyAfterConfiguredDuration` cria um leilao com uma duracao curta e verifica se o update automatico para status fechado foi executado.
