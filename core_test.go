package main

import (
	"encoding/json"
	"math"
	"net/http"
	"net/http/httptest"
	"os"
	"regexp"
	"strings"
	"testing"
)

func TestDemoScore(t *testing.T) {
	r, err := analyze(demoProject())
	if err != nil { t.Fatal(err) }
	if math.Abs(r.Score-69.0) > 0.051 { t.Fatalf("score %v", r.Score) }
	if len(r.Items) != 4 { t.Fatalf("items %d", len(r.Items)) }
}
func TestUnclearedRaisesRisk(t *testing.T) {
	a := Track{Title: "x", AIShare: 50, SamplesCleared: true}
	b := a; b.SamplesCleared = false
	if rightsRisk(b)-rightsRisk(a) != 60 { t.Fatal("risk delta") }
}
func TestHumanEditsRestoreOriginality(t *testing.T) {
	a := Track{Title: "x", AIShare: 80}
	b := a; b.HumanEdits = 20
	if originality(b) <= originality(a) { t.Fatal("edits should help") }
}
func TestFlags(t *testing.T) {
	r, _ := analyze(demoProject())
	joined := strings.Join(r.Flags, "|")
	for _, want := range []string{"uncleared sample", "AI disclosure", "under-rehearsed"} {
		if !strings.Contains(joined, want) { t.Fatalf("missing flag %q in %s", want, joined) }
	}
}
func TestValidation(t *testing.T) {
	if _, err := analyze(Project{}); err == nil { t.Fatal("empty") }
	if _, err := analyze(Project{Tracks: []Track{{Title: "x", AIShare: 101}}}); err == nil { t.Fatal("aiShare") }
	if _, err := analyze(Project{Tracks: []Track{{AIShare: 10}}}); err == nil { t.Fatal("title") }
}
func TestSortedDescending(t *testing.T) {
	r, _ := analyze(demoProject())
	for i := 1; i < len(r.Items); i++ {
		if r.Items[i-1].Score < r.Items[i].Score { t.Fatal("not sorted") }
	}
}
func TestChartDeterministic(t *testing.T) {
	r, _ := analyze(demoProject())
	if chartSVG(r) != chartSVG(r) || !strings.Contains(chartSVG(r), "#fbbf24") { t.Fatal("chart") }
}
func TestHealth(t *testing.T) {
	rec := httptest.NewRecorder()
	handler().ServeHTTP(rec, httptest.NewRequest("GET", "/api/health", nil))
	var body map[string]any
	_ = json.Unmarshal(rec.Body.Bytes(), &body)
	if rec.Code != 200 || body["ok"] != true || body["agente"] != "ara2092" || body["porta"] != float64(20920) {
		t.Fatalf("health %d %v", rec.Code, body)
	}
}
func TestPostAnalyze(t *testing.T) {
	rec := httptest.NewRecorder()
	req := httptest.NewRequest("POST", "/api/analyze", strings.NewReader(`{"tracks":[{"title":"A","aiShare":10,"humanEdits":5,"samplesCleared":true,"liveMinutes":30}]}`))
	handler().ServeHTTP(rec, req)
	if rec.Code != 200 { t.Fatalf("post %d %s", rec.Code, rec.Body) }
	rec2 := httptest.NewRecorder()
	handler().ServeHTTP(rec2, httptest.NewRequest("POST", "/api/analyze", strings.NewReader(`{"tracks":[]}`)))
	if rec2.Code != 400 { t.Fatalf("bad post %d", rec2.Code) }
}
func TestI18nParity(t *testing.T) {
	m := regexp.MustCompile(`(?s)/\*I18N\*/(.*?)/\*/I18N\*/`).FindStringSubmatch(paginaHTML)
	if m == nil { t.Fatal("i18n block missing") }
	var dict map[string]map[string]string
	if err := json.Unmarshal([]byte(m[1]), &dict); err != nil { t.Fatal(err) }
	for _, lang := range []string{"en", "pt", "es"} {
		if len(dict[lang]) != len(dict["en"]) || len(dict[lang]) == 0 { t.Fatalf("keys %s", lang) }
		for k := range dict["en"] {
			if dict[lang][k] == "" { t.Fatalf("missing %s.%s", lang, k) }
		}
	}
	for _, want := range []string{`data-lang="en"`, `data-lang="pt"`, `data-lang="es"`, "localStorage", "ara2092-lang"} {
		if !strings.Contains(paginaHTML, want) { t.Fatalf("page missing %s", want) }
	}
}
func TestReadmesLink(t *testing.T) {
	for _, f := range []string{"README.md", "README.pt-BR.md", "README.es.md"} {
		data, err := os.ReadFile(f)
		if err != nil { t.Fatal(err) }
		for _, link := range []string{"README.md", "README.pt-BR.md", "README.es.md", "assets/demo.gif", "assets/print.png", "assets/grafico.svg"} {
			if !strings.Contains(string(data), link) { t.Fatalf("%s missing %s", f, link) }
		}
	}
}
var _ = http.MethodGet
