package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"sort"
	"strings"
	"testing"
)

func TestHealthDemoAndPost(t *testing.T) {
	srv := httptest.NewServer(handler(19440))
	defer srv.Close()
	resp, err := http.Get(srv.URL + "/api/health")
	if err != nil {
		t.Fatal(err)
	}
	var health map[string]any
	json.NewDecoder(resp.Body).Decode(&health)
	resp.Body.Close()
	if health["ok"] != true || health["agente"] != "ara1944" || health["porta"] != float64(19440) {
		t.Fatalf("health: %v", health)
	}
	resp, err = http.Get(srv.URL + "/api/demo")
	if err != nil {
		t.Fatal(err)
	}
	var demo map[string]any
	json.NewDecoder(resp.Body).Decode(&demo)
	resp.Body.Close()
	if demo["region"] != "northeast" {
		t.Fatalf("demo: %v", demo)
	}
	resp, err = http.Post(srv.URL+"/api/atlas", "application/json", bytes.NewBufferString("{\"region\": \"southeast\", \"servings\": 6, \"heat_tolerance\": 1, \"minutes_available\": 300}"))
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != 200 {
		t.Fatalf("POST status %d", resp.StatusCode)
	}
	resp.Body.Close()
}

func TestTrilingualPageAndReadmes(t *testing.T) {
	raw := strings.Split(strings.Split(paginaHTML, "var I18N=")[1], ";\nvar FIELDS")[0]
	var i18n map[string]map[string]string
	if err := json.Unmarshal([]byte(raw), &i18n); err != nil {
		t.Fatal(err)
	}
	keysOf := func(m map[string]string) []string {
		ks := []string{}
		for k := range m {
			ks = append(ks, k)
		}
		sort.Strings(ks)
		return ks
	}
	en := keysOf(i18n["en"])
	for _, lang := range []string{"pt", "es"} {
		got := keysOf(i18n[lang])
		if strings.Join(got, ",") != strings.Join(en, ",") {
			t.Fatalf("i18n keys differ for %s", lang)
		}
	}
	for _, needle := range []string{"localStorage", `data-lang="en"`, `data-lang="pt"`, `data-lang="es"`, "ara1944-lang"} {
		if !strings.Contains(paginaHTML, needle) {
			t.Fatalf("page missing %s", needle)
		}
	}
	for _, name := range []string{"README.md", "README.pt-BR.md", "README.es.md"} {
		data, err := os.ReadFile(name)
		if err != nil {
			t.Fatal(err)
		}
		for _, other := range []string{"README.md", "README.pt-BR.md", "README.es.md"} {
			if !strings.Contains(string(data), other) {
				t.Fatalf("%s does not link %s", name, other)
			}
		}
	}
}
