package main

import (
	"encoding/json"
	"fmt"
	"os"
	"sort"
)

func langArg(args []string) string {
	for i, a := range args {
		if a == "--lang" && i+1 < len(args) && (args[i+1] == "pt" || args[i+1] == "es") {
			return args[i+1]
		}
	}
	return "en"
}

func summaryOf(m Mission, lang string) string {
	switch lang {
	case "pt":
		return m.Summary.PT
	case "es":
		return m.Summary.ES
	}
	return m.Summary.EN
}

func printResult(r Result, lang string) {
	titles := map[string]string{
		"en": "ARA 1412 — Mission Timeline (demo, 2026-12-18)",
		"pt": "ARA 1412 — Linha do Tempo de Missões (demo, 2026-12-18)",
		"es": "ARA 1412 — Línea de Tiempo de Misiones (demo, 2026-12-18)",
	}
	fmt.Println(titles[lang])
	for _, m := range r.Missions {
		fmt.Printf("- %s  %-18s %-10s %-10s %-12s crew %d  %s\n",
			m.Launch, m.Name, m.Agency, m.Type, m.Destination, m.Crew, summaryOf(m, lang))
	}
	ag := make([]string, 0, len(r.Stats.ByAgency))
	for k := range r.Stats.ByAgency {
		ag = append(ag, k)
	}
	sort.Strings(ag)
	parts := ""
	for i, k := range ag {
		if i > 0 {
			parts += " · "
		}
		parts += fmt.Sprintf("%s %d", k, r.Stats.ByAgency[k])
	}
	fmt.Printf("%d missions · %d agencies (%s) · %d crewed · %d active · %d-%d (%d years)\n",
		r.Stats.Total, r.Stats.Agencies, parts, r.Stats.Crewed, r.Stats.Active,
		r.Stats.FirstYear, r.Stats.LastYear, r.Stats.SpanYears)
}

func main() {
	args := os.Args[1:]
	lang := langArg(args)
	cmd := "demo"
	if len(args) > 0 {
		cmd = args[0]
	}
	switch cmd {
	case "--version", "version":
		fmt.Println("ara1412 1.0.0")
	case "demo":
		printResult(Demo(), lang)
	case "explore", "explorar":
		if len(args) < 2 {
			fmt.Fprintln(os.Stderr, "usage: ara1412 explore exemplo/filtros.json")
			os.Exit(2)
		}
		raw, err := os.ReadFile(args[1])
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		var f Filter
		if err := json.Unmarshal(raw, &f); err != nil {
			fmt.Fprintln(os.Stderr, "invalid JSON:", err)
			os.Exit(1)
		}
		r, err := Explore(f)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		printResult(r, lang)
	case "grafico":
		out := "assets/grafico.svg"
		if len(args) > 1 {
			out = args[1]
		}
		if err := os.WriteFile(out, []byte(ChartSVG()), 0o644); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		fmt.Println("wrote", out)
	case "serve":
		if err := serve(); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	default:
		fmt.Fprintln(os.Stderr, "commands: demo | explore <file.json> | grafico [out.svg] | serve | --version  [--lang en|pt|es]")
		os.Exit(2)
	}
}
