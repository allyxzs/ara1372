package main

import (
	"net/http/httptest"
	"os"
	"strings"
	"testing"
)

var i18nKeys = []string{"fictional", "ethics", "metrics", "warnings", "tryTitle", "demoBtn", "waiting", "ok", "err", "limits", "footer", "title", "subtitle", "slogan", "heroTitle", "heroText", "tryHint", "run", "itemsTitle", "m_records", "m_mean_score", "m_total_minutes", "m_at_risk", "w_single_copy", "w_missing_checksum", "w_consent_not_granted", "w_restricted_access", "w_fictional_data"}

func TestHealth(t *testing.T) {
	rec := httptest.NewRecorder()
	handler().ServeHTTP(rec, httptest.NewRequest("GET", "/api/health", nil))
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), `"porta":13720`) {
		t.Fatalf("health = %d %s", rec.Code, rec.Body.String())
	}
}

func TestDemoAndAuditEndpoints(t *testing.T) {
	rec := httptest.NewRecorder()
	handler().ServeHTTP(rec, httptest.NewRequest("GET", "/api/demo", nil))
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), `"fictional":true`) {
		t.Fatalf("demo = %d %s", rec.Code, rec.Body.String())
	}
	body := strings.NewReader(`{"records":[{"id":"r1","title":"t (fictional)","language_label":"Example A (fictional)","media_type":"audio","duration_sec":60,"consent":"granted","access_level":"public","checksum":true,"backup_copies":3,"recorded_year":2024}]}`)
	rec = httptest.NewRecorder()
	handler().ServeHTTP(rec, httptest.NewRequest("POST", "/api/audit", body))
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), `"mean_score":100`) {
		t.Fatalf("audit = %d %s", rec.Code, rec.Body.String())
	}
	rec = httptest.NewRecorder()
	handler().ServeHTTP(rec, httptest.NewRequest("POST", "/api/audit", strings.NewReader("{bad")))
	if rec.Code != 400 {
		t.Fatalf("bad JSON must be 400, got %d", rec.Code)
	}
}

func TestPageTrilingual(t *testing.T) {
	for _, frag := range []string{`data-lang="en"`, `data-lang="pt"`, `data-lang="es"`, "localStorage", "ara1372-lang"} {
		if !strings.Contains(pageHTML, frag) {
			t.Fatalf("page missing %s", frag)
		}
	}
	for _, k := range i18nKeys {
		if got := strings.Count(pageHTML, `"`+k+`":`); got != 3 {
			t.Fatalf("key %s appears %d times, want 3 (en/pt/es)", k, got)
		}
	}
}

func TestReadmesLinked(t *testing.T) {
	en, err := os.ReadFile("README.md")
	if err != nil { t.Fatal(err) }
	pt, err := os.ReadFile("README.pt-BR.md")
	if err != nil { t.Fatal(err) }
	es, err := os.ReadFile("README.es.md")
	if err != nil { t.Fatal(err) }
	if !strings.Contains(string(en), "README.pt-BR.md") || !strings.Contains(string(en), "README.es.md") {
		t.Fatal("README.md must link pt/es")
	}
	if !strings.Contains(string(pt), "README.md") || !strings.Contains(string(es), "README.md") {
		t.Fatal("pt/es READMEs must link back")
	}
	if !strings.Contains(string(en), "assets/demo.gif") {
		t.Fatal("README.md must show demo.gif")
	}
}
