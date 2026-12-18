package main

import (
	"fmt"
	"sort"
	"strings"
)

// ChartSVG renders missions per decade (blue bars) with the crewed share
// marked, deterministic byte-for-byte.
func ChartSVG() string {
	r := Demo()
	decades := make([]string, 0, len(r.Stats.ByDecade))
	for d := range r.Stats.ByDecade {
		decades = append(decades, d)
	}
	sort.Strings(decades)
	crewed := map[string]int{}
	max := 1
	for _, m := range r.Missions {
		if m.Type == "crewed" {
			crewed[fmt.Sprintf("%ds", m.Year()/10*10)]++
		}
	}
	for _, d := range decades {
		if r.Stats.ByDecade[d] > max {
			max = r.Stats.ByDecade[d]
		}
	}
	var b strings.Builder
	b.WriteString(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 880 460" role="img" aria-label="Landmark missions per decade">` + "\n")
	b.WriteString(`<rect width="880" height="460" fill="#070d1f"/><text x="40" y="46" font-family="monospace" font-size="23" font-weight="700" fill="#eaf2ff">ARA 1412 — Mission Timeline · missions per decade</text>` + "\n")
	b.WriteString(`<text x="40" y="72" font-family="monospace" font-size="14" fill="#93b8e8">28 landmark missions, 1957–2024 · light cap = crewed</text>` + "\n")
	slot := 760.0 / float64(len(decades))
	for i, d := range decades {
		n := r.Stats.ByDecade[d]
		h := float64(n) / float64(max) * 270
		x := 60 + float64(i)*slot + slot*0.18
		w := slot * 0.64
		y := 390 - h
		b.WriteString(fmt.Sprintf(`<rect x="%.1f" y="%.1f" width="%.1f" height="%.1f" rx="10" fill="#60a5fa"/>`, x, y, w, h))
		if c := crewed[d]; c > 0 {
			ch := float64(c) / float64(max) * 270
			b.WriteString(fmt.Sprintf(`<rect x="%.1f" y="%.1f" width="%.1f" height="%.1f" rx="10" fill="#dbeafe"/>`, x, 390-ch, w, ch))
		}
		b.WriteString(fmt.Sprintf(`<text x="%.1f" y="%.1f" font-family="monospace" font-size="19" font-weight="700" fill="#ffffff" text-anchor="middle">%d</text>`, x+w/2, y-10, n))
		b.WriteString(fmt.Sprintf(`<text x="%.1f" y="420" font-family="monospace" font-size="15" fill="#b9d4f5" text-anchor="middle">%s</text>`+"\n", x+w/2, d))
	}
	b.WriteString(`<line x1="40" y1="390" x2="840" y2="390" stroke="#33507e" stroke-width="2"/></svg>` + "\n")
	return b.String()
}
