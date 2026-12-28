package main

import (
    "encoding/json"
    "math"
    "net/http/httptest"
    "strings"
    "testing"
)

// ---------- banco de mentira (não precisa do Docker) ----------

type repoFalso struct {
    eventos []Evento
    salvos  int
}

func (f *repoFalso) Salvar(e Requisicao) error { f.salvos++; return nil }
func (f *repoFalso) Todos() ([]Evento, error)  { return f.eventos, nil }
func (f *repoFalso) Ping() error               { return nil }

// ---------- POST /events ----------

func TestPostValidoGrava(t *testing.T) {
    falso := &repoFalso{}
    repo = falso

    corpo := `{"event_id":"8f14e45f-ceea-4c6a-a1b2-3d4e5f6a7b8c","developer_id":"dev-123","tool":"devin","quantity":12.5,"cost_usd":28.13,"timestamp":"2026-12-15T10:30:00Z"}`
    w := httptest.NewRecorder()
    criarRequisicao(w, httptest.NewRequest("POST", "/events", strings.NewReader(corpo)))

    if w.Code != 201 {
        t.Fatalf("esperava 201, veio %d: %s", w.Code, w.Body.String())
    }
    if falso.salvos != 1 {
        t.Fatalf("esperava 1 evento salvo, salvou %d", falso.salvos)
    }
}

func TestPostInvalidoDevolveTodosOsErros(t *testing.T) {
    falso := &repoFalso{}
    repo = falso

    corpo := `{"event_id":"x","developer_id":"","tool":"chatgpt","quantity":0,"cost_usd":-1,"timestamp":"2030-01-01T00:00:00Z"}`
    w := httptest.NewRecorder()
    criarRequisicao(w, httptest.NewRequest("POST", "/events", strings.NewReader(corpo)))

    if w.Code != 400 {
        t.Fatalf("esperava 400, veio %d", w.Code)
    }

    var resposta struct {
        Errors []ErroCampo `json:"errors"`
    }
    json.NewDecoder(w.Body).Decode(&resposta)

    esperados := []string{"event_id", "developer_id", "tool", "quantity", "cost_usd", "timestamp"}
    if len(resposta.Errors) != len(esperados) {
        t.Fatalf("esperava %d erros, vieram %d: %+v", len(esperados), len(resposta.Errors), resposta.Errors)
    }
    for i := 0; i < len(esperados); i++ {
        if resposta.Errors[i].Field != esperados[i] {
            t.Errorf("erro %d: esperava campo %s, veio %s", i, esperados[i], resposta.Errors[i].Field)
        }
    }
    if falso.salvos != 0 {
        t.Fatalf("evento inválido não pode ser salvo")
    }
}

// ---------- GET /developers/{id}/summary ----------

func pedirResumo(dev string, url string) *httptest.ResponseRecorder {
    r := httptest.NewRequest("GET", url, nil)
    r.SetPathValue("developer_id", dev)
    w := httptest.NewRecorder()
    listarMes(w, r)
    return w
}

func TestResumoSomaSoODevEOMes(t *testing.T) {
    repo = &repoFalso{eventos: []Evento{
        {"1", "ana", "devin", 2, 4.5, "2026-12-15T10:30:00Z"},
        {"2", "ana", "devin", 12.5, 28.13, "2026-12-20T10:00:00Z"},
        {"3", "ana", "copilot", 15, 0.6, "2026-12-15T09:12:00Z"},
        {"4", "ana", "devin", 100, 999, "2026-11-30T23:59:00Z"},   // outro mês: não conta
        {"5", "bruno", "devin", 100, 999, "2026-12-10T10:00:00Z"}, // outra pessoa: não conta
    }}

    w := pedirResumo("ana", "/developers/ana/summary?month=2026-12")
    if w.Code != 200 {
        t.Fatalf("esperava 200, veio %d", w.Code)
    }

    var resumo struct {
        Month        string  `json:"month"`
        TotalCostUSD float64 `json:"total_cost_usd"`
        TotalEvents  int     `json:"total_events"`
        ByTool       map[string]struct {
            Quantity float64 `json:"quantity"`
            CostUSD  float64 `json:"cost_usd"`
            Events   int     `json:"events"`
        } `json:"by_tool"`
        LastActivity string `json:"last_activity"`
    }
    json.NewDecoder(w.Body).Decode(&resumo)

    if resumo.Month != "2026-12" {
        t.Errorf("month: esperava 2026-12, veio %s", resumo.Month)
    }
    if resumo.TotalEvents != 3 {
        t.Errorf("total_events: esperava 3, veio %d", resumo.TotalEvents)
    }
    if math.Abs(resumo.TotalCostUSD-33.23) > 0.001 {
        t.Errorf("total_cost_usd: esperava 33.23, veio %v", resumo.TotalCostUSD)
    }
    if resumo.ByTool["devin"].Events != 2 || resumo.ByTool["devin"].Quantity != 14.5 {
        t.Errorf("devin errado: %+v", resumo.ByTool["devin"])
    }
    if resumo.ByTool["copilot"].Events != 1 || resumo.ByTool["bedrock"].Events != 0 {
        t.Errorf("copilot/bedrock errados: %+v", resumo.ByTool)
    }
    if resumo.LastActivity != "2026-12-20T10:00:00Z" {
        t.Errorf("last_activity: esperava 2026-12-20T10:00:00Z, veio %s", resumo.LastActivity)
    }
}

func TestResumoMesInvalidoDa400(t *testing.T) {
    repo = &repoFalso{}
    w := pedirResumo("ana", "/developers/ana/summary?month=abc")
    if w.Code != 400 {
        t.Fatalf("esperava 400, veio %d", w.Code)
    }
}

func TestResumoSemDadosDa404(t *testing.T) {
    repo = &repoFalso{}
    w := pedirResumo("ninguem", "/developers/ninguem/summary?month=2026-12")
    if w.Code != 404 {
        t.Fatalf("esperava 404, veio %d", w.Code)
    }
}