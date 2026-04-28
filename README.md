# Desafio Full Cycle - Client/Server com Timeouts

Projeto em Go com dois programas:

- `server.go`: servidor HTTP na porta `8080`, consulta API externa de câmbio e persiste em SQLite.
- `client.go`: consome o endpoint local `/cotacao` e grava o valor em `cotacao.txt`.

## Requisitos

- Go 1.22+ (ou compatível)

## Como rodar

1. Instale as dependências:

```bash
go mod tidy
```

2. Em um terminal, inicie o servidor:

```bash
go run server.go
```

3. Em outro terminal, execute o cliente:

```bash
go run client.go
```

## Timeouts implementados

- `server.go`
  - Timeout de `200ms` para chamada da API externa (`context.WithTimeout`).
  - Timeout de `10ms` para persistência no SQLite (`context.WithTimeout`).
- `client.go`
  - Timeout de `300ms` para chamada ao servidor local (`context.WithTimeout`).

## Saídas esperadas

- O servidor retorna JSON no formato:

```json
{
  "bid": "5.1234"
}
```

- O cliente gera arquivo `cotacao.txt` com formato:

```txt
Dólar: 5.1234
```

## Banco de dados

O servidor cria automaticamente o arquivo `cotacoes.db` com a tabela:

- `cotacoes(id, bid, created_at)`

## Logs

- Timeouts de API externa ou banco são logados no console do servidor.
- Timeout da chamada do cliente ao servidor é logado no console do cliente.
