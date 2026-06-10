package payloads

import (
	"fmt"
	"os"

	"gopkg.in/yaml.v3"
)

type Param struct {
	Name string `yaml:"name"`
	Type string `yaml:"type"` // string, integer, boolean, number
	In   string `yaml:"in"`   // query, path, header
}

type EndpointDef struct {
	Method  string            `yaml:"method"`
	Path    string            `yaml:"path"`
	Params  []Param           `yaml:"params"`
	Headers map[string]string `yaml:"headers"`
	RunAs   []string          `yaml:"run_as"`
}

type Payloads struct {
	Endpoints []EndpointDef `yaml:"endpoints"`
}

func Load(path string) (*Payloads, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("payloads: não encontrei %s: %w", path, err)
	}
	var p Payloads
	if err := yaml.Unmarshal(data, &p); err != nil {
		return nil, fmt.Errorf("payloads: erro ao parsear yaml: %w", err)
	}
	return &p, nil
}

func Save(path string, p *Payloads) error {
	data, err := yaml.Marshal(p)
	if err != nil {
		return fmt.Errorf("payloads: erro ao serializar: %w", err)
	}
	if err := os.WriteFile(path, data, 0644); err != nil {
		return fmt.Errorf("payloads: erro ao salvar %s: %w", path, err)
	}
	return nil
}
