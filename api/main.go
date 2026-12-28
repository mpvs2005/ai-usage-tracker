package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"
	"time"
)

type Requisicao struct {
	EventID     string    `json:"event_id"`
	DeveloperID string    `json:"developer_id"`
	Tool        string    `json:"tool"`
	Quantity    float64   `json:"quantity"`
	CostUSD     float64   `json:"cost_usd"`
	Timestamp   time.Time `json:"timestamp"`
}

var formatoUUID = regexp.MustCompile(
	`^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$`,
)

var ferramentas = []string{"devin", "copilot", "bedrock"}

// formato de cada erro: {"field": "tool", "message": "..."}
type ErroCampo struct {
	Field   string `json:"field"`
	Message string `json:"message"`
}

// devolve 400 com a lista inteira: {"errors": [...]}
func responderErros(w http.ResponseWriter, erros []ErroCampo) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(400)
	json.NewEncoder(w).Encode(map[string]any{"errors": erros})
}

func criarRequisicao(w http.ResponseWriter, r *http.Request) {
	var req Requisicao
	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		// a data veio num formato que o Go não entende (ex.: "abc")
		var erroData *time.ParseError
		if errors.As(err, &erroData) {
			responderErros(w, []ErroCampo{{"timestamp", "formato inválido, use ISO-8601 (ex.: 2026-12-15T10:30:00Z)"}})
			return
		}
		// o JSON está quebrado
		responderErros(w, []ErroCampo{{"body", "JSON inválido: " + err.Error()}})
		return
	}

	var erros []ErroCampo // a lista começa vazia

	if !formatoUUID.MatchString(req.EventID) {
		erros = append(erros, ErroCampo{"event_id", "deve ser um UUID válido"})
	}

	if req.DeveloperID == "" {
		erros = append(erros, ErroCampo{"developer_id", "não pode ser vazio"})
	}

	if !slices.Contains(ferramentas, req.Tool) {
		erros = append(erros, ErroCampo{"tool", "deve ser um de: " + strings.Join(ferramentas, ", ")})
	}

	if req.Quantity <= 0 {
		erros = append(erros, ErroCampo{"quantity", "deve ser maior que 0"})
	}

	if req.CostUSD < 0 {
		erros = append(erros, ErroCampo{"cost_usd", "deve ser maior ou igual a 0"})
	}

	if req.Timestamp.IsZero() {
		erros = append(erros, ErroCampo{"timestamp", "é obrigatório"})
	}

	if req.Timestamp.After(time.Now()) {
		erros = append(erros, ErroCampo{"timestamp", "não pode estar no futuro"})
	}

	// se anotou algum erro, devolve todos de uma vez
	if len(erros) > 0 {
		responderErros(w, erros)
		return
	}

	err = repo.Salvar(req) //  chamada que grava
	if err != nil {
		fmt.Println("erro ao salvar:", err)
		w.WriteHeader(500)
		return
	}

	w.WriteHeader(201)
	fmt.Fprintln(w, "evento criado")
}

func listarTodos(w http.ResponseWriter, r *http.Request) {
	eventos, err := repo.Todos()
	if err != nil {
		fmt.Println("erro ao listar:", err)
		w.WriteHeader(500)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(eventos)
}

func comCORS(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "http://localhost:4200")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
		if r.Method == http.MethodOptions {
			return
		}
		next.ServeHTTP(w, r)
	})
}

// na rota, o {id} marca onde vem o valor
func listarMes(w http.ResponseWriter, r *http.Request) {
	dev := r.PathValue("developer_id")
	mes := r.URL.Query().Get("month") // → "2026-12"
	fmt.Println("pediram:", dev)
	eventos, err := repo.Todos()
	if err != nil {
		fmt.Println("erro ao listar:", err)
		w.WriteHeader(500)
		return
	}
	if mes == "" {
		mesAtual := time.Now().UTC().Format("2006-01")
		mes = mesAtual
	}

	// month precisa ser no formato 2026-12 (month=abc → 400)
	_, err = time.Parse("2006-01", mes)
	if err != nil {
		responderErros(w, []ErroCampo{{"month", "formato inválido, use AAAA-MM (ex.: 2026-12)"}})
		return
	}

	// tempo
	var tempo []string
	//gerrais
	total_event := 0
	total_cost_id := 0.00

	//copilot
	quantity_copilot := 0.00
	cost_usd_copilot := 0.00
	total_copilot := 0

	//devin
	quantity_devin := 0.00
	cost_usd_devin := 0.00
	total_devin := 0

	//bedrock
	quantity_bedrock := 0.00
	cost_usd_bedrock := 0.00
	total_bedrock := 0
	for i := 0; i < len(eventos); i++ {
		if len(eventos[i].Timestamp) < 7 {
			continue // data vazia ou curta demais: pula esse evento
		}
		mesAchado := eventos[i].Timestamp[:7] // "2026-12-15T10:30:00Z" → "2026-12"
		if eventos[i].DeveloperID == dev && mesAchado == mes {
			total_event++
			total_cost_id += eventos[i].CostUSD
			tempo = append(tempo, eventos[i].Timestamp)
			if eventos[i].Tool == "copilot" {
				quantity_copilot += eventos[i].Quantity
				cost_usd_copilot += eventos[i].CostUSD
				total_copilot++
			}
			if eventos[i].Tool == "devin" {
				quantity_devin += eventos[i].Quantity
				cost_usd_devin += eventos[i].CostUSD
				total_devin++
			}
			if eventos[i].Tool == "bedrock" {
				quantity_bedrock += eventos[i].Quantity
				cost_usd_bedrock += eventos[i].CostUSD
				total_bedrock++
			}
		}
	}
	sort.Sort(sort.Reverse(sort.StringSlice(tempo)))
	w.Header().Set("Content-Type", "application/json")
	ultima := ""
	if len(tempo) > 0 {
		ultima = tempo[0] // só pega a primeira se existir
	}

	if total_event == 0 {
		w.WriteHeader(404)
		json.NewEncoder(w).Encode("usuario nao encontrado")
	} else {
		json.NewEncoder(w).Encode(map[string]any{
			"developer_id":   dev,
			"month":          mes,
			"total_cost_usd": total_cost_id,
			"total_events":   total_event,
			"by_tool": map[string]any{
				"devin":   map[string]any{"quantity": quantity_devin, "cost_usd": cost_usd_devin, "events": total_devin},
				"copilot": map[string]any{"quantity": quantity_copilot, "cost_usd": cost_usd_copilot, "events": total_copilot},
				"bedrock": map[string]any{"quantity": quantity_bedrock, "cost_usd": cost_usd_bedrock, "events": total_bedrock},
			},
			"last_activity": ultima,
		})
	}
}

