package cmd

import (
	"flag"
	"fmt"
	"log"
	"os"

	"taxidea/internal/auth"
	"taxidea/internal/config"
	"taxidea/internal/httpclient"
	"taxidea/internal/param"
	"taxidea/internal/payloads"
	"taxidea/internal/pipeline"
	"taxidea/internal/pipeline/stages"
	"taxidea/internal/pipelineconfig"
	"taxidea/internal/reporter"
	"taxidea/internal/swagger"
)

func main() {
	syncMode := flag.Bool("sync", false, "extrai endpoints do swagger e gera payloads.yml")
	runMode  := flag.Bool("run", false, "executa os módulos de segurança configurados")
	authFlag := flag.String("auth", "", "perfil de autenticação (usado no modo legado)")
	pathFlag := flag.String("path", "", "filtro de rota")
	flag.Parse()

	switch {
	case *syncMode:
		runSync()
	case *runMode:
		runScan()
	default:
		runLegacy(*authFlag, *pathFlag)
	}
}

// runSync lê o OpenAPI e gera payloads.yml na raiz do projeto.
func runSync() {
	cfg := config.Load()

	fmt.Println("Buscando spec OpenAPI em", cfg.BaseURL+cfg.Swagger.Path)
	extractor := swagger.New(cfg)
	endpoints, err := extractor.Extract()
	if err != nil {
		log.Fatalf("sync: erro ao extrair swagger: %v", err)
	}

	profiles := profileNames(cfg)

	var defs []payloads.EndpointDef
	for _, ep := range endpoints {
		var params []payloads.Param
		for _, name := range ep.PathParams {
			params = append(params, payloads.Param{Name: name, Type: "string", In: "path"})
		}
		for _, name := range ep.QueryParams {
			params = append(params, payloads.Param{Name: name, Type: "string", In: "query"})
		}
		defs = append(defs, payloads.EndpointDef{
			Method:  ep.Method,
			Path:    ep.Path,
			Params:  params,
			Headers: map[string]string{},
			RunAs:   profiles,
		})
	}

	p := &payloads.Payloads{Endpoints: defs}
	if err := payloads.Save("payloads.yml", p); err != nil {
		log.Fatalf("sync: %v", err)
	}

	fmt.Printf("✅ payloads.yml gerado com %d endpoints\n", len(defs))

	if _, err := os.Stat("pipeline.yml"); os.IsNotExist(err) {
		writePipelineDefault()
		fmt.Println("✅ pipeline.yml criado com configuração padrão")
	}
}

// runScan carrega payloads.yml e pipeline.yml, autentica todos os perfis e dispara o scan.
func runScan() {
	cfg := config.Load()

	pays, err := payloads.Load("payloads.yml")
	if err != nil {
		log.Fatalf("run: %v\nDica: rode --sync primeiro para gerar payloads.yml", err)
	}

	pipeConf, err := pipelineconfig.Load("pipeline.yml")
	if err != nil {
		log.Fatalf("run: %v\nDica: rode --sync primeiro para gerar pipeline.yml", err)
	}

	authManager := auth.New(cfg)
	tokens, err := authManager.AuthenticateAll()
	if err != nil {
		log.Fatalf("run: %v", err)
	}

	rep := reporter.New()
	if err := pipeline.Run(cfg.BaseURL, pays.Endpoints, tokens, pipeConf, rep); err != nil {
		log.Fatalf("run: %v", err)
	}
}

// runLegacy mantém o comportamento original do FireAndSee.
func runLegacy(profileName, pathFilter string) {
	cfg := config.Load()

	extractor := swagger.New(cfg)
	endpoints, err := extractor.Extract()
	if err != nil {
		log.Fatalf("erro ao extrair swagger: %v", err)
	}

	authManager := auth.New(cfg)
	headers, err := authManager.Headers(profileName)
	if err != nil {
		log.Fatalf("erro de autenticação: %v", err)
	}

	client   := httpclient.New(cfg.BaseURL, headers)
	rep      := reporter.New()
	resolver := param.NewResolver(cfg.Params)
	factory  := param.NewPayloadFactory(nil)

	stageList := []stages.Stage{
		stages.NewFireAndSee(resolver, factory),
	}

	pipeline.New(endpoints, stageList, client, rep, pathFilter).Run()
}

func profileNames(cfg *config.Config) []string {
	names := make([]string, 0, len(cfg.Auth.Profiles))
	for k := range cfg.Auth.Profiles {
		names = append(names, k)
	}
	return names
}

func writePipelineDefault() {
	content := `modules:
  xss:
    enabled: true
    skip_params:
      - page
      - limit
      - sort
`
	if err := os.WriteFile("pipeline.yml", []byte(content), 0644); err != nil {
		log.Fatalf("sync: erro ao criar pipeline.yml: %v", err)
	}
}
