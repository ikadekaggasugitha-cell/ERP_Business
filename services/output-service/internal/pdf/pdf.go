// Package pdf renders official output documents using a minimal pure-Go PDF
// writer (Helvetica, A4) with {{placeholder}} substitution from JSON payloads.
package pdf

import (
	"bytes"
	"encoding/json"
	"fmt"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

var placeholderRe = regexp.MustCompile(`\{\{\s*([A-Za-z0-9_.]+)\s*\}\}`)

const maxCharsPerLine = 92

// Render substitutes title/body templates with payload fields and returns the
// resolved title plus valid PDF 1.4 bytes.
func Render(titleTemplate, bodyTemplate string, payload []byte) (string, []byte) {
	var data map[string]any
	if len(payload) > 0 {
		_ = json.Unmarshal(payload, &data)
	}
	if data == nil {
		data = map[string]any{}
	}
	title := strings.TrimSpace(substitute(titleTemplate, data))
	if title == "" {
		title = "Output Document"
	}
	body := bodyTemplate
	if strings.TrimSpace(body) == "" {
		body = defaultBody(data)
	}
	text := substitute(body, data)

	lines := []pdfLine{{text: title, size: 16}}
	for _, raw := range strings.Split(text, "\n") {
		for _, wrapped := range wrap(raw, maxCharsPerLine) {
			lines = append(lines, pdfLine{text: wrapped, size: 11})
		}
	}

	return title, buildPDF(lines)
}

func defaultBody(data map[string]any) string {
	keys := make([]string, 0, len(data))
	for k := range data {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	var b strings.Builder
	for _, k := range keys {
		fmt.Fprintf(&b, "%s: %s\n", k, valueString(data[k]))
	}
	if b.Len() == 0 {
		b.WriteString("(no data)\n")
	}
	return b.String()
}

func substitute(tpl string, data map[string]any) string {
	return placeholderRe.ReplaceAllStringFunc(tpl, func(m string) string {
		key := placeholderRe.FindStringSubmatch(m)[1]
		return valueString(lookup(data, key))
	})
}

func lookup(data map[string]any, path string) any {
	var cur any = data
	for _, seg := range strings.Split(path, ".") {
		m, ok := cur.(map[string]any)
		if !ok {
			return nil
		}
		cur, ok = m[seg]
		if !ok {
			return nil
		}
	}
	return cur
}

func valueString(v any) string {
	switch x := v.(type) {
	case nil:
		return ""
	case string:
		return x
	case float64:
		return strconv.FormatFloat(x, 'f', -1, 64)
	case bool:
		return strconv.FormatBool(x)
	default:
		b, err := json.Marshal(x)
		if err != nil {
			return ""
		}
		return string(b)
	}
}

func wrap(s string, limit int) []string {
	s = strings.TrimRight(s, "\r")
	if len([]rune(s)) <= limit {
		return []string{s}
	}
	var out []string
	runes := []rune(s)
	for len(runes) > limit {
		cut := limit
		for i := limit; i > limit/2; i-- {
			if runes[i] == ' ' {
				cut = i
				break
			}
		}
		out = append(out, string(runes[:cut]))
		runes = runes[cut:]
		if len(runes) > 0 && runes[0] == ' ' {
			runes = runes[1:]
		}
	}
	if len(runes) > 0 {
		out = append(out, string(runes))
	}
	return out
}

func escapeText(s string) string {
	var b strings.Builder
	for _, r := range s {
		var c byte
		switch {
		case r == '\\' || r == '(' || r == ')':
			b.WriteByte('\\')
			c = byte(r)
		case r >= 32 && r <= 126:
			c = byte(r)
		case r >= 160 && r <= 255:
			c = byte(r)
		default:
			c = '?'
		}
		b.WriteByte(c)
	}
	return b.String()
}

type pdfLine struct {
	text string
	size int
}

func buildPDF(lines []pdfLine) []byte {
	const (
		pageW   = 595
		pageH   = 842
		marginX = 50
		topY    = 790
		bottomY = 50
	)
	// Paginate lines.
	pages := [][]pdfLine{}
	var cur []pdfLine
	y := topY
	for _, ln := range lines {
		step := ln.size + 6
		if y < bottomY && len(cur) > 0 {
			pages = append(pages, cur)
			cur = nil
			y = topY
		}
		cur = append(cur, ln)
		y -= step
	}
	if len(cur) > 0 || len(pages) == 0 {
		pages = append(pages, cur)
	}

	n := len(pages)
	fontObj := 3 + 2*n
	kids := make([]string, n)
	for i := range pages {
		kids[i] = fmt.Sprintf("%d 0 R", 4+2*i)
	}
	objects := make([]string, 0, 3+2*n)
	objects = append(objects,
		"<< /Type /Catalog /Pages 2 0 R >>",
		fmt.Sprintf("<< /Type /Pages /Kids [%s] /Count %d >>", strings.Join(kids, " "), n),
	)
	for i, pageLines := range pages {
		var content bytes.Buffer
		y := topY
		for _, ln := range pageLines {
			fmt.Fprintf(&content, "BT /F1 %d Tf %d %d Td (%s) Tj ET\n", ln.size, marginX, y, escapeText(ln.text))
			y -= ln.size + 6
		}
		_ = pageW
		stream := content.String()
		objects = append(objects,
			fmt.Sprintf("<< /Length %d >>\nstream\n%sendstream", len(stream), stream),
			fmt.Sprintf("<< /Type /Page /Parent 2 0 R /MediaBox [0 0 %d %d] /Resources << /Font << /F1 %d 0 R >> >> /Contents %d 0 R >>", pageW, pageH, fontObj, 3+2*i),
		)
	}
	objects = append(objects, "<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica /Encoding /WinAnsiEncoding >>")

	var out bytes.Buffer
	out.WriteString("%PDF-1.4\n%\xE2\xE3\xCF\xD3\n")
	offsets := make([]int, len(objects)+1)
	for i, obj := range objects {
		offsets[i+1] = out.Len()
		fmt.Fprintf(&out, "%d 0 obj\n%s\nendobj\n", i+1, obj)
	}
	xref := out.Len()
	fmt.Fprintf(&out, "xref\n0 %d\n", len(objects)+1)
	out.WriteString("0000000000 65535 f \n")
	for i := 1; i <= len(objects); i++ {
		fmt.Fprintf(&out, "%010d 00000 n \n", offsets[i])
	}
	fmt.Fprintf(&out, "trailer\n<< /Size %d /Root 1 0 R >>\nstartxref\n%d\n%%%%EOF\n", len(objects)+1, xref)
	return out.Bytes()
}
