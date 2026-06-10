package xss

import (
	"strings"

	dalfox "github.com/hahwul/dalfox/v2/lib"
)

// Target representa um endpoint preparado para scan XSS.
type Target struct {
	BaseURL string   // ex: "http://localhost:8080"
	Path    string   // ex: "/search" ou "/users/{userId}"
	Method  string
	Headers []string // formato "Key: Value", compatível com dalfox
	Params  []Param
}

// Param descreve um parâmetro do endpoint.
type Param struct {
	Name string
	Type string // string, integer, boolean, number
	In   string // query, path
}

// Finding representa uma vulnerabilidade XSS confirmada pelo dalfox.
type Finding struct {
	URL       string
	Method    string
	Parameter string
	Payload   string
	InjectType string
	Type      string // tipo do PoC (R=reflected, S=stored, D=dom)
}

// Scan recebe targets já montados pelo pipeline e retorna todos os findings.
// Nenhuma importação interna do taxidea — zero acoplamento.
func Scan(targets []Target, skipParams []string) ([]Finding, error) {
	skip := make(map[string]bool, len(skipParams))
	for _, p := range skipParams {
		skip[p] = true
	}

	var allFindings []Finding
	for _, t := range targets {
		findings, err := scanTarget(t, skip)
		if err != nil {
			return allFindings, err
		}
		allFindings = append(allFindings, findings...)
	}
	return allFindings, nil
}

func scanTarget(t Target, skipParams map[string]bool) ([]Finding, error) {
	eligible := filterEligible(t.Params, skipParams)
	if len(eligible) == 0 {
		return nil, nil
	}

	var findings []Finding
	for _, param := range eligible {
		url := buildFuzzURL(t.BaseURL, t.Path, t.Params, param.Name)

		opts := dalfox.Options{
			Header:  t.Headers,
			Method:  t.Method,
			Silence: true,
		}

		result, err := dalfox.NewScan(dalfox.Target{
			URL:     url,
			Method:  t.Method,
			Options: opts,
		})
		if err != nil {
			continue
		}

		for _, poc := range result.PoCs {
			findings = append(findings, Finding{
				URL:        url,
				Method:     t.Method,
				Parameter:  poc.Param,
				Payload:    poc.Payload,
				InjectType: poc.InjectType,
				Type:       poc.Type,
			})
		}
	}
	return findings, nil
}

// filterEligible mantém apenas parâmetros elegíveis para teste de XSS.
// Elegíveis: type string/unknown, in query ou path.
func filterEligible(params []Param, skipParams map[string]bool) []Param {
	var eligible []Param
	for _, p := range params {
		if skipParams[p.Name] {
			continue
		}
		if p.In != "query" && p.In != "path" {
			continue
		}
		if p.Type == "integer" || p.Type == "boolean" || p.Type == "number" {
			continue
		}
		eligible = append(eligible, p)
	}
	return eligible
}

// buildFuzzURL monta a URL com FUZZ no parâmetro alvo e valores sintéticos nos demais.
func buildFuzzURL(baseURL, path string, params []Param, fuzzParam string) string {
	// resolve path params
	resolvedPath := path
	var queryParts []string

	for _, p := range params {
		placeholder := "{" + p.Name + "}"
		switch p.In {
		case "path":
			if p.Name == fuzzParam {
				resolvedPath = strings.ReplaceAll(resolvedPath, placeholder, "FUZZ")
			} else {
				resolvedPath = strings.ReplaceAll(resolvedPath, placeholder, syntheticValue(p.Type))
			}
		case "query":
			if p.Name == fuzzParam {
				queryParts = append(queryParts, p.Name+"=FUZZ")
			} else {
				queryParts = append(queryParts, p.Name+"="+syntheticValue(p.Type))
			}
		}
	}

	url := baseURL + resolvedPath
	if len(queryParts) > 0 {
		url += "?" + strings.Join(queryParts, "&")
	}
	return url
}

func syntheticValue(paramType string) string {
	switch paramType {
	case "integer", "number":
		return "1"
	case "boolean":
		return "true"
	default:
		return "string"
	}
}
