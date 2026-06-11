package sqli

import "net/http"

// Technique identifies the SQLi detection method used to confirm a finding.
type Technique string

const (
	TechniqueError   Technique = "error-based"
	TechniqueBoolean Technique = "boolean-based"
	TechniqueTime    Technique = "time-based"
)

// Database identifies the DBMS targeted or confirmed by a finding.
type Database string

const (
	DatabaseAuto     Database = "auto"
	DatabaseMySQL    Database = "mysql"
	DatabasePostgres Database = "postgres"
)

// Param describes a single injectable parameter.
type Param struct {
	Name     string
	Value    string // original value already resolved by the pipeline
	Location string // "query" | "path"  (body deferred)
	Type     string // "string" | "integer" | "number"
}

// Target is a fully resolved endpoint ready for scanning.
type Target struct {
	Method string
	URL    string // path params already resolved by the pipeline
	Params []Param
}

// Finding represents a confirmed SQLi vulnerability.
// Fields are split into two tiers:
//   - sanitized metadata (Endpoint…Database): safe for the LLM report layer
//   - raw evidence (Payload, Evidence): human terminal output only — never export to LLM
type Finding struct {
	Endpoint  string
	Param     string
	Location  string
	Technique Technique
	Database  Database // always concrete: the DB whose payload confirmed the finding

	Payload  string // raw — terminal only
	Evidence string // raw — terminal only; ≤200 chars
}

// Config controls Scan behavior.
type Config struct {
	Database        Database
	Techniques      []Technique
	TimeThresholdMs int  // added to baseline latency; default 2500
	StopOnFirst     bool // stop after first finding per param; default true
}

func (c *Config) applyDefaults() {
	if c.TimeThresholdMs == 0 {
		c.TimeThresholdMs = 2500
	}
	if len(c.Techniques) == 0 {
		c.Techniques = []Technique{TechniqueError, TechniqueBoolean, TechniqueTime}
	}
	if c.Database == "" {
		c.Database = DatabaseAuto
	}
}

// Scan tests each eligible param of every target using the configured techniques.
// Concurrency across targets is the pipeline's responsibility; this function is sequential.
func Scan(targets []Target, headers map[string]string, cfg Config, client *http.Client) []Finding {
	cfg.applyDefaults()
	sets := resolvePayloadSets(cfg.Database)

	var findings []Finding

	for _, t := range targets {
		for _, p := range t.Params {
			if !eligible(p) {
				continue
			}

			b := baseline(t.Method, t.URL, p, headers, client)

			for _, tech := range cfg.Techniques {
				var f *Finding
				switch tech {
				case TechniqueError:
					f = detectError(t, p, sets, headers, client)
				case TechniqueBoolean:
					f = detectBoolean(t, p, sets, headers, client, b)
				case TechniqueTime:
					f = detectTime(t, p, sets, headers, client, b, cfg)
				}
				if f != nil {
					findings = append(findings, *f)
					if cfg.StopOnFirst {
						break
					}
				}
			}
		}
	}

	return findings
}

// eligible returns true for param types that can carry SQL injection.
func eligible(p Param) bool {
	switch p.Type {
	case "string", "integer", "number":
		return true
	}
	return false
}
