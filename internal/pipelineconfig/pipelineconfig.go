package pipelineconfig

import (
	"fmt"
	"os"

	"gopkg.in/yaml.v3"
)

type XSSConfig struct {
	Enabled    bool     `yaml:"enabled"`
	SkipParams []string `yaml:"skip_params"`
}

type Modules struct {
	XSS XSSConfig `yaml:"xss"`
}

type PipelineConfig struct {
	Modules Modules `yaml:"modules"`
}

func Load(path string) (*PipelineConfig, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("pipelineconfig: não encontrei %s: %w", path, err)
	}
	var cfg PipelineConfig
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("pipelineconfig: erro ao parsear yaml: %w", err)
	}
	return &cfg, nil
}
