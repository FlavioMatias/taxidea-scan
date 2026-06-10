# Taxidea — Plano de Implementação: Refatoração + Módulo XSS

## Contexto

Este documento serve como base para implementação via Claude Code.
Descreve o estado atual, o que muda, o que permanece, e o roteiro detalhado
até o primeiro módulo de segurança funcional: **XSS via Dalfox**.

---

## O que já temos (estado atual)

### Estrutura de pacotes

```
taxidea-scan/
├── cmd/
│   └── main.go
├── internal/
│   ├── config/        config.go        — lê config.yml + flags CLI
│   ├── auth/          manager.go       — login CPF ou headers estáticos → token
│   ├── swagger/       extractor.go     — baixa e parseia OpenAPI 3.x → []Endpoint
│   ├── param/         resolver.go      — substitui {id}, {userId} na URL
│   │                  payload.go       — gera body JSON sintético do schema
│   ├── httpclient/    client.go        — wrapper net/http com headers e timeout
│   ├── pipeline/      pipeline.go      — itera endpoints, executa Stages
│   │   └── stages/    stages.go        — interface Stage + struct Context
│   │                  fire_and_see.go  — stage único: dispara request, observa resposta
│   └── reporter/      reporter.go      — output colorido ANSI no terminal
└── config.yml
```

### O que está funcionando

- Extração de endpoints do OpenAPI 3.x ✅
- Autenticação via login com CPF (POST → extrai token) ✅
- Headers estáticos por perfil ✅
- Resolução de path params (`{id}` → valor do config) ✅
- Geração de body JSON sintético a partir do schema ✅
- Stage `FireAndSee`: dispara request, imprime status + tempo + classificação ✅
- Filtro de rota via `--path` ✅
- Output colorido com classificação PROTEGIDO / NÃO PROTEGIDO / INDEFINIDO ✅

### O que está incompleto

- Query params: extraídos do Swagger mas **não enviados** na request ⬜
- Múltiplos stages: interface pronta, mas só `FireAndSee` implementado ⬜
- Resolução de `$ref` aninhados: só 1 nível ⬜
- Relatório em arquivo: não implementado ⬜

---

## O que muda nesta fase

### Novo fluxo de execução

```
taxidea --sync          (separado, roda uma vez)
    └── lê OpenAPI → gera/atualiza payloads.yml

taxidea --run           (fluxo principal)
    ├── config.Load     → lê config.yml + pipeline.yml
    ├── auth.Manager    → autentica todos os usuários configurados
    │                     guarda tokens em memória: map[string][]string
    │                     (label → headers prontos)
    └── pipeline.Run
            └── para cada módulo habilitado no pipeline.yml:
                  └── XSSScanner.Run(endpoints, headers)
                            └── para cada endpoint elegível:
                                  └── dalfox → []Finding → reporter
```

### Novos arquivos de configuração

Além do `config.yml` existente, passam a existir dois novos arquivos
em `~/.taxidea/projects/<project>/`:

**`payloads.yml`** — gerado pelo `--sync`, editável manualmente:
```yaml
endpoints:
  - method: GET
    path: /search
    params:
      - name: q
        type: string
        in: query
      - name: page
        type: integer
        in: query
    headers: {}          # headers específicos deste endpoint (herda os globais)
    run_as: [admin]      # quais usuários rodar neste endpoint
```

**`pipeline.yml`** — configuração dos módulos de segurança:
```yaml
modules:
  xss:
    enabled: true
    skip_params:         # parâmetros a ignorar globalmente
      - page
      - limit
      - sort
```

---

## Nova estrutura de pacotes (após refatoração)

