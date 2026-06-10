package config

import (
	"flag"
	"log"
	"os"

	"gopkg.in/yaml.v3"
)

type Config struct {
	BaseURL string         `yaml:"base_url"`
	Swagger SwaggerConfig  `yaml:"swagger"`
	Auth    AuthConfig     `yaml:"auth"`
	Params  map[string]any `yaml:"params"`

	// flags CLI (não vêm do yaml)
	Profile string
	Path    string
}

type SwaggerConfig struct {
	Path string `yaml:"path"`
}

type AuthConfig struct {
	Login    LoginConfig        `yaml:"login"`
	Profiles map[string]Profile `yaml:"profiles"`
}

type LoginConfig struct {
	Method        string `yaml:"method"`
	Endpoint      string `yaml:"endpoint"`
	TokenPath     string `yaml:"token_path"`
	TokenTypePath string `yaml:"token_type_path"`
}

type Profile struct {
	CPF     string            `yaml:"cpf"`
	Headers map[string]string `yaml:"headers"`
}

func Load() *Config {
	profileFlag := flag.String("auth", "", "perfil de autenticação")
	pathFlag    := flag.String("path", "", "filtro de rota")
	flag.Parse()

	data, err := os.ReadFile("config.yml")
	if err != nil {
		log.Fatalf("config: não encontrei config.yml: %v", err)
	}

	var cfg Config
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		log.Fatalf("config: erro ao parsear yaml: %v", err)
	}

	cfg.Profile = *profileFlag
	cfg.Path    = *pathFlag

	if cfg.Swagger.Path == "" {
		cfg.Swagger.Path = "/v3/api-docs"
	}

	return &cfg
}