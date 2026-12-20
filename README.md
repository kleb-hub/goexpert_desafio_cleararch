# Clean Architecture — Listagem de Orders (REST, gRPC e GraphQL)

## Execução

```bash
docker compose up
```

O `docker compose up` sobe o MySQL, aguarda o banco entrar em Healthy, executa o build e inicia a aplicação. As migrações em `migrations/` são aplicadas automaticamente na inicialização (golang-migrate) antes dos servidores subirem.

## Portas

| Serviço  | Porta  | Endpoint                          |
|----------|--------|-----------------------------------|
| REST     | 8000   | `POST /order`, `GET /order`       |
| gRPC     | 50051  | `pb.OrderService`                 |
| GraphQL  | 8080   | Playground em `/`, API em `/query`|

## Variáveis de ambiente

| Variável             | Default     | Descrição              |
|----------------------|-------------|------------------------|
| `DB_DRIVER`          | `mysql`     | Driver do banco        |
| `DB_HOST`            | `localhost` | Host do MySQL          |
| `DB_PORT`            | `3306`      | Porta do MySQL         |
| `DB_USER`            | `root`      | Usuário                |
| `DB_PASSWORD`        | `root`      | Senha                  |
| `DB_NAME`            | `orders`    | Nome do banco          |
| `WEB_SERVER_PORT`    | `8000`      | Porta REST             |
| `GRPC_SERVER_PORT`   | `50051`     | Porta gRPC             |
| `GRAPHQL_SERVER_PORT`| `8080`      | Porta GraphQL          |

No `docker-compose.yaml` o app já recebe `DB_HOST=mysql` (nome do serviço).

## Testando

- **REST**: veja `api.http` ou use `Invoke-RestMethod`/`curl`.
- **GraphQL**: abra http://localhost:8080 (playground) e execute `{ listOrders { id Price Tax FinalPrice } }`.
- **gRPC**: `evans -r repl` → `package pb` → `service OrderService` → `call ListOrders`.

## Migrações

Arquivos em `migrations/` no formato golang-migrate (`NNNNNN_nome.up.sql` / `.down.sql`). 
