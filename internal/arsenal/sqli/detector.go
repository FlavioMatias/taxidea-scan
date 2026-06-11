package sqli

import (
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

const sleepSeconds = 3

// Baseline holds two clean-request measurements used by all three detectors.
type Baseline struct {
	AvgLatencyMs int64
	Body         string
	BodyLen      int
	Status       int
	NoiseFloor   int // |len(req1) - len(req2)|: natural body variance
}

func baseline(method, rawURL string, p Param, headers map[string]string, client *http.Client) Baseline {
	do := func() (string, int, int64) {
		req, err := buildRequest(method, rawURL, p, p.Value, headers)
		if err != nil {
			return "", 0, 0
		}
		start := time.Now()
		resp, err := client.Do(req)
		elapsed := time.Since(start).Milliseconds()
		if err != nil {
			return "", 0, elapsed
		}
		defer resp.Body.Close()
		b, _ := io.ReadAll(resp.Body)
		return string(b), resp.StatusCode, elapsed
	}

	body1, status, lat1 := do()
	body2, _, lat2 := do()

	noise := len(body1) - len(body2)
	if noise < 0 {
		noise = -noise
	}

	return Baseline{
		AvgLatencyMs: (lat1 + lat2) / 2,
		Body:         body1,
		BodyLen:      len(body1),
		Status:       status,
		NoiseFloor:   noise,
	}
}

// buildRequest constructs an *http.Request with the payload injected into p.
func buildRequest(method, rawURL string, p Param, payload string, headers map[string]string) (*http.Request, error) {
	var finalURL string

	switch p.Location {
	case "query":
		u, err := url.Parse(rawURL)
		if err != nil {
			return nil, err
		}
		q := u.Query()
		q.Set(p.Name, payload)
		u.RawQuery = q.Encode()
		finalURL = u.String()

	case "path":
		finalURL = strings.ReplaceAll(rawURL, p.Value, url.PathEscape(payload))

	default:
		return nil, fmt.Errorf("sqli: location %q deferred (body not implemented)", p.Location)
	}

	req, err := http.NewRequest(method, finalURL, nil)
	if err != nil {
		return nil, err
	}
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	return req, nil
}

// doRequest executes a request and returns the lowercased body and status code.
func doRequest(req *http.Request, client *http.Client) (body string, status int) {
	resp, err := client.Do(req)
	if err != nil {
		return "", 0
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(resp.Body)
	return strings.ToLower(string(raw)), resp.StatusCode
}

// doTimedRequest executes a request and returns the lowercased body, status, and elapsed ms.
func doTimedRequest(req *http.Request, client *http.Client) (body string, status int, elapsedMs int64) {
	start := time.Now()
	resp, err := client.Do(req)
	elapsedMs = time.Since(start).Milliseconds()
	if err != nil {
		return "", 0, elapsedMs
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(resp.Body)
	return strings.ToLower(string(raw)), resp.StatusCode, elapsedMs
}

// excerpt returns a ≤200-char snippet of s centered around the first occurrence of needle.
func excerpt(s, needle string, window int) string {
	idx := strings.Index(s, needle)
	if idx < 0 {
		if len(s) > 200 {
			return s[:200]
		}
		return s
	}
	start := idx - window
	if start < 0 {
		start = 0
	}
	end := idx + len(needle) + window
	if end > len(s) {
		end = len(s)
	}
	snip := s[start:end]
	if len(snip) > 200 {
		snip = snip[:200]
	}
	return snip
}

func absInt(x int) int {
	if x < 0 {
		return -x
	}
	return x
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}

// detectError probes for SQL syntax errors in the response body.
func detectError(t Target, p Param, sets []DBPayloads, headers map[string]string, client *http.Client) *Finding {
	for _, dbs := range sets {
		for _, payload := range dbs.Payload.ErrorBased {
			req, err := buildRequest(t.Method, t.URL, p, payload, headers)
			if err != nil {
				continue
			}
			body, _ := doRequest(req, client)
			for _, fp := range ErrorFingerprints {
				if strings.Contains(body, fp.Pattern) {
					return &Finding{
						Endpoint:  t.URL,
						Param:     p.Name,
						Location:  p.Location,
						Technique: TechniqueError,
						Database:  fp.Database,
						Payload:   payload,
						Evidence:  excerpt(body, fp.Pattern, 100),
					}
				}
			}
		}
	}
	return nil
}

// detectBoolean probes for consistent logical divergence between true/false payloads.
func detectBoolean(t Target, p Param, sets []DBPayloads, headers map[string]string, client *http.Client, b Baseline) *Finding {
	for _, dbs := range sets {
		for _, pair := range dbs.Payload.BooleanPairs {
			trueReq, err := buildRequest(t.Method, t.URL, p, pair.True, headers)
			if err != nil {
				continue
			}
			falseReq, err := buildRequest(t.Method, t.URL, p, pair.False, headers)
			if err != nil {
				continue
			}

			trueBody, trueStatus := doRequest(trueReq, client)
			falseBody, falseStatus := doRequest(falseReq, client)

			statusDiff := trueStatus != falseStatus
			lenDelta := absInt(len(trueBody) - len(falseBody))
			margin := maxInt(b.NoiseFloor*2, 30)
			lenMeaningful := lenDelta > margin

			// true payload should look like baseline; false payload is what diverges
			trueLikeBase := absInt(len(trueBody)-b.BodyLen) <= absInt(len(falseBody)-b.BodyLen)

			if (statusDiff || lenMeaningful) && trueLikeBase {
				evidence := fmt.Sprintf("true_len=%d false_len=%d base_len=%d noise=%d",
					len(trueBody), len(falseBody), b.BodyLen, b.NoiseFloor)
				if len(evidence) > 200 {
					evidence = evidence[:200]
				}
				return &Finding{
					Endpoint:  t.URL,
					Param:     p.Name,
					Location:  p.Location,
					Technique: TechniqueBoolean,
					Database:  dbs.DB,
					Payload:   pair.True,
					Evidence:  evidence,
				}
			}
		}
	}
	return nil
}

// detectTime probes for reproducible response delays caused by sleep payloads.
func detectTime(t Target, p Param, sets []DBPayloads, headers map[string]string, client *http.Client, b Baseline, cfg Config) *Finding {
	threshold := b.AvgLatencyMs + int64(cfg.TimeThresholdMs)

	for _, dbs := range sets {
		for _, payload := range dbs.Payload.TimeBased {
			req1, err := buildRequest(t.Method, t.URL, p, payload, headers)
			if err != nil {
				continue
			}
			_, _, e1 := doTimedRequest(req1, client)
			if e1 <= threshold {
				continue
			}

			// Confirm: a second hit must also exceed the threshold.
			req2, err := buildRequest(t.Method, t.URL, p, payload, headers)
			if err != nil {
				continue
			}
			_, _, e2 := doTimedRequest(req2, client)
			if e2 <= threshold {
				continue
			}

			evidence := fmt.Sprintf("e1=%dms e2=%dms base=%dms thr=%dms",
				e1, e2, b.AvgLatencyMs, threshold)
			if len(evidence) > 200 {
				evidence = evidence[:200]
			}
			return &Finding{
				Endpoint:  t.URL,
				Param:     p.Name,
				Location:  p.Location,
				Technique: TechniqueTime,
				Database:  dbs.DB,
				Payload:   payload,
				Evidence:  evidence,
			}
		}
	}
	return nil
}