```
taxidea/
├── cmd/
│   └── main.go                      — entrypoint: parse de flags, monta dependências
│
├── internal/
│   ├── config/
│   │   └── config.go                — (existente) lê config.yml
│   │
│   ├── payloads/
│   │   └── payloads.go              — NOVO: lê payloads.yml → []EndpointDef
│   │
│   ├── pipelineconfig/
│   │   └── pipelineconfig.go        — NOVO: lê pipeline.yml → PipelineConfig
│   │
│   ├── auth/
│   │   └── manager.go               — (existente, leve ajuste)
│   │                                  passa a retornar map[string][]string
│   │                                  (label → []string de headers prontos)
│   │
│   ├── swagger/
│   │   └── extractor.go             — (existente) sem mudanças nesta fase
│   │
│   ├── param/
│   │   ├── resolver.go              — (existente) sem mudanças nesta fase
│   │   └── payload.go               — (existente) sem mudanças nesta fase
│   │
│   ├── httpclient/
│   │   └── client.go                — (existente) sem mudanças nesta fase
│   │
│   ├── pipeline/
│   │   ├── pipeline.go              — (refatorar) orquestra módulos de segurança
│   │   └── stages/                  — (manter) FireAndSee continua existindo
│   │       ├── stages.go
│   │       └── fire_and_see.go
│   │
│   ├── arsenal/
│   │   └── xss/
│   │       └── xss.go               — NOVO: adapter Taxidea ↔ Dalfox
│   │
│   └── reporter/
│       └── reporter.go              — (existente, expandir) adiciona findings de segurança
│
└── config.yml
```

---

## Roteiro de Implementação

### Etapa 1 — Novos modelos de configuração

**`internal/payloads/payloads.go`**

Responsabilidade: ler e representar o `payloads.yml`.

```go
package payloads

type Param struct {
    Name string `yaml:"name"`
    Type string `yaml:"type"` // string, integer, boolean, number, object, array
    In   string `yaml:"in"`   // query, path, body, header
}

type EndpointDef struct {
    Method  string            `yaml:"method"`
    Path    string            `yaml:"path"`
    Params  []Param           `yaml:"params"`
    Headers map[string]string `yaml:"headers"` // headers específicos deste endpoint
    RunAs   []string          `yaml:"run_as"`  // labels de usuários
}

type Payloads struct {
    Endpoints []EndpointDef `yaml:"endpoints"`
}

func Load(path string) (*Payloads, error)
```

**`internal/pipelineconfig/pipelineconfig.go`**

Responsabilidade: ler e representar o `pipeline.yml`.

```go
package pipelineconfig

type XSSConfig struct {
    Enabled     bool     `yaml:"enabled"`
    SkipParams  []string `yaml:"skip_params"`
}

type PipelineConfig struct {
    Modules struct {
        XSS XSSConfig `yaml:"xss"`
    } `yaml:"modules"`
}

func Load(path string) (*PipelineConfig, error)
```

> ✅ Verificar: `go build ./...` compila sem erros antes de avançar.

---

### Etapa 2 — Ajuste no auth.Manager

O `auth.Manager` atual provavelmente retorna um único header de autenticação.
Precisa ser ajustado para suportar **múltiplos usuários** e retornar um mapa.

**Assinatura atual (provável):**
```go
func (m *Manager) Authenticate(profile string) (string, error)
// retorna: "Authorization: Bearer eyJ..."
```

**Nova assinatura:**
```go
func (m *Manager) AuthenticateAll() (map[string][]string, error)
// retorna: map["admin"] → ["Authorization: Bearer eyJ...", ...]
//          map["readonly"] → ["Authorization: Bearer eyJ...", ...]
```

- Itera sobre todos os perfis definidos no `config.yml`
- Para cada perfil: faz login, monta os headers
- Guarda em `map[string][]string` (label → slice de headers no formato `"Key: Value"`)
- Esse mapa fica em memória durante toda a execução do `--run`

> ✅ Verificar: `go build ./...` compila sem erros antes de avançar.

---

### Etapa 3 — Módulo XSS (`internal/arsenal/xss/xss.go`)

Este é o coração desta fase. Responsabilidade única: **detectar XSS usando Dalfox como engine**.

