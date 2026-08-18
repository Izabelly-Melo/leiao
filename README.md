# Sistema de Leilões — Fechamento Automático (Go Expert)

Sistema de leilões em Go, baseado no projeto do curso [labs-auction-goexpert](https://github.com/devfullcycle/labs-auction-goexpert),
com a funcionalidade de **fechamento automático de leilões** via Goroutines.

## Funcionalidade implementada

Ao criar um leilão, uma Goroutine é iniciada em `internal/infra/database/auction/create_auction.go`
(dentro de `CreateAuction`). Essa rotina monitora o tempo de duração do leilão de forma assíncrona
(sem bloquear a thread principal / a resposta da API) e, quando o tempo configurado expira,
atualiza automaticamente o status do leilão para **fechado** (`Completed`) diretamente no MongoDB.

```go
go func() {
    select {
    case <-time.After(getAuctionInterval()):
        update := bson.M{"$set": bson.M{"status": auction_entity.Completed}}
        _, err := ar.Collection.UpdateOne(ctx, bson.M{"_id": auctionEntity.Id}, update)
        ...
    }
}()
```

A duração é obtida via variável de ambiente (`getAuctionInterval`), com um fallback de 5 minutos
caso a variável não esteja definida ou seja inválida.

## Como rodar o projeto

Pré-requisitos: Docker e Docker Compose instalados.

```bash
docker-compose -f docker_compose.yml up --build
```

Isso sobe dois serviços:

- **app**: API do sistema de leilões, exposta em `http://localhost:8080`
- **mongodb**: banco de dados MongoDB, exposto em `localhost:27017`

### Endpoints principais

| Método | Rota                          | Descrição                          |
|--------|-------------------------------|-------------------------------------|
| POST   | `/auction`                    | Cria um novo leilão                 |
| GET    | `/auction`                    | Lista leilões (filtros opcionais)   |
| GET    | `/auction/:auctionId`         | Busca um leilão por id              |
| GET    | `/auction/winner/:auctionId`  | Busca o lance vencedor de um leilão |
| POST   | `/bid`                        | Cria um lance                       |
| GET    | `/bid/:auctionId`             | Lista lances de um leilão           |
| GET    | `/user/:userId`               | Busca um usuário por id             |

## Variáveis de ambiente

As variáveis ficam em `cmd/auction/.env` e são carregadas automaticamente pela aplicação
(e usadas pelo `docker-compose` via `env_file`).

| Variável                | Descrição                                                                 | Exemplo   |
|--------------------------|----------------------------------------------------------------------------|-----------|
| `AUCTION_INTERVAL`       | Duração do leilão. Passado esse tempo desde a criação, o leilão é fechado automaticamente pela Goroutine. Aceita qualquer duração válida do Go (`time.ParseDuration`), ex: `20s`, `5m`, `1h`. | `20s`     |
| `BATCH_INSERT_INTERVAL`  | Intervalo máximo para inserção em lote dos lances pendentes.               | `20s`     |
| `MAX_BATCH_SIZE`         | Quantidade máxima de lances acumulados antes de forçar a inserção em lote. | `4`       |
| `MONGODB_URL`            | String de conexão do MongoDB.                                              | `mongodb://admin:admin@mongodb:27017/auctions?authSource=admin` |
| `MONGODB_DB`             | Nome do banco de dados usado pela aplicação.                               | `auctions`|

> `AUCTION_INTERVAL` é o nome usado no código (equivalente ao `AUCTION_DURATION` citado no
> enunciado do desafio) — é essa variável que controla quanto tempo um leilão fica aberto
> antes do fechamento automático. Para testar rapidamente, use valores curtos como `10s` ou `20s`.

Exemplo de `cmd/auction/.env`:

```env
BATCH_INSERT_INTERVAL=20s
MAX_BATCH_SIZE=4
AUCTION_INTERVAL=20s

MONGO_INITDB_ROOT_USERNAME=admin
MONGO_INITDB_ROOT_PASSWORD=admin
MONGODB_URL=mongodb://admin:admin@mongodb:27017/auctions?authSource=admin
MONGODB_DB=auctions
```

## Como rodar os testes

O teste automatizado (`internal/infra/database/auction/create_auction_test.go`) comprova o
fechamento automático de ponta a ponta:

1. Cria um leilão e confirma que nasce com status **Active** (aberto).
2. Aguarda o tempo configurado em `AUCTION_INTERVAL` (o teste usa um valor curto, `3s`, só para
   a execução do teste).
3. Busca o leilão novamente e confirma que o status foi alterado automaticamente para
   **Completed** (fechado), sem nenhuma chamada manual de update.

Para rodar, é necessário um MongoDB acessível (o teste se conecta via `MONGODB_URL`/`MONGODB_DB`,
com fallback para `mongodb://admin:admin@localhost:27017/auctions?authSource=admin`). Basta subir
o Mongo do `docker-compose` e rodar:

```bash
docker-compose -f docker_compose.yml up -d mongodb

go test ./internal/infra/database/auction/... -v
```

Se o MongoDB não estiver acessível, o teste é pulado (`SKIP`) em vez de falhar, para não quebrar
execuções sem banco disponível.

## Stack

- Go
- Gin (HTTP)
- MongoDB (driver oficial `go.mongodb.org/mongo-driver`)
- Docker / Docker Compose