package reporter

import (
	"encoding/json"
	"fmt"
	"strings"

	"taxidea/internal/arsenal/xss"
)

// cores ANSI
const (
	reset  = "\033[0m"
	bold   = "\033[1m"
	gray   = "\033[90m"
	green  = "\033[32m"
	yellow = "\033[33m"
	red    = "\033[31m"
	blue   = "\033[34m"
	cyan   = "\033[36m"
)

var methodColors = map[string]string{
	"GET":    blue,
	"POST":   green,
	"PUT":    yellow,
	"PATCH":  cyan,
	"DELETE": red,
}

var statusNames = map[int]string{
	200: "OK",
	201: "CREATED",
	204: "NO_CONTENT",
	400: "BAD_REQUEST",
	401: "UNAUTHORIZED",
	403: "FORBIDDEN",
	404: "NOT_FOUND",
	409: "CONFLICT",
	500: "INTERNAL_SERVER_ERROR",
	502: "BAD_GATEWAY",
	503: "SERVICE_UNAVAILABLE",
}

type Result struct {
	Stage      string
	Method     string
	Path       string
	StatusCode int
	ElapsedMS  float64
	BodyBytes  []byte
	ContentType string
	Err        error
}

type Reporter struct{}

func New() *Reporter {
	return &Reporter{}
}

func (r *Reporter) Print(res Result) {
	fmt.Println("\n" + strings.Repeat("-", 80))

	if res.Err != nil {
		fmt.Printf("%s%s %s%s\n", red, res.Method, res.Path, reset)
		fmt.Printf("Erro..........: %s%v%s\n", red, res.Err, reset)
		return
	}

	methodColor := methodColors[res.Method]
	fmt.Printf("%s%s%s%s %s\n", methodColor, bold, res.Method, reset, res.Path)
	fmt.Printf("%s[%s]%s\n", gray, res.Stage, reset)

	statusColor := colorForStatus(res.StatusCode)
	statusName := statusNames[res.StatusCode]
	if statusName == "" {
		statusName = "UNKNOWN"
	}

	fmt.Printf("Status........: %s%d %s%s\n", statusColor, res.StatusCode, statusName, reset)
	fmt.Printf("Tempo.........: %.2f ms\n", res.ElapsedMS)
	fmt.Printf("Proteção......: %s\n", classify(res.StatusCode))
	fmt.Printf("Content-Type..: %s\n", res.ContentType)

	printBody(res.BodyBytes, res.ContentType)
}

func printBody(body []byte, contentType string) {
	if len(body) == 0 {
		fmt.Println("Response Body.: <vazio>")
		return
	}

	fmt.Printf("Tamanho.......: %d bytes\n", len(body))

	if strings.Contains(contentType, "application/json") {
		var pretty any
		if err := json.Unmarshal(body, &pretty); err == nil {
			out, _ := json.MarshalIndent(pretty, "", "  ")
			preview := string(out)
			if len(preview) > 1500 {
				preview = preview[:1500] + "\n... (truncado)"
			}
			fmt.Println("Response Body.:")
			fmt.Println(preview)
			return
		}
	}

	preview := string(body)
	if len(preview) > 500 {
		preview = preview[:500] + "\n... (truncado)"
	}
	fmt.Println("Response Body.:")
	fmt.Println(preview)
}

func classify(status int) string {
	switch {
	case status == 401 || status == 403:
		return green + "PROTEGIDO" + reset
	case status < 500:
		return red + "NÃO PROTEGIDO" + reset
	default:
		return yellow + "INDEFINIDO" + reset
	}
}

func colorForStatus(code int) string {
	switch {
	case code < 300:
		return green
	case code < 500:
		return yellow
	default:
		return red
	}
}

const magenta = "\033[35m"

// PrintXSSFindings imprime o resultado do scan XSS no terminal.
func (r *Reporter) PrintXSSFindings(findings []xss.Finding) {
	fmt.Println("\n" + strings.Repeat("=", 80))
	fmt.Printf("%s%s[XSS SCAN]%s\n", magenta, bold, reset)

	if len(findings) == 0 {
		fmt.Printf("Resultado: %sSEGURO — nenhum XSS encontrado%s\n", green, reset)
		return
	}

	fmt.Printf("Resultado: %s%dVULNERABILIDADE(S) ENCONTRADA(S)%s\n\n", red+bold, len(findings), reset)

	for i, f := range findings {
		methodColor := methodColors[f.Method]
		fmt.Printf("%s[%d]%s %s%s%s%s %s\n",
			gray, i+1, reset,
			methodColor, bold, f.Method, reset,
			f.URL,
		)
		if f.Parameter != "" {
			fmt.Printf("     Parâmetro..: %s\n", f.Parameter)
		}
		fmt.Printf("     Payload....: %s\n", f.Payload)
		if f.InjectType != "" {
			fmt.Printf("     InjectType.: %s\n", f.InjectType)
		}
		fmt.Printf("     Tipo.......: %s\n", f.Type)
		fmt.Printf("     %s⚠  VULNERÁVEL%s\n\n", red+bold, reset)
	}
}