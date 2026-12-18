package main

import (
	"os"
	"strings"
	"testing"
)

func TestCatalogSortedAndComplete(t *testing.T) {
	ms := Catalog()
	if len(ms) != 28 {
		t.Fatalf("want 28 missions, got %d", len(ms))
	}
	for i := 1; i < len(ms); i++ {
		if ms[i].Launch < ms[i-1].Launch {
			t.Fatalf("not sorted at %d", i)
		}
	}
	if ms[0].Name != "Sputnik 1" || ms[len(ms)-1].Name != "Europa Clipper" {
		t.Fatalf("ends: %s .. %s", ms[0].Name, ms[len(ms)-1].Name)
	}
	for _, m := range ms {
		if m.Summary.EN == "" || m.Summary.PT == "" || m.Summary.ES == "" {
			t.Fatalf("missing trilingual summary: %s", m.Name)
		}
	}
}

func TestEraOf(t *testing.T) {
	cases := map[int]string{1957: "dawn", 1969: "dawn", 1970: "expansion", 1989: "expansion",
		1990: "stations", 2009: "stations", 2010: "renaissance", 2024: "renaissance"}
	for y, want := range cases {
		if got := EraOf(y); got != want {
			t.Errorf("EraOf(%d)=%s want %s", y, got, want)
		}
	}
}

func TestExploreFilters(t *testing.T) {
	r, err := Explore(Filter{Agency: "NASA", Type: "crewed"})
	if err != nil || r.Stats.Total == 0 {
		t.Fatal(err, r.Stats)
	}
	for _, m := range r.Missions {
		if m.Agency != "NASA" || m.Type != "crewed" {
			t.Fatalf("leak: %+v", m)
		}
	}
	r, _ = Explore(Filter{Era: "dawn"})
	if r.Stats.Total != 7 || r.Stats.FirstYear != 1957 || r.Stats.LastYear != 1969 {
		t.Fatalf("dawn: %+v", r.Stats)
	}
	r, _ = Explore(Filter{Query: "apollo"})
	if r.Stats.Total != 2 {
		t.Fatalf("apollo query: %d", r.Stats.Total)
	}
	r, _ = Explore(Filter{FromYear: 2020, ToYear: 2023})
	if r.Stats.Total != 4 {
		t.Fatalf("2020-2023: %d", r.Stats.Total)
	}
	r, _ = Explore(Filter{Query: "no-such-mission"})
	if r.Stats.Total != 0 || r.Missions == nil {
		t.Fatalf("empty must be []: %+v", r)
	}
}

func TestExploreValidation(t *testing.T) {
	for _, f := range []Filter{{Type: "manned"}, {Era: "golden"}, {Agency: "SpaceX"}, {FromYear: 2020, ToYear: 1990}} {
		if _, err := Explore(f); err == nil {
			t.Errorf("expected error for %+v", f)
		}
	}
}

func TestDemoStats(t *testing.T) {
	r := Demo()
	if r.Stats.Total != 28 || r.Stats.Agencies != 7 || r.Stats.SpanYears != 67 {
		t.Fatalf("stats: %+v", r.Stats)
	}
	if r.Stats.ByAgency["NASA"] != 18 || r.Stats.Crewed != 6 || r.Stats.Active != 9 {
		t.Fatalf("stats2: %+v", r.Stats)
	}
	sum := 0
	for _, n := range r.Stats.ByDecade {
		sum += n
	}
	if sum != 28 {
		t.Fatalf("decades sum %d", sum)
	}
}

func TestChartDeterministic(t *testing.T) {
	a, b := ChartSVG(), ChartSVG()
	if a != b || !strings.Contains(a, "1950s") || !strings.Contains(a, "#60a5fa") {
		t.Fatal("chart not deterministic/branded")
	}
}

func TestReadmesTrilingual(t *testing.T) {
	for _, f := range []string{"README.md", "README.pt-BR.md", "README.es.md"} {
		raw, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(f, err)
		}
		head := string(raw)
		if len(head) > 1200 {
			head = head[:1200]
		}
		for _, other := range []string{"README.md", "README.pt-BR.md", "README.es.md"} {
			if other != f && !strings.Contains(head, other) {
				t.Errorf("%s must link %s at top", f, other)
			}
		}
		if !strings.Contains(string(raw), "assets/demo.gif") || !strings.Contains(string(raw), "127.0.0.1:14120") {
			t.Errorf("%s missing demo.gif/port", f)
		}
	}
}
