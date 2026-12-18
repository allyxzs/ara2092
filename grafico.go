package main

import (
	"fmt"
	"strings"
)

// chartSVG is deterministic: same demo result, byte-identical SVG.
func chartSVG(r Result) string {
	var b strings.Builder
	h := 90 + len(r.Items)*54
	fmt.Fprintf(&b, `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 860 %d" font-family="system-ui,sans-serif">`, h)
	fmt.Fprintf(&b, `<rect width="860" height="%d" rx="24" fill="#141008"/>`, h)
	b.WriteString(`<text x="36" y="48" fill="#fbbf24" font-size="26" font-weight="700">AI Music Futures Notebook — track scores</text>`)
	for i, it := range r.Items {
		y := 86 + i*54
		w := it.Score * 5.2
		fmt.Fprintf(&b, `<text x="36" y="%d" fill="#f4f4f5" font-size="17">%s</text>`, y+18, it.Name)
		fmt.Fprintf(&b, `<rect x="240" y="%d" width="520" height="22" rx="11" fill="#ffffff1a"/>`, y)
		fmt.Fprintf(&b, `<rect x="240" y="%d" width="%.1f" height="22" rx="11" fill="#fbbf24"/>`, y, w)
		fmt.Fprintf(&b, `<text x="772" y="%d" fill="#fbbf24" font-size="17" font-weight="700">%.1f</text>`, y+18, it.Score)
	}
	b.WriteString(`</svg>`)
	return b.String() + "\n"
}
