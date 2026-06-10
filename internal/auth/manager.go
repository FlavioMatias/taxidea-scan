package auth

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"taxidea/internal/config"
)

type Manager struct {
	cfg *config.Config
}

func New(cfg *config.Config) *Manager {
	return &Manager{cfg: cfg}
}

func (m *Manager) Headers(profileName string) (map[string]string, error) {
	profile, ok := m.cfg.Auth.Profiles[profileName]
	if !ok && profileName != "" {
		return nil, fmt.Errorf("auth: perfil '%s' não encontrado no config.yml", profileName)
	}

	headers := map[string]string{}

	if profile.CPF != "" {
		token, tokenType, err := m.login(profileName, profile)
		if err != nil {
			return nil, err
		}
		headers["Authorization"] = fmt.Sprintf("%s %s", tokenType, token)
	}

	for k, v := range profile.Headers {
		headers[k] = v
	}

	return headers, nil
}

func (m *Manager) login(profileName string, profile config.Profile) (token, tokenType string, err error) {
	login := m.cfg.Auth.Login

	payload := map[string]string{
		"cpf":      profile.CPF,
		"password": "string",
	}

	body, _ := json.Marshal(payload)

	client := &http.Client{Timeout: 10 * time.Second}
	req, err := http.NewRequest(login.Method, m.cfg.BaseURL+login.Endpoint, bytes.NewReader(body))
	if err != nil {
		return "", "", fmt.Errorf("auth: erro ao criar request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := client.Do(req)
	if err != nil {
		return "", "", fmt.Errorf("auth: falha ao logar no perfil '%s': %w", profileName, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		return "", "", fmt.Errorf("auth: login retornou %d para o perfil '%s'", resp.StatusCode, profileName)
	}

	respBody, _ := io.ReadAll(resp.Body)
	var data map[string]any
	if err := json.Unmarshal(respBody, &data); err != nil {
		return "", "", fmt.Errorf("auth: resposta inválida do login: %w", err)
	}

	token, _ = data[login.TokenPath].(string)
	tokenType, _ = data[login.TokenTypePath].(string)
	if tokenType == "" {
		tokenType = "Bearer"
	}

	fmt.Printf("\n✅ Logado no perfil '%s' — %s %s...\n", profileName, tokenType, token[:min(20, len(token))])
	return token, tokenType, nil
}

// AuthenticateAll autentica todos os perfis do config e retorna
// map[label] → headers no formato "Key: Value" (compatível com dalfox).
func (m *Manager) AuthenticateAll() (map[string][]string, error) {
	result := map[string][]string{}
	for label := range m.cfg.Auth.Profiles {
		headers, err := m.Headers(label)
		if err != nil {
			return nil, fmt.Errorf("auth: falha ao autenticar perfil '%s': %w", label, err)
		}
		var flat []string
		for k, v := range headers {
			flat = append(flat, fmt.Sprintf("%s: %s", k, v))
		}
		result[label] = flat
	}
	return result, nil
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}