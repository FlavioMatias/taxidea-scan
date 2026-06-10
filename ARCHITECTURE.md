# taxidea-scan — Arquitetura

## Visão Geral

Ferramenta CLI em Go que **varre automaticamente uma API REST** lendo sua especificação OpenAPI (Swagger), dispara requisições para cada endpoint e classifica quais estão protegidos por autenticação.

**Caso de uso principal:** auditar se endpoints de uma API exigem autenticação ou estão expostos sem proteção.

---

## Fluxo de Execução

```
config.yml
    │
    ▼
[config.Load]          ← flags CLI: --auth <perfil> --path <prefixo>
    │
    ├──▶ [swagger.Extractor]   GET /v3/api-docs  →  []Endpoint
    │
    ├──▶ [auth.Manager]        POST /auth/login  →  Authorization header
    │
    └──▶ [pipeline.Pipeline]
              │
              └── para cada Endpoint:
                    └── [FireAndSee.Run]
                              │
                              ├── param.Resolver  → resolve {id}, {userId} na URL
                              ├── param.PayloadFactory → gera body sintético do schema
                              ├── httpclient.Client.Do → dispara HTTP
                              └── reporter.Reporter.Print → imprime resultado colorido
```

---

## Estrutura de Pacotes

```
taxidea-scan/
├── cmd/
│   └── main.go                  # entrypoint — monta e conecta todas as dependências
│
├── internal/
│   ├── config/
│   │   └── config.go            # lê config.yml + flags CLI (--auth, --path)
│   │
│   ├── auth/
│   │   └── manager.go           # faz login e devolve headers de autenticação
│   │
│   ├── swagger/
│   │   └── extractor.go         # baixa e parseia o OpenAPI spec; extrai endpoints
│   │
│   ├── param/
│   │   ├── resolver.go          # substitui path params ({id} → 1) via config
│   │   └── payload.go           # gera body JSON sintético a partir do JSON Schema
│   │
│   ├── httpclient/
│   │   └── client.go            # wrapper sobre net/http com headers e timeout
│   │
│   ├── pipeline/
│   │   ├── pipeline.go          # itera endpoints e executa cada Stage
│   │   └── stages/
│   │       ├── stages.go        # interface Stage + struct Context
│   │       └── fire_and_see.go  # único stage: dispara a requisição e captura resposta
│   │
│   └── reporter/
│       └── reporter.go          # formata e imprime resultados com cores ANSI
│
└── config.yml                   # configuração do alvo, auth profiles e params
```

---

## Componentes Detalhados

### `config` — Configuração
Lê `config.yml` via YAML e duas flags CLI:
- `--auth <perfil>` — qual perfil de autenticação usar (`admin`, `readonly`, etc.)
- `--path <prefixo>` — filtra apenas rotas que começam com esse prefixo

### `swagger.Extractor` — Extração de Endpoints
- Faz `GET {base_url}/v3/api-docs` sem autenticação
- Parseia o JSON OpenAPI 3.x e extrai para cada operação:
  - `Method`, `Path`, `PathParams`, `QueryParams`
  - `HasBody` + `BodySchema` (resolve `$ref` para `components/schemas`)

### `auth.Manager` — Autenticação
- Suporta dois mecanismos por perfil:
  - **CPF login** — faz POST no endpoint de login configurado, extrai `token` e `type` do JSON de resposta e monta o header `Authorization: <type> <token>`
  - **Headers estáticos** — injeta headers arbitrários configurados no perfil
- Perfil vazio = sem autenticação (útil para testar endpoints sem auth)

### `param.Resolver` — Resolução de Path Params
Substitui placeholders `{nome}` na URL pelos valores definidos em `params` no `config.yml`.

```yaml
params:
  id: 1
  userId: 42
```
`GET /users/{userId}/orders/{id}` → `GET /users/42/orders/1`

### `param.PayloadFactory` — Geração de Body Sintético
Dado um JSON Schema, constrói recursivamente um payload com valores placeholder:
- `string` → `"string"`, `integer` → `1`, `number` → `1.0`, `boolean` → `true`
- `object` → percorre `properties` recursivamente
- `array` → gera array com um elemento

### `httpclient.Client` — HTTP Client
Wrapper sobre `net/http` que injeta os headers de autenticação em todas as requisições, mede tempo de resposta (`ElapsedMS`) e retorna body + status + Content-Type.

### `pipeline.Pipeline` — Orquestrador
Itera sobre todos os endpoints extraídos, aplica o filtro `--path` e executa cada `Stage` habilitado, passando o resultado para o `Reporter`.

### `stages.FireAndSee` — Stage de Varredura
Único stage implementado. Estratégia *fire-and-forget com observação*:
1. Resolve a URL final com os params
2. Gera o body sintético
3. Dispara a requisição
4. Retorna o resultado bruto para o reporter

### `reporter.Reporter` — Saída Formatada
Imprime por endpoint:
- Método HTTP colorido (`GET`=azul, `POST`=verde, `DELETE`=vermelho…)
- Status code com cor (2xx=verde, 4xx=amarelo, 5xx=vermelho)
- Tempo de resposta em ms
- **Classificação de proteção:**
  - `PROTEGIDO` (verde) → 401 ou 403
  - `NÃO PROTEGIDO` (vermelho) → qualquer outro status < 500
  - `INDEFINIDO` (amarelo) → 5xx
- Preview do body (JSON pretty-print, truncado em 1500 chars)

---

## Configuração (`config.yml`)

```yaml
base_url: "http://localhost:8080"

swagger:
  path: "/v3/api-docs"           # caminho do spec OpenAPI

auth:
  login:
    method: POST
    endpoint: "/auth/login"
    token_path: "token"          # campo do JSON de resposta com o token
    token_type_path: "type"      # campo com o tipo (Bearer, etc.)
  profiles:
    admin:
      cpf: "00000000000"         # faz login automaticamente
    readonly:
      cpf: "11111111111"

params:
  id: 1                          # valores para path params
  userId: 42
```

---

## Dependências

| Dep | Uso |
|-----|-----|
| `gopkg.in/yaml.v3` | parse do `config.yml` |
| stdlib `net/http` | todas as chamadas HTTP |
| stdlib `encoding/json` | parse do Swagger e corpos |

---

## O que está implementado vs. planejado

| Funcionalidade | Status |
|---|---|
| Extração de endpoints do OpenAPI 3.x | ✅ Implementado |
| Autenticação via login CPF | ✅ Implementado |
| Headers estáticos por perfil | ✅ Implementado |
| Resolução de path params | ✅ Implementado |
| Geração de body sintético | ✅ Implementado |
| Stage `FireAndSee` (disparo + observação) | ✅ Implementado |
| Filtro de rota (`--path`) | ✅ Implementado |
| Output colorido com classificação de proteção | ✅ Implementado |
| Múltiplos stages (ex: fuzzing, injection) | ⬜ Interface pronta, sem implementação |
| Query params populados automaticamente | ⬜ Extraídos mas não usados no request |
| Relatório em arquivo (JSON/HTML) | ⬜ Não implementado |
| Resolução de `$ref` aninhados no schema | ⬜ Parcial (só 1 nível) |
