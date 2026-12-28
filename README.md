# AI Usage Tracker

Case técnico da vaga Júnior do Squad AI Coding Tools. É uma versão simplificada do controle de consumo das ferramentas de IA (Devin, GitHub Copilot e Amazon Bedrock) usadas pelas pessoas desenvolvedoras.

| Parte | Tecnologia | Porta |
|---|---|---|
| API | Go 1.27 (biblioteca padrão `net/http`) | 8080 |
| Banco | DynamoDB no LocalStack 4.12 (Docker) | 4566 |
| Frontend | Angular 22 | 4200 |

```
Escrita:  curl / PowerShell ──► API Go :8080 ──► DynamoDB (LocalStack) :4566
Leitura:  Angular :4200     ──► API Go :8080 ──► DynamoDB (LocalStack) :4566
```

> **Antes de tudo:** Go, Angular, Docker e DynamoDB eram novidade para mim. Aprendi o necessário durante o case. Preferi entregar menos coisas que eu entendo de verdade a entregar muitas que eu não saberia explicar. O que ficou faltando está na seção [O que ficou faltando](#o-que-ficou-faltando).

---

## Como rodar

### Pré-requisito
- Docker Desktop

### Subir tudo
```bash
docker compose up --build
```
Esse comando sobe 3 containers, nesta ordem:
1. **localstack**: o DynamoDB. O script `infra/localstack/init-aws.sh` cria a tabela `events` sozinho.
2. **api**: só liga depois que a tabela existe (o `healthcheck` do LocalStack confere isso).
3. **frontend**: o Angular, já compilado e servido pelo nginx.

| O quê | Endereço |
|---|---|
| Tela | http://localhost:4200 |
| API | http://localhost:8080 |
| Health | http://localhost:8080/health |

Para desligar: `Ctrl+C` e depois `docker compose down`.

> O LocalStack não guarda os dados quando o container é reiniciado. Depois de um `docker compose down`, é preciso popular a base de novo.

### Popular a base (seed)
Com o `docker compose up` rodando, em outro terminal:
```bash
bash scripts/seed.sh
```
> No Windows, rode pelo **Git Bash**, que vem junto com o Git.

O script espera a API responder no `/health` e envia, pelo `POST /events`:
- **18 eventos válidos** (resposta 201): 3 developers (`dev-ana`, `dev-bruno`, `dev-carla`), as 3 ferramentas e 3 meses (outubro a dezembro de 2026);
- **3 eventos inválidos** (resposta 400 com a lista de erros): vários campos errados de uma vez, uma data no futuro e uma data fora do ISO-8601.

Depois abra http://localhost:4200 e procure por `dev-ana`.

### Configuração (variáveis de ambiente da API)

| Variável | Para quê | Padrão (rodando fora do Docker) | No Docker |
|---|---|---|---|
| `DYNAMODB_ENDPOINT` | endereço do DynamoDB | `http://localhost:4566` | `http://localstack:4566` |
| `TABLE_NAME` | nome da tabela | `events` | `events` |
| `PORT` | porta da API | `8080` | `8080` |

### Rodar os testes

**API (Go):** usa um repositório falso, então não precisa do Docker ligado.
```bash
cd api
go test -v .
```
Testa a validação (um evento válido grava; um inválido devolve 400 com os 6 erros e não grava) e o cálculo do resumo (soma só a pessoa e o mês certos, a última atividade, 400 para `month=abc` e 404 sem dados).

**Frontend (Angular):** usa uma API de mentira (`HttpTestingController`).
```bash
cd frontend
ng test --watch=false
```
Testa se a tela busca os eventos ao abrir e os ordena, e se as somas respeitam os filtros de developer e de mês.

### Rodar sem Docker (para desenvolver)
```bash
docker compose up localstack   # só o banco
cd api && go run .             # outro terminal
cd frontend && ng serve        # outro terminal
```

---

## Exemplos de uso da API

> No Windows/PowerShell, use `curl.exe` no lugar de `curl`.

### `POST /events`: registrar um evento
```bash
curl -X POST http://localhost:8080/events \
  -H "Content-Type: application/json" \
  -d '{"event_id":"8f14e45f-ceea-4c6a-a1b2-3d4e5f6a7b8c","developer_id":"dev-123","tool":"devin","quantity":12.5,"cost_usd":28.13,"timestamp":"2026-12-15T10:30:00Z"}'
```
Resposta: **201 Created**, com o texto `evento criado`.

**Evento inválido:** a API devolve **todos** os erros de uma vez, não só o primeiro.
```bash
curl -X POST http://localhost:8080/events \
  -H "Content-Type: application/json" \
  -d '{"event_id":"x","developer_id":"","tool":"chatgpt","quantity":0,"cost_usd":-1,"timestamp":"2030-01-01T00:00:00Z"}'
```
```json
400 Bad Request
{
  "errors": [
    { "field": "event_id",     "message": "deve ser um UUID válido" },
    { "field": "developer_id", "message": "não pode ser vazio" },
    { "field": "tool",         "message": "deve ser um de: devin, copilot, bedrock" },
    { "field": "quantity",     "message": "deve ser maior que 0" },
    { "field": "cost_usd",     "message": "deve ser maior ou igual a 0" },
    { "field": "timestamp",    "message": "não pode estar no futuro" }
  ]
}
```

### `GET /developers/{developer_id}/events?limit=20`: eventos de uma pessoa
```bash
curl "http://localhost:8080/developers/dev-123/events?limit=2"
```
```json
{
  "items": [
    { "event_id": "...", "tool": "devin",   "quantity": 2,  "cost_usd": 4.5, "timestamp": "2026-12-15T10:30:00Z" },
    { "event_id": "...", "tool": "copilot", "quantity": 15, "cost_usd": 0.6, "timestamp": "2026-12-15T09:12:00Z" }
  ]
}
```
A lista vem do mais recente para o mais antigo. O `limit` é opcional: o padrão é 20 e o máximo é 100.

### `GET /developers/{developer_id}/summary?month=2026-12`: resumo do mês
```bash
curl "http://localhost:8080/developers/dev-123/summary?month=2026-12"
```
```json
{
  "developer_id": "dev-123",
  "month": "2026-12",
  "total_cost_usd": 32.63,
  "total_events": 2,
  "by_tool": {
    "devin":   { "quantity": 14.5, "cost_usd": 32.63, "events": 2 },
    "copilot": { "quantity": 0,    "cost_usd": 0,     "events": 0 },
    "bedrock": { "quantity": 0,    "cost_usd": 0,     "events": 0 }
  },
  "last_activity": "2026-12-15T10:30:00Z"
}
```
Sem `month`, a API usa o mês corrente (em UTC).

### `GET /health`
```bash
curl http://localhost:8080/health
```
- **200** `{"status":"ok","dynamodb":"ok"}`: a API está no ar e acessa o banco.
- **503** `{"status":"erro","dynamodb":"inacessível"}`: a API está no ar, mas o banco não responde.

### `GET /events` (rota extra, fora do case)
Devolve todos os eventos da tabela. É a rota que o frontend usa hoje (veja as [decisões](#decisões-tomadas)).

### Status HTTP

| Situação | Status |
|---|---|
| Evento gravado | 201 |
| JSON quebrado ou campo inválido no `POST` | 400 |
| `month=abc` | 400 |
| `limit=abc`, `limit=0` ou `limit=-5` | 400 |
| Developer sem eventos (no mês, no caso do resumo) | 404 |
| Erro ao falar com o banco | 500 |
| `/health` com o banco fora do ar | 503 |

---

## Modelagem do DynamoDB

**Tabela `events`**, criada pelo `infra/localstack/init-aws.sh`:

| Item | Chave | Tipo |
|---|---|---|
| Tabela | `event_id` | Partition key (HASH), String |
| Índice `por_developer` (GSI) | `developer_id` | Partition key (HASH), String |
| | `timestamp` | Sort key (RANGE), String |

**Por que `event_id` como chave da tabela?**
O enunciado diz que cada evento tem um `event_id` único. Usando ele como chave, o próprio banco garante que não existam dois eventos com o mesmo id. Se o mesmo evento for enviado duas vezes, ele é **sobrescrito, e não duplicado**, então ele nunca é contado duas vezes no resumo.

**Por que o índice `developer_id + timestamp`?**
As consultas 2 e 3 do case são sempre "os eventos **de uma pessoa**", ordenados ou filtrados **por data**:
- **Listar do mais recente para o mais antigo:** `Query` no índice com `developer_id = X`, ordem decrescente pela sort key.
- **Eventos de um mês:** `Query` com `developer_id = X` e `begins_with(timestamp, "2026-12")`.

**Por que o `timestamp` é salvo como texto?**
Ele é gravado sempre em UTC, no formato `2026-12-15T10:30:00Z`. Como esse formato começa pelo ano, depois o mês, o dia e a hora, **a ordem alfabética do texto é a mesma ordem cronológica**. Isso permite ordenar e filtrar por prefixo (`"2026-12"`) sem converter a data.

> **Limitação conhecida:** o índice foi criado pensando nas consultas acima, mas **o código ainda usa `Scan`** (lê a tabela inteira) e filtra no Go. Escolhi assim porque era mais simples para eu aprender e funciona bem com poucos dados. Com muitos eventos isso fica lento e caro. O próximo passo é trocar por `Query` no índice `por_developer` (veja [O que ficou faltando](#o-que-ficou-faltando)).

---

## Decisões tomadas

**API**
- **Só a biblioteca padrão (`net/http`).** O roteamento do Go 1.22 já aceita método e parâmetro na rota (`GET /developers/{developer_id}/summary`, lido com `r.PathValue`).
- **Interface `Repositorio`.** Os handlers falam com uma interface (`Salvar`, `Todos`, `Ping`), não direto com o DynamoDB. Isso separa a regra do acesso ao banco e permite trocar o banco por um repositório falso nos testes.
- **A validação junta todos os erros.** Cada regra que falha é anotada numa lista, e no final a API responde 400 com a lista inteira, no formato `{"errors":[{"field","message"}]}` pedido no case.
- **`limit` acima de 100 vira 100** em vez de dar erro. `limit` que não é número, ou é menor que 1, dá 400.
- **`month` vazio usa o mês atual em UTC.** Um `month` fora do formato `AAAA-MM` dá 400.
- **404 para developer sem dados.** No resumo, isso vale para o mês pedido. Na listagem, vale para quando a pessoa não tem nenhum evento.
- **`/health` usa o `DescribeTable`.** Ele só pergunta se a tabela existe e não lê os eventos, então é uma checagem leve.
- **Dockerfile em duas etapas (multi-stage).** A API é compilada numa imagem com Go e copiada para uma imagem `alpine` pequena, só com o programa. O Angular é compilado com Node e servido pelo `nginx`.
- **A API espera a tabela existir.** O `docker-compose.yml` tem um `healthcheck` no LocalStack que só passa quando a tabela `events` já foi criada, e a API usa `depends_on: condition: service_healthy`.
- **LocalStack fixado na versão 4.12**, porque as versões mais novas pedem um token de autenticação.

**Ligação entre o frontend e a API: CORS**
A API responde com o cabeçalho `Access-Control-Allow-Origin: http://localhost:4200` (função `comCORS`) e trata o `OPTIONS`. Escolhi CORS em vez de proxy do Angular porque é um único lugar para configurar e eu entendia melhor o que estava acontecendo.

**Frontend**
- Uma tela com campo de developer, seletor de mês, totais (casos e quantidade), tabela de eventos, tabela por ferramenta (quantidade e custo) e os 5 eventos mais recentes.
- Usa **signals**: quando o filtro de developer ou de mês muda, as tabelas e os totais se atualizam na hora, sem botão.
- **Trade-off:** a tela busca todos os eventos uma vez (`GET /events`) e filtra e soma no próprio componente. Fiz assim porque foi como consegui entender e montar a lógica sozinho, e porque com poucos dados a resposta é imediata. O correto para escala é a tela chamar o `/summary` e o `/developers/{id}/events`, que a API já tem prontos.

---

## Estrutura do projeto

```
/
├── api/
│   ├── main.go          # rotas, handlers, validação e cálculo do resumo
│   ├── main_test.go     # testes da validação e do resumo
│   ├── dynamo.go        # interface Repositorio, acesso ao DynamoDB e variáveis de ambiente
│   ├── Dockerfile
│   ├── go.mod
│   └── go.sum
├── frontend/
│   ├── Dockerfile
│   ├── .dockerignore
│   └── src/
│       ├── index.html
│       └── app/
│           ├── app.ts       # componente: busca na API, filtros e somas
│           ├── app.spec.ts  # testes do componente
│           ├── app.html     # tela
│           ├── app.css      # estilo
│           └── app.config.ts
├── infra/localstack/init-aws.sh   # cria a tabela no startup
├── scripts/seed.sh                # popula a base para a demonstração
├── docker-compose.yml
└── README.md
```

---

## O que ficou faltando

Fui honesto aqui sobre o que não deu tempo, e como eu faria cada item.

| Item | Situação | Como eu faria |
|---|---|---|
| Estados de carregando, erro e vazio na tela | ❌ | Um signal `carregando` e um signal `erro`, tratados no `subscribe` (com `next` e `error`), e uma mensagem quando não houver eventos |
| Card de última atividade | ⚠️ a tela mostra os totais e o custo por ferramenta, mas não a data da última atividade | Percorrer os eventos filtrados e guardar o maior `timestamp` (texto ISO: maior = mais recente) |
| Logs das requisições | ⚠️ só os erros são impressos (`fmt.Println`) | Um middleware que registra método, caminho, status e tempo de cada requisição, de preferência com `log/slog` em JSON |
| Usar `Query` no índice | ⚠️ usa `Scan` | `Query` em `por_developer` com `ScanIndexForward=false` para a lista e `begins_with` para o mês |
| `409` para evento duplicado | ⚠️ hoje sobrescreve e responde 201 | `PutItem` com `ConditionExpression: attribute_not_exists(event_id)` e devolver 409 quando a condição falhar |
| Frontend usar um service e as rotas do case | ⚠️ chamada direto no componente, via `GET /events` | Um `ConsumoService` com `resumo(dev, mes)` e `eventos(dev, limit)` |
| Filtro de developer exato | ⚠️ usa `includes` (`ana` também pega `mariana`) | Trocar para comparação exata (`===`) |
| Erros 404 e de `limit` no mesmo formato JSON | ⚠️ hoje é um texto simples | Usar o mesmo `{"errors":[...]}` do `POST` |
| Valores monetários | ⚠️ `float64` pode gerar `8.879999` | Arredondar para 2 casas na resposta, ou guardar em centavos (inteiro) |
| Separar em pacotes (`handler`, `service`, `repository`) | ⚠️ tudo no `package main` | Mover a validação e o resumo para `service`, e o DynamoDB para `repository` |

**Limitação conhecida da validação:** se o `timestamp` vier num formato que não é ISO-8601 (ex.: `"abc"`), o Go falha já ao ler o JSON, porque o campo é `time.Time`. Nesse caso a resposta traz só o erro do `timestamp`, não os dos outros campos. Para devolver tudo junto, o campo teria que ser lido como texto e convertido com `time.Parse` dentro da validação.

---

## Como usei IA

Usei o **Claude (Anthropic)** durante todo o case, principalmente como **professor**, porque eu estava aprendendo Go, Angular, Docker e DynamoDB do zero. Pedi explicações passo a passo e exercícios, e procurei escrever eu mesmo a lógica principal, para entender o que estava entregando.

**O que eu fiz:**
- Os tipos (`Requisicao`, `Evento`) e a estrutura da API.
- O `POST /events` com as regras de validação (UUID com regex, ferramentas permitidas, quantidade, custo e data no futuro).
- As funções que a API chama, incluindo a lógica do resumo mensal (`listarMes`): o loop, as somas por ferramenta e a última atividade.
- Todo o TypeScript e o HTML do Angular: a busca na API, os filtros por developer e mês, as somas por ferramenta e a lista dos mais recentes.

**Onde a IA me ajudou:**
- **Aprender Go:** structs, ponteiros, interfaces, tratamento de erros, pacotes e como funciona o `http.ResponseWriter` e o `*http.Request`.
- **Banco de dados:** subir o LocalStack no Docker, o script que cria a tabela (`init-aws.sh`) e a conexão com o DynamoDB pelo AWS SDK (`dynamo.go`: `PutItem`, `Scan`, conversão dos itens).
- **Ligação com o frontend:** o `HttpClient`, o `subscribe` e o CORS na API.
- **Tratamento de erros:** transformar a validação para devolver **todos** os erros em JSON, e os 400 de `month` inválido.
- **A rota `GET /health`** e a função `Ping`.
- **Docker e configuração:** os `Dockerfile` da API e do frontend, o `docker-compose.yml` completo e a leitura das variáveis de ambiente.
- **Testes:** os testes da API (`main_test.go`) e do Angular (`app.spec.ts`).
- **Seed:** o `scripts/seed.sh`.
- **A rota `GET /developers/{id}/events`**, com o `limit`.
- **Correções e otimizações:** o servidor que era ligado duas vezes, a proteção contra datas vazias no resumo e a organização do código.
- **O CSS** da tela.
- **Revisão do projeto** comparando com os requisitos do case, que gerou a lista de [O que ficou faltando](#o-que-ficou-faltando).

Em todos esses pontos, eu li, testei e pedi explicação até entender o que o código faz. Aprendi muito mais assim do que se tivesse só copiado.
