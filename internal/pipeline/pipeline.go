package pipeline

import (
	"fmt"
	"strings"

	"taxidea/internal/arsenal/xss"
	"taxidea/internal/httpclient"
	"taxidea/internal/payloads"
	"taxidea/internal/pipeline/stages"
	"taxidea/internal/pipelineconfig"
	"taxidea/internal/reporter"
	"taxidea/internal/swagger"
)

type Pipeline struct {
	endpoints []swagger.Endpoint
	stages    []stages.Stage
	ctx       *stages.Context
	reporter  *reporter.Reporter
	pathFilter string
}

func New(
	endpoints []swagger.Endpoint,
	stageList []stages.Stage,
	client *httpclient.Client,
	rep *reporter.Reporter,
	pathFilter string,
) *Pipeline {
	return &Pipeline{
		endpoints:  endpoints,
		stages:     stageList,
		ctx:        &stages.Context{Client: client, Reporter: rep},
		reporter:   rep,
		pathFilter: pathFilter,
	}
}

func (p *Pipeline) Run() {
	for _, ep := range p.endpoints {
		if p.pathFilter != "" && !strings.HasPrefix(ep.Path, p.pathFilter) {
			continue
		}

		for _, stage := range p.stages {
			if !stage.Enabled() {
				continue
			}
			result := stage.Run(ep, p.ctx)
			p.reporter.Print(result)
		}
	}
}

// Run executa os módulos de segurança configurados no pipeline.yml.
// É o novo ponto de entrada para varreduras com autenticação múltipla.
func Run(
	baseURL string,
	endpoints []payloads.EndpointDef,
	tokens map[string][]string,
	pipeConf *pipelineconfig.PipelineConfig,
	rep *reporter.Reporter,
) error {
	if pipeConf.Modules.XSS.Enabled {
		targets := buildXSSTargets(baseURL, endpoints, tokens)
		findings, err := xss.Scan(targets, pipeConf.Modules.XSS.SkipParams)
		if err != nil {
			return fmt.Errorf("pipeline: erro no scan XSS: %w", err)
		}
		rep.PrintXSSFindings(findings)
	}
	return nil
}

func buildXSSTargets(
	baseURL string,
	endpoints []payloads.EndpointDef,
	tokens map[string][]string,
) []xss.Target {
	var targets []xss.Target
	for _, ep := range endpoints {
		var params []xss.Param
		for _, p := range ep.Params {
			params = append(params, xss.Param{
				Name: p.Name,
				Type: p.Type,
				In:   p.In,
			})
		}

		for _, label := range ep.RunAs {
			headers, ok := tokens[label]
			if !ok {
				continue
			}

			// merge headers globais do perfil + headers específicos do endpoint
			allHeaders := make([]string, len(headers))
			copy(allHeaders, headers)
			for k, v := range ep.Headers {
				allHeaders = append(allHeaders, fmt.Sprintf("%s: %s", k, v))
			}

			targets = append(targets, xss.Target{
				BaseURL: baseURL,
				Path:    ep.Path,
				Method:  ep.Method,
				Headers: allHeaders,
				Params:  params,
			})
		}
	}
	return targets
}