// formato de cada item da lista (sem o developer_id, igual ao exemplo do case)
type ItemEvento struct {
	EventID   string  `json:"event_id"`
	Tool      string  `json:"tool"`
	Quantity  float64 `json:"quantity"`
	CostUSD   float64 `json:"cost_usd"`
	Timestamp string  `json:"timestamp"`
}

// GET /developers/{developer_id}/events?limit=20
func listarEventosDev(w http.ResponseWriter, r *http.Request) {
	dev := r.PathValue("developer_id")

	// ---------- limit ----------
	limite := 20 // padrão quando não vem nada
	textoLimite := r.URL.Query().Get("limit")
	if textoLimite != "" {
		n, err := strconv.Atoi(textoLimite) // texto → número
		if err != nil || n < 1 {
			w.WriteHeader(400)
			json.NewEncoder(w).Encode("limit deve ser um número maior que 0")
			return
		}
		if n > 100 {
			n = 100 // o máximo é 100
		}
		limite = n
	}

	// ---------- buscar ----------
	eventos, err := repo.Todos()
	if err != nil {
		fmt.Println("erro ao listar:", err)
		w.WriteHeader(500)
		return
	}

	// ---------- filtrar pelo developer ----------
	items := []ItemEvento{}
	for i := 0; i < len(eventos); i++ {
		if eventos[i].DeveloperID == dev {
			items = append(items, ItemEvento{
				EventID:   eventos[i].EventID,
				Tool:      eventos[i].Tool,
				Quantity:  eventos[i].Quantity,
				CostUSD:   eventos[i].CostUSD,
				Timestamp: eventos[i].Timestamp,
			})
		}
	}

	if len(items) == 0 {
		w.WriteHeader(404)
		json.NewEncoder(w).Encode("usuario nao encontrado")
		return
	}

	// ---------- ordenar: mais recente primeiro ----------
	sort.Slice(items, func(i, j int) bool {
		return items[i].Timestamp > items[j].Timestamp
	})

	// ---------- cortar no limite ----------
	if len(items) > limite {
		items = items[:limite]
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]any{
		"items": items,
	})
}

// GET /health → 200 se a API e o banco estão no ar, 503 se o banco caiu
func health(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	err := repo.Ping()
	if err != nil {
		fmt.Println("health: banco fora do ar:", err)
		w.WriteHeader(503)
		json.NewEncoder(w).Encode(map[string]string{"status": "erro", "dynamodb": "inacessível"})
		return
	}
	json.NewEncoder(w).Encode(map[string]string{"status": "ok", "dynamodb": "ok"})
}

func main() {
	var err error
	repo, err = novoDynamoRepo() // coloca o guardador na caixa
	if err != nil {
		fmt.Println("erro ao conectar:", err)
		return
	}
	http.HandleFunc("GET /events", listarTodos)
	http.HandleFunc("POST /events", criarRequisicao)
	http.HandleFunc("GET /developers/{developer_id}/events", listarEventosDev)
	http.HandleFunc("GET /developers/{developer_id}/summary", listarMes)
	http.HandleFunc("GET /health", health)

	fmt.Println("rodando em http://localhost:8080")
	fmt.Println(http.ListenAndServe(":8080", comCORS(http.DefaultServeMux)))
	// porta: vem de PORT (padrão 8080)
	porta := lerEnv("PORT", "8080")
	fmt.Println("rodando em http://localhost:" + porta)
	fmt.Println(http.ListenAndServe(":"+porta, comCORS(http.DefaultServeMux)))
}
