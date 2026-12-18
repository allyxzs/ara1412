package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"regexp"
	"sort"
	"strings"
	"testing"
)

func TestHealth(t *testing.T) {
	rec := httptest.NewRecorder()
	handler().ServeHTTP(rec, httptest.NewRequest("GET", "/api/health", nil))
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), `"porta":14120`) {
		t.Fatal(rec.Body.String())
	}
}

func TestDemoAndExploreAPI(t *testing.T) {
	rec := httptest.NewRecorder()
	handler().ServeHTTP(rec, httptest.NewRequest("GET", "/api/demo", nil))
	if !strings.Contains(rec.Body.String(), "Apollo 11") {
		t.Fatal("demo")
	}
	rec = httptest.NewRecorder()
	handler().ServeHTTP(rec, httptest.NewRequest("POST", "/api/explore",
		strings.NewReader(`{"agency":"ESA"}`)))
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), "Rosetta") {
		t.Fatal(rec.Body.String())
	}
	rec = httptest.NewRecorder()
	handler().ServeHTTP(rec, httptest.NewRequest("POST", "/api/explore", strings.NewReader("{bad")))
	if rec.Code != http.StatusBadRequest {
		t.Fatal("bad json should 400")
	}
	rec = httptest.NewRecorder()
	handler().ServeHTTP(rec, httptest.NewRequest("POST", "/api/explore",
		strings.NewReader(`{"type":"manned"}`)))
	if rec.Code != http.StatusBadRequest {
		t.Fatal("bad filter should 400")
	}
	rec = httptest.NewRecorder()
	handler().ServeHTTP(rec, httptest.NewRequest("GET", "/nope", nil))
	if rec.Code != 404 {
		t.Fatal("unknown route 404")
	}
}

func TestPageTrilingual(t *testing.T) {
	html := pageHTML()
	m := regexp.MustCompile(`(?s)<script id="i18n-data" type="application/json">(.*?)</script>`).FindStringSubmatch(html)
	if m == nil {
		t.Fatal("i18n JSON embedded")
	}
	var dicts map[string]map[string]string
	if err := json.Unmarshal([]byte(m[1]), &dicts); err != nil {
		t.Fatal(err)
	}
	keys := func(lang string) []string {
		ks := make([]string, 0, len(dicts[lang]))
		for k, v := range dicts[lang] {
			if strings.TrimSpace(v) == "" {
				t.Fatalf("%s.%s empty", lang, k)
			}
			ks = append(ks, k)
		}
		sort.Strings(ks)
		return ks
	}
	en := strings.Join(keys("en"), ",")
	if strings.Join(keys("pt"), ",") != en || strings.Join(keys("es"), ",") != en {
		t.Fatal("dictionary key sets differ")
	}
	for _, l := range []string{"en", "pt", "es"} {
		if !strings.Contains(html, `data-lang="`+l+`"`) {
			t.Fatalf("selector %s", l)
		}
	}
	if !strings.Contains(html, `localStorage.getItem("ara1412-lang")||"en"`) ||
		!strings.Contains(html, `localStorage.setItem("ara1412-lang"`) ||
		!strings.Contains(html, `<html lang="en">`) {
		t.Fatal("EN default + saved preference")
	}
	if strings.Contains(html, "http://") || strings.Contains(html, "https://") {
		t.Fatal("no external resources/CDN")
	}
}