#### 3.1 — Adicionar dependência

```bash
go get github.com/hahwul/dalfox/v2
```

#### 3.2 — Tipos internos do módulo

```go
package xss

// Target representa um endpoint preparado para scan
type Target struct {
    URL     string   // URL completa com base_url + path
    Method  string   // GET, POST, PUT, etc.
    Headers []string // headers prontos: ["Authorization: Bearer eyJ...", ...]
    Params  []Param  // parâmetros elegíveis para injeção
}

type Param struct {
    Name string
    Type string // só "string" e "unknown" são elegíveis para XSS
    In   string // "query", "path", "body"
}

// Finding representa uma vulnerabilidade XSS confirmada
type Finding struct {
    URL       string // URL completa onde foi encontrado
    Method    string
    Parameter string // qual parâmetro foi vulnerável
    Payload   string // payload que confirmou o XSS
    Type      string // "reflected", "stored", "dom"
}
```

#### 3.3 — Lógica de elegibilidade de parâmetros

Antes de chamar o Dalfox, o módulo filtra quais parâmetros fazem sentido testar:

```
Elegível para XSS:
  ✅ type = "string"
  ✅ type = "unknown" (Swagger não especificou)
  ✅ in = "query" ou "path"

Não elegível:
  ❌ type = "integer"
  ❌ type = "boolean"
  ❌ type = "number"
  ❌ type = "uuid" (se o Swagger etiquetar assim)
  ❌ parâmetros na lista skip_params do pipeline.yml
```

#### 3.4 — Montagem de targets por parâmetro

Para cada parâmetro elegível, monta uma URL com o FUZZ naquele parâmetro
e valores neutros nos demais:

```
Endpoint: GET /search?q=string&page=integer&active=boolean

Parâmetros elegíveis: apenas "q" (string)

Target gerado:
  URL: https://api.exemplo.com/search?q=FUZZ&page=1&active=true
```

O Dalfox vai substituir `FUZZ` pelos seus payloads internamente.
Os outros parâmetros recebem valores sintéticos (mesmo do `param.PayloadFactory`).

#### 3.5 — Chamada ao Dalfox

```go
import dalfox "github.com/hahwul/dalfox/v2/lib"

func scanTarget(t Target) ([]Finding, error) {
    opts := dalfox.Options{
        Header:  t.Headers,
        Method:  t.Method,
        Silence: true,   // sem output do Dalfox no terminal
    }

    result, err := dalfox.NewScan(dalfox.Target{
        URL:     t.URL,
        Method:  t.Method,
        Options: opts,
    })
    if err != nil {
        return nil, err
    }

    if !result.IsFound() {
        return nil, nil
    }

    var findings []Finding
    for _, poc := range result.PoCs {
        findings = append(findings, Finding{
            URL:     t.URL,
            Method:  t.Method,
            Payload: poc.InjectType,
            Type:    poc.Type,
        })
    }
    return findings, nil
}
```

#### 3.6 — Função pública do módulo

```go
// Scan é a única função pública do módulo.
// Recebe targets já montados e headers prontos, devolve findings.
func Scan(targets []Target, skipParams []string) ([]Finding, error)
```

O módulo não conhece `config.yml`, não conhece `payloads.yml`,
não conhece auth. Só recebe o que precisa e devolve o que encontrou.

> ✅ Verificar: `go build ./...` compila sem erros antes de avançar.

---

### Etapa 4 — Orquestrador do pipeline

**`internal/pipeline/pipeline.go`** — refatorar para o novo modelo.

O pipeline agora:

1. Recebe `[]EndpointDef` (do `payloads.yml`)
2. Recebe `map[string][]string` (tokens do auth)
3. Recebe `PipelineConfig` (do `pipeline.yml`)
4. Para cada módulo habilitado, monta os targets e chama o módulo

