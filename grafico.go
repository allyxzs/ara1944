package main

import (
	"fmt"
	"strings"
)

var graficoTitle = "Average dish minutes by region"
var graficoSeries = []struct {
	label string
	value float64
}{{"north", 150}, {"northeast", 73.3}, {"central-west", 81.7}, {"southeast", 101.7}, {"south", 158.3}}

func graficoSVG() string {
	const width, labelW, barH, gap, top = 720, 170, 34, 14, 56
	height := top + len(graficoSeries)*(barH+gap) + 18
	peak := 0.0
	for _, s := range graficoSeries {
		if s.value > peak {
			peak = s.value
		}
	}
	var b strings.Builder
	fmt.Fprintf(&b, "<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"%d\" height=\"%d\" viewBox=\"0 0 %d %d\">\n", width, height, width, height)
	fmt.Fprintf(&b, "<rect width=\"%d\" height=\"%d\" fill=\"#0b0f17\"/>\n", width, height)
	fmt.Fprintf(&b, "<text x=\"24\" y=\"34\" font-family=\"sans-serif\" font-size=\"20\" font-weight=\"bold\" fill=\"#e8edf5\">%s</text>\n", graficoTitle)
	for i, s := range graficoSeries {
		y := top + i*(barH+gap)
		bw := float64(width-labelW-90) * s.value / peak
		fmt.Fprintf(&b, "<text x=\"24\" y=\"%d\" font-family=\"sans-serif\" font-size=\"15\" fill=\"#9fb0c7\">%s</text>\n", y+22, s.label)
		fmt.Fprintf(&b, "<rect x=\"%d\" y=\"%d\" width=\"%.1f\" height=\"%d\" rx=\"8\" fill=\"#a78bfa\"/>\n", labelW, y, bw, barH)
		fmt.Fprintf(&b, "<text x=\"%.1f\" y=\"%d\" font-family=\"sans-serif\" font-size=\"15\" font-weight=\"bold\" fill=\"#e8edf5\">%s</text>\n", float64(labelW)+bw+10, y+22, fmtNum(s.value))
	}
	b.WriteString("</svg>\n")
	return b.String()
}

func fmtNum(v float64) string {
	if v == float64(int64(v)) {
		return fmt.Sprintf("%d", int64(v))
	}
	return fmt.Sprintf("%.1f", v)
}
