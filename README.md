# servidor-http-com-csrf

Servidor HTTP em Go para operações bancárias simples, com PostgreSQL, respostas JSON e proteção CSRF nas rotas que alteram dados.

## Funcionalidades

- Criar conta para `pessoa_fisica` e `pessoa_juridica`
- Consultar saldo
- Depositar dinheiro
- Sacar dinheiro
- Transferir dinheiro entre contas
- Fechar conta
- Emitir e validar token CSRF

## Estrutura

```text
.
├── cmd/api
├── internal/config
├── internal/httpapi
├── internal/middleware
├── internal/model
├── internal/repository
├── internal/service
└── migrations
```

## Banco de dados

As migrations SQL estão em [migrations/001_create_pessoa_fisica.sql](/home/dirleiflsilva/projetos/Rocketseat/Golang/desafios/servidor-http-com-csrf/migrations/001_create_pessoa_fisica.sql) e [migrations/002_create_pessoa_juridica.sql](/home/dirleiflsilva/projetos/Rocketseat/Golang/desafios/servidor-http-com-csrf/migrations/002_create_pessoa_juridica.sql).

Exemplo de criação do banco local:

```sql
CREATE DATABASE bank;
```

Exemplo para aplicar as migrations com `psql`:

```bash
psql postgres://postgres:postgres@localhost:5432/bank?sslmode=disable -f migrations/001_create_pessoa_fisica.sql
psql postgres://postgres:postgres@localhost:5432/bank?sslmode=disable -f migrations/002_create_pessoa_juridica.sql
```

## Variáveis de ambiente

```bash
export HTTP_ADDRESS=:8080
export DATABASE_URL=postgres://postgres:postgres@localhost:5432/bank?sslmode=disable
export CSRF_SECRET=troque-este-segredo-em-producao
```

## Executando

```bash
go run ./cmd/api
```

## Fluxo de CSRF

Antes de chamar qualquer rota `POST` ou `DELETE`, obtenha um token:

```bash
curl -i http://localhost:8080/csrf-token
```

Essa rota responde com JSON e também define um cookie `csrf_token`. Nas próximas requisições mutáveis, envie:

- o cookie retornado por `/csrf-token`
- o header `X-CSRF-Token` com o mesmo valor do campo `csrf_token`

## Rotas

### 1. Criar conta

`POST /conta`

Pessoa física:

```bash
curl -X POST http://localhost:8080/conta \
  -H 'Content-Type: application/json' \
  -H 'X-CSRF-Token: SEU_TOKEN' \
  -H 'Cookie: csrf_token=COOKIE_ASSINADO' \
  -d '{
    "tipo": "fisica",
    "nome": "Ana Souza",
    "categoria": "premium",
    "email": "ana@example.com",
    "celular": "11999999999",
    "idade": 30,
    "saldo": 1000,
    "renda_mensal": 7500
  }'
```

Pessoa jurídica:

```bash
curl -X POST http://localhost:8080/conta \
  -H 'Content-Type: application/json' \
  -H 'X-CSRF-Token: SEU_TOKEN' \
  -H 'Cookie: csrf_token=COOKIE_ASSINADO' \
  -d '{
    "tipo": "juridica",
    "nome": "Empresa XPTO",
    "categoria": "empresa",
    "email": "contato@xpto.com",
    "celular": "1133334444",
    "idade": 12,
    "saldo": 5000,
    "faturamento": 250000
  }'
```

### 2. Consultar saldo

`GET /conta/{id}/saldo?tipo=fisica`

```bash
curl http://localhost:8080/conta/1/saldo?tipo=fisica
```

### 3. Depositar dinheiro

`POST /conta/{id}/deposito?tipo=fisica`

```bash
curl -X POST 'http://localhost:8080/conta/1/deposito?tipo=fisica' \
  -H 'Content-Type: application/json' \
  -H 'X-CSRF-Token: SEU_TOKEN' \
  -H 'Cookie: csrf_token=COOKIE_ASSINADO' \
  -d '{"valor": 150}'
```

### 4. Sacar dinheiro

`POST /conta/{id}/saque?tipo=fisica`

```bash
curl -X POST 'http://localhost:8080/conta/1/saque?tipo=fisica' \
  -H 'Content-Type: application/json' \
  -H 'X-CSRF-Token: SEU_TOKEN' \
  -H 'Cookie: csrf_token=COOKIE_ASSINADO' \
  -d '{"valor": 50}'
```

### 5. Transferir dinheiro

`POST /conta/transferencia`

```bash
curl -X POST http://localhost:8080/conta/transferencia \
  -H 'Content-Type: application/json' \
  -H 'X-CSRF-Token: SEU_TOKEN' \
  -H 'Cookie: csrf_token=COOKIE_ASSINADO' \
  -d '{
    "conta_origem_id": 1,
    "conta_origem_tipo": "fisica",
    "conta_destino_id": 2,
    "conta_destino_tipo": "juridica",
    "valor": 100
  }'
```

### 6. Fechar conta

`DELETE /conta/{id}?tipo=juridica`

```bash
curl -X DELETE 'http://localhost:8080/conta/2?tipo=juridica' \
  -H 'X-CSRF-Token: SEU_TOKEN' \
  -H 'Cookie: csrf_token=COOKIE_ASSINADO'
```

## Respostas JSON

Sucesso:

```json
{
  "mensagem": "deposito realizado",
  "saldo": 1150
}
```

Erro:

```json
{
  "erro": "saldo insuficiente"
}
```

## Testes

```bash
GOTOOLCHAIN=local GOCACHE=/tmp/go-build GOMODCACHE=/tmp/go-mod-cache go test ./...
```