```go
func Run(
    baseURL    string,
    endpoints  []payloads.EndpointDef,
    tokens     map[string][]string,
    pipeConf   *pipelineconfig.PipelineConfig,
    rep        *reporter.Reporter,
) error {
    if pipeConf.Modules.XSS.Enabled {
        targets := buildXSSTargets(baseURL, endpoints, tokens, pipeConf.Modules.XSS)
        findings, err := xss.Scan(targets, pipeConf.Modules.XSS.SkipParams)
        if err != nil {
            return err
        }
        rep.PrintXSSFindings(findings)
    }
    // futuramente: sqli, cmdi, etc.
    return nil
}
```

**`buildXSSTargets`** (função interna do pipeline):

- Itera sobre `[]EndpointDef`
- Para cada endpoint, itera sobre os usuários em `run_as`
- Busca os headers do usuário no mapa de tokens
- Monta `xss.Target` com URL completa, headers, e params filtrados

> ✅ Verificar: `go build ./...` compila sem erros antes de avançar.

---

### Etapa 5 — Reporter: saída dos findings

**`internal/reporter/reporter.go`** — adicionar método para findings XSS.

```
[XSS] GET /search?q=FUZZ
      ├── Parâmetro: q
      ├── Payload:   <svg/onload=alert(1)>
      ├── Tipo:      reflected
      └── ⚠  VULNERÁVEL
```

Cores:
- Label `[XSS]` → roxo/magenta
- `VULNERÁVEL` → vermelho bold
- `SEGURO` → verde (quando nenhum finding)

> ✅ Verificar: `go build ./...` compila sem erros antes de avançar.

---

### Etapa 6 — Entrypoint (`cmd/main.go`)

Ajustar o `main.go` para o novo fluxo do `--run`:

```go
// flag --run
cfg    := config.Load(...)
pays   := payloads.Load("payloads.yml")
pipe   := pipelineconfig.Load("pipeline.yml")
tokens := auth.Manager.AuthenticateAll()
rep    := reporter.New()
pipeline.Run(cfg.BaseURL, pays.Endpoints, tokens, pipe, rep)
```

O `--sync` continua como subcomando separado e não muda nesta fase.

> ✅ Verificar final: `go build ./...` compila. Rodar contra ambiente de teste.

---

## Ordem de implementação (resumo)

```
1. payloads.go          — modelo + Load()
2. pipelineconfig.go    — modelo + Load()
3. auth.Manager         — ajuste para AuthenticateAll()
4. arsenal/xss/xss.go   — go get dalfox + Scan()
5. pipeline.go          — refatorar orquestrador
6. reporter.go          — PrintXSSFindings()
7. main.go              — conectar tudo no --run
```

A cada etapa: `go build ./...` antes de avançar.
Nunca pular etapa com build quebrado.

---

## O que fica fora do escopo desta fase

- Body params (POST/PUT com JSON body) — XSS em body é etapa futura
- SQLi, CMDi, SSRF, JWT — módulos seguintes
- Relatório em arquivo (JSON/HTML) — etapa futura
- TUI interativa — etapa futura
- `taxidea edit config` — etapa futura

---

## Dependências após esta fase

| Dependência | Uso |
|---|---|
| `gopkg.in/yaml.v3` | parse de todos os YAMLs |
| `github.com/hahwul/dalfox/v2` | engine XSS |
| stdlib `net/http` | todas as chamadas HTTP |
| stdlib `encoding/json` | parse do Swagger e corpos |

---

## Notas para o Claude Code

- Todo novo pacote começa com os **tipos e interfaces**, depois a implementação.
- Nunca importar um pacote sem antes definir o que ele precisa receber e retornar.
- O módulo `arsenal/xss` **não importa nada de dentro do Taxidea** exceto seus próprios tipos. Zero acoplamento com config, auth ou pipeline.
- O pipeline é o único lugar que conhece todos os pacotes e os conecta.
- Manter `FireAndSee` funcionando — não remover, só conviver com o novo pipeline.