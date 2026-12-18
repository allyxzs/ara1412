// ARA 1412 — Mission Timeline: landmark space missions across agencies
// and eras. Local-first, private, Go standard library only.
package main

import (
	"fmt"
	"sort"
	"strings"
)

// Summary carries the mission blurb in the three interface languages.
type Summary struct {
	EN string `json:"en"`
	PT string `json:"pt"`
	ES string `json:"es"`
}

// Mission is one landmark mission in the curated catalog.
type Mission struct {
	Name        string  `json:"name"`
	Agency      string  `json:"agency"`
	Launch      string  `json:"launch"` // YYYY-MM-DD
	Type        string  `json:"type"`   // crewed|robotic|station|telescope
	Destination string  `json:"destination"`
	Crew        int     `json:"crew"`
	Status      string  `json:"status"` // active|completed
	Summary     Summary `json:"summary"`
}

// Year extracts the launch year.
func (m Mission) Year() int {
	y := 0
	fmt.Sscanf(m.Launch, "%d", &y)
	return y
}

// EraOf classifies a launch year into the four timeline eras.
func EraOf(year int) string {
	switch {
	case year <= 1969:
		return "dawn"
	case year <= 1989:
		return "expansion"
	case year <= 2009:
		return "stations"
	default:
		return "renaissance"
	}
}

// Catalog returns the curated missions sorted by launch date.
func Catalog() []Mission {
	ms := append([]Mission(nil), catalog...)
	sort.SliceStable(ms, func(i, j int) bool { return ms[i].Launch < ms[j].Launch })
	return ms
}

// Filter selects missions. Empty fields match everything.
type Filter struct {
	Agency   string `json:"agency"`
	Type     string `json:"type"`
	Era      string `json:"era"`
	Query    string `json:"query"`
	FromYear int    `json:"from_year"`
	ToYear   int    `json:"to_year"`
}

// Stats aggregates a mission set.
type Stats struct {
	Total     int            `json:"total"`
	Crewed    int            `json:"crewed"`
	Active    int            `json:"active"`
	Agencies  int            `json:"agencies"`
	FirstYear int            `json:"first_year"`
	LastYear  int            `json:"last_year"`
	SpanYears int            `json:"span_years"`
	ByAgency  map[string]int `json:"by_agency"`
	ByType    map[string]int `json:"by_type"`
	ByEra     map[string]int `json:"by_era"`
	ByDecade  map[string]int `json:"by_decade"`
}

// Result is the explore/demo payload.
type Result struct {
	ReferenceDate string    `json:"reference_date"`
	Missions      []Mission `json:"missions"`
	Stats         Stats     `json:"stats"`
}

var validTypes = map[string]bool{"crewed": true, "robotic": true, "station": true, "telescope": true}
var validEras = map[string]bool{"dawn": true, "expansion": true, "stations": true, "renaissance": true}

// Explore validates the filter and returns matching missions plus stats.
func Explore(f Filter) (Result, error) {
	if f.Type != "" && !validTypes[f.Type] {
		return Result{}, fmt.Errorf("unknown type %q (crewed|robotic|station|telescope)", f.Type)
	}
	if f.Era != "" && !validEras[f.Era] {
		return Result{}, fmt.Errorf("unknown era %q (dawn|expansion|stations|renaissance)", f.Era)
	}
	if f.FromYear != 0 && f.ToYear != 0 && f.FromYear > f.ToYear {
		return Result{}, fmt.Errorf("from_year %d is after to_year %d", f.FromYear, f.ToYear)
	}
	agencies := map[string]bool{}
	for _, m := range catalog {
		agencies[m.Agency] = true
	}
	if f.Agency != "" && !agencies[f.Agency] {
		return Result{}, fmt.Errorf("unknown agency %q", f.Agency)
	}
	q := strings.ToLower(strings.TrimSpace(f.Query))
	var out []Mission
	for _, m := range Catalog() {
		if f.Agency != "" && m.Agency != f.Agency {
			continue
		}
		if f.Type != "" && m.Type != f.Type {
			continue
		}
		if f.Era != "" && EraOf(m.Year()) != f.Era {
			continue
		}
		if f.FromYear != 0 && m.Year() < f.FromYear {
			continue
		}
		if f.ToYear != 0 && m.Year() > f.ToYear {
			continue
		}
		if q != "" && !strings.Contains(strings.ToLower(m.Name+" "+m.Agency+" "+m.Destination), q) {
			continue
		}
		out = append(out, m)
	}
	if out == nil {
		out = []Mission{}
	}
	return Result{ReferenceDate: "2026-12-18", Missions: out, Stats: ComputeStats(out)}, nil
}

