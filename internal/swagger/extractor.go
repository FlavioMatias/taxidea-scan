package swagger

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"taxidea/internal/config"
)

type Endpoint struct {
	Method      string
	Path        string
	PathParams  []string
	QueryParams []string
	HasBody     bool
	BodySchema  map[string]any
}

type Extractor struct {
	cfg *config.Config
}

func New(cfg *config.Config) *Extractor {
	return &Extractor{cfg: cfg}
}

func (e *Extractor) Extract() ([]Endpoint, error) {
	url := e.cfg.BaseURL + e.cfg.Swagger.Path

	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Get(url)
	if err != nil {
		return nil, fmt.Errorf("swagger: falha ao buscar %s: %w", url, err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("swagger: falha ao ler resposta: %w", err)
	}

	var doc map[string]any
	if err := json.Unmarshal(body, &doc); err != nil {
		return nil, fmt.Errorf("swagger: json inválido: %w", err)
	}

	return extractEndpoints(doc), nil
}

func extractEndpoints(doc map[string]any) []Endpoint {
	paths, _ := doc["paths"].(map[string]any)

	var endpoints []Endpoint
	for path, methodsRaw := range paths {
		methods, _ := methodsRaw.(map[string]any)
		for method, metaRaw := range methods {
			meta, _ := metaRaw.(map[string]any)
			endpoints = append(endpoints, parseEndpoint(method, path, meta, doc))
		}
	}
	return endpoints
}

func parseEndpoint(method, path string, meta map[string]any, doc map[string]any) Endpoint {
	ep := Endpoint{
		Method: toUpper(method),
		Path:   path,
	}

	params, _ := meta["parameters"].([]any)
	for _, pRaw := range params {
		p, _ := pRaw.(map[string]any)
		name, _ := p["name"].(string)
		switch p["in"] {
		case "path":
			ep.PathParams = append(ep.PathParams, name)
		case "query":
			ep.QueryParams = append(ep.QueryParams, name)
		}
	}

	if rb, ok := meta["requestBody"].(map[string]any); ok {
		ep.HasBody = true
		ep.BodySchema = extractBodySchema(rb, doc)
	}

	return ep
}

func extractBodySchema(rb map[string]any, doc map[string]any) map[string]any {
	content, _ := rb["content"].(map[string]any)
	appJSON, _ := content["application/json"].(map[string]any)
	schema, _ := appJSON["schema"].(map[string]any)
	return resolveRef(schema, doc)
}

func resolveRef(schema map[string]any, doc map[string]any) map[string]any {
	ref, ok := schema["$ref"].(string)
	if !ok {
		return schema
	}

	// ex: "#/components/schemas/LoginRequest"
	components, _ := doc["components"].(map[string]any)
	schemas, _ := components["schemas"].(map[string]any)

	// pega só o nome depois da última "/"
	name := ref
	for i := len(ref) - 1; i >= 0; i-- {
		if ref[i] == '/' {
			name = ref[i+1:]
			break
		}
	}

	resolved, _ := schemas[name].(map[string]any)
	return resolved
}

func toUpper(s string) string {
	b := []byte(s)
	for i, c := range b {
		if c >= 'a' && c <= 'z' {
			b[i] = c - 32
		}
	}
	return string(b)
}