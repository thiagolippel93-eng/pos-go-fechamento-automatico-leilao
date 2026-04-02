# Auction System - Go Expert

Sistema de leiloes distribuido construido em Go com fechamento automatico de leiloes via Goroutines.

## Variaveis de Ambiente

Configuradas em `cmd/auction/.env`:

| Variavel | Descricao | Padrao |
|---|---|---|
| `AUCTION_DURATION` | Duracao do leilao antes do fechamento automatico | `10m` |
| `AUCTION_INTERVAL` | Intervalo maximo para processar lances apos criacao do leilao | `20s` |

## Executando o Projeto

### Com Docker Compose (recomendado)

```bash
docker-compose up --build
```

A API estara disponivel em `http://localhost:8080`.

### Localmente (requer MongoDB rodando)

```bash
# Iniciar apenas o MongoDB
docker-compose up -d mongodb

# Instalar dependencias
go mod download

# Compilar e executar
go run cmd/auction/main.go
```

## Testes

```bash
# Executar todos os testes (requer MongoDB)
go test ./... -v

# Executar teste de fechamento automatico
go test ./internal/infra/database/auction/ -v -run TestAuctionAutoClose
```

O teste de fechamento automatico cria um leilao com duracao de 2 segundos, aguarda o fechamento e verifica se o status foi alterado para `Completed`.

## API Endpoints

### Leiloes

**Criar leilao**

```bash
POST /auction
Content-Type: application/json

{
  "product_name": "Smartphone",
  "category": "Electronics",
  "description": "Smartphone modelo X com 128GB de armazenamento",
  "condition": 1
}
```

Valores de `condition`: `1` (New), `2` (Used), `3` (Refurbished)

**Listar leiloes**

```bash
GET /auction?status=0&category=Electronics&productName=Smart
```

Valores de `status`: `0` (Active), `1` (Completed)


## Fechamento Automatico

Quando um leilão é criado, uma Goroutine e iniciada em background. Essa rotina aguarda o tempo configurado em `AUCTION_DURATION` e em seguida atualiza o status do leilao para `Completed` no banco de dados. Lances enviados apos o fechamento sao automaticamente rejeitados.