// ComputeStats aggregates missions (empty set yields zero stats).
func ComputeStats(ms []Mission) Stats {
	s := Stats{ByAgency: map[string]int{}, ByType: map[string]int{}, ByEra: map[string]int{}, ByDecade: map[string]int{}}
	ag := map[string]bool{}
	for _, m := range ms {
		s.Total++
		if m.Type == "crewed" {
			s.Crewed++
		}
		if m.Status == "active" {
			s.Active++
		}
		ag[m.Agency] = true
		s.ByAgency[m.Agency]++
		s.ByType[m.Type]++
		s.ByEra[EraOf(m.Year())]++
		s.ByDecade[fmt.Sprintf("%ds", m.Year()/10*10)]++
		if s.FirstYear == 0 || m.Year() < s.FirstYear {
			s.FirstYear = m.Year()
		}
		if m.Year() > s.LastYear {
			s.LastYear = m.Year()
		}
	}
	s.Agencies = len(ag)
	if s.Total > 0 {
		s.SpanYears = s.LastYear - s.FirstYear
	}
	return s
}

// Demo is the deterministic offline demo: the full catalog.
func Demo() Result {
	r, _ := Explore(Filter{})
	return r
}

var catalog = []Mission{
	{"Sputnik 1", "USSR", "1957-10-04", "robotic", "earth-orbit", 0, "completed", Summary{"First artificial satellite; its beep opened the space age.", "Primeiro satélite artificial; seu bip abriu a era espacial.", "Primer satélite artificial; su bip abrió la era espacial."}},
	{"Explorer 1", "NASA", "1958-01-31", "robotic", "earth-orbit", 0, "completed", Summary{"First US satellite; detected the Van Allen radiation belts.", "Primeiro satélite dos EUA; detectou os cinturões de Van Allen.", "Primer satélite de EE. UU.; detectó los cinturones de Van Allen."}},
	{"Vostok 1", "USSR", "1961-04-12", "crewed", "earth-orbit", 1, "completed", Summary{"Yuri Gagarin became the first human in space.", "Yuri Gagarin tornou-se o primeiro humano no espaço.", "Yuri Gagarin se convirtió en el primer humano en el espacio."}},
	{"Mercury-Atlas 6", "NASA", "1962-02-20", "crewed", "earth-orbit", 1, "completed", Summary{"John Glenn orbited Earth three times, first American in orbit.", "John Glenn orbitou a Terra três vezes, primeiro americano em órbita.", "John Glenn orbitó la Tierra tres veces, primer estadounidense en órbita."}},
	{"Gemini 4", "NASA", "1965-06-03", "crewed", "earth-orbit", 2, "completed", Summary{"Ed White performed the first American spacewalk.", "Ed White fez a primeira caminhada espacial americana.", "Ed White realizó la primera caminata espacial estadounidense."}},
	{"Apollo 8", "NASA", "1968-12-21", "crewed", "moon", 3, "completed", Summary{"First crew to orbit the Moon and see Earthrise.", "Primeira tripulação a orbitar a Lua e ver o nascer da Terra.", "Primera tripulación en orbitar la Luna y ver el amanecer terrestre."}},
	{"Apollo 11", "NASA", "1969-07-16", "crewed", "moon", 3, "completed", Summary{"First humans landed on the Moon, 20 July 1969.", "Primeiros humanos pousaram na Lua, em 20 de julho de 1969.", "Los primeros humanos aterrizaron en la Luna, el 20 de julio de 1969."}},
	{"Salyut 1", "USSR", "1971-04-19", "station", "earth-orbit", 0, "completed", Summary{"The first space station ever launched.", "A primeira estação espacial já lançada.", "La primera estación espacial jamás lanzada."}},
	{"Pioneer 10", "NASA", "1972-03-03", "robotic", "outer", 0, "completed", Summary{"First probe through the asteroid belt and past Jupiter.", "Primeira sonda a cruzar o cinturão de asteroides e passar por Júpiter.", "Primera sonda en cruzar el cinturón de asteroides y pasar Júpiter."}},
	{"Viking 1", "NASA", "1975-08-20", "robotic", "mars", 0, "completed", Summary{"First successful Mars landing and surface photos.", "Primeiro pouso bem-sucedido em Marte, com fotos da superfície.", "Primer aterrizaje exitoso en Marte, con fotos de la superficie."}},
	{"Voyager 1", "NASA", "1977-09-05", "robotic", "deep", 0, "active", Summary{"Farthest human-made object, now in interstellar space.", "Objeto humano mais distante, hoje no espaço interestelar.", "Objeto humano más lejano, hoy en el espacio interestelar."}},
	{"STS-1 Columbia", "NASA", "1981-04-12", "crewed", "earth-orbit", 2, "completed", Summary{"First flight of the Space Shuttle program.", "Primeiro voo do programa do ônibus espacial.", "Primer vuelo del programa del transbordador espacial."}},
	{"Mir", "USSR", "1986-02-20", "station", "earth-orbit", 0, "completed", Summary{"First modular station, core of long-duration stays.", "Primeira estação modular, núcleo das estadias longas.", "Primera estación modular, núcleo de las estancias largas."}},
	{"Galileo", "NASA", "1989-10-18", "robotic", "outer", 0, "completed", Summary{"First Jupiter orbiter and atmospheric probe.", "Primeiro orbitador de Júpiter, com sonda atmosférica.", "Primer orbitador de Júpiter, con sonda atmosférica."}},
	{"Hubble", "NASA", "1990-04-24", "telescope", "earth-orbit", 0, "active", Summary{"Space telescope that rewrote astronomy textbooks.", "Telescópio espacial que reescreveu os livros de astronomia.", "Telescopio espacial que reescribió los libros de astronomía."}},
	{"Cassini-Huygens", "ESA", "1997-10-15", "robotic", "outer", 0, "completed", Summary{"Saturn orbiter; Huygens landed on Titan.", "Orbitador de Saturno; a Huygens pousou em Titã.", "Orbitador de Saturno; Huygens aterrizó en Titán."}},
	{"ISS (Zarya)", "Roscosmos", "1998-11-20", "station", "earth-orbit", 0, "active", Summary{"First module of the International Space Station.", "Primeiro módulo da Estação Espacial Internacional.", "Primer módulo de la Estación Espacial Internacional."}},
	{"Hayabusa", "JAXA", "2003-05-09", "robotic", "asteroid", 0, "completed", Summary{"First asteroid sample return to Earth.", "Primeira coleta de amostras de asteroide trazida à Terra.", "Primera muestra de asteroide traída a la Tierra."}},
	{"Rosetta", "ESA", "2004-03-02", "robotic", "asteroid", 0, "completed", Summary{"First comet orbiter; Philae landed on 67P.", "Primeiro orbitador de cometa; a Philae pousou no 67P.", "Primer orbitador de cometa; Philae aterrizó en 67P."}},
	{"New Horizons", "NASA", "2006-01-19", "robotic", "outer", 0, "active", Summary{"First Pluto flyby, then onward into the Kuiper Belt.", "Primeiro sobrevoo de Plutão, depois rumo ao Cinturão de Kuiper.", "Primer sobrevuelo de Plutón, luego hacia el cinturón de Kuiper."}},
	{"Curiosity", "NASA", "2011-11-26", "robotic", "mars", 0, "active", Summary{"Car-sized rover exploring Gale Crater since 2012.", "Rover do tamanho de um carro explorando a cratera Gale desde 2012.", "Róver del tamaño de un coche explorando el cráter Gale desde 2012."}},
	{"Parker Solar Probe", "NASA", "2018-08-12", "robotic", "sun", 0, "active", Summary{"Closest and fastest human-made object to the Sun.", "Objeto humano mais próximo e rápido em relação ao Sol.", "Objeto humano más cercano y rápido respecto al Sol."}},
	{"Chang'e 4", "CNSA", "2018-12-07", "robotic", "moon", 0, "completed", Summary{"First landing on the far side of the Moon.", "Primeiro pouso no lado oculto da Lua.", "Primer aterrizaje en la cara oculta de la Luna."}},
	{"Perseverance", "NASA", "2020-07-30", "robotic", "mars", 0, "active", Summary{"Mars rover caching samples; carried the Ingenuity helicopter.", "Rover em Marte guardando amostras; levou o helicóptero Ingenuity.", "Róver en Marte guardando muestras; llevó el helicóptero Ingenuity."}},
	{"JWST", "NASA", "2021-12-25", "telescope", "deep", 0, "active", Summary{"Infrared observatory seeing the first galaxies.", "Observatório infravermelho que vê as primeiras galáxias.", "Observatorio infrarrojo que ve las primeras galaxias."}},
	{"Artemis I", "NASA", "2022-11-16", "robotic", "moon", 0, "completed", Summary{"Uncrewed Orion loop around the Moon.", "Voo não tripulado da Orion ao redor da Lua.", "Vuelo no tripulado de Orión alrededor de la Luna."}},
	{"Chandrayaan-3", "ISRO", "2023-07-14", "robotic", "moon", 0, "completed", Summary{"First landing near the lunar south pole.", "Primeiro pouso perto do polo sul lunar.", "Primer aterrizaje cerca del polo sur lunar."}},
	{"Europa Clipper", "NASA", "2024-10-14", "robotic", "outer", 0, "active", Summary{"En route to Jupiter's ocean moon Europa.", "A caminho de Europa, a lua oceânica de Júpiter.", "En ruta hacia Europa, la luna oceánica de Júpiter."}},
}
