package httpclient

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

type Response struct {
	StatusCode  int
	Body        []byte
	Headers     http.Header
	ElapsedMS   float64
	ContentType string
}

type Client struct {
	baseURL string
	headers map[string]string
	http    *http.Client
}

func New(baseURL string, headers map[string]string) *Client {
	return &Client{
		baseURL: baseURL,
		headers: headers,
		http:    &http.Client{Timeout: 30 * time.Second},
	}
}

func (c *Client) Do(method, path string, body any) (*Response, error) {
	var bodyReader io.Reader

	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			return nil, fmt.Errorf("httpclient: falha ao serializar body: %w", err)
		}
		bodyReader = bytes.NewReader(b)
	}

	req, err := http.NewRequest(method, c.baseURL+path, bodyReader)
	if err != nil {
		return nil, fmt.Errorf("httpclient: falha ao criar request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")
	for k, v := range c.headers {
		req.Header.Set(k, v)
	}

	start := time.Now()
	resp, err := c.http.Do(req)
	elapsed := float64(time.Since(start).Milliseconds())

	if err != nil {
		return nil, fmt.Errorf("httpclient: falha na requisição %s %s: %w", method, path, err)
	}
	defer resp.Body.Close()

	respBody, _ := io.ReadAll(resp.Body)

	return &Response{
		StatusCode:  resp.StatusCode,
		Body:        respBody,
		Headers:     resp.Header,
		ElapsedMS:   elapsed,
		ContentType: resp.Header.Get("Content-Type"),
	}, nil
}