package main

import (
	"fmt"
	"strings"
)

// ChartSVG: preservation score per demo record, attention first. Deterministic.
func ChartSVG() string {
	s, _ := Audit(DemoRecords())
	var b strings.Builder
	h := 130 + len(s.Items)*64
	fmt.Fprintf(&b, "<svg xmlns=\"http://www.w3.org/2000/svg\" viewBox=\"0 0 760 %d\" font-family=\"sans-serif\"><rect width=\"760\" height=\"%d\" rx=\"24\" fill=\"#04101e\"/><text x=\"40\" y=\"52\" fill=\"#eaf6ff\" font-size=\"24\" font-weight=\"800\">ARA 1372 — preservation scores (fictional demo)</text>", h, h)
	for i, it := range s.Items {
		y := 90 + i*64
		w := it.Score * 520 / 100
		title := strings.NewReplacer("&", "&amp;", "<", "&lt;").Replace(it.Title)
		fmt.Fprintf(&b, "<text x=\"40\" y=\"%d\" fill=\"#a9c8e8\" font-size=\"15\">%s</text><rect x=\"40\" y=\"%d\" width=\"%d\" height=\"26\" rx=\"13\" fill=\"#38bdf8\"/><text x=\"%d\" y=\"%d\" fill=\"#eaf6ff\" font-size=\"15\" font-weight=\"700\">%d/100</text>",
			y, title, y+10, w, 52+w, y+29, it.Score)
	}
	b.WriteString("</svg>\n")
	return b.String()
}
