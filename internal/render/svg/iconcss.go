package svg

import (
	"regexp"
	"strings"
)

var (
	idAttrRe   = regexp.MustCompile(`(\s)id=(?:"([^"]+)"|'([^']+)')`)
	hrefRe     = regexp.MustCompile(`(\s(?:xlink:)?href)=(?:"#([^"]+)"|'#([^']+)')`)
	urlRe      = regexp.MustCompile(`url\(\s*['"]?#([^'")\s]+)['"]?\s*\)`)
	styleElRe  = regexp.MustCompile(`(?s)(<style\b[^>]*>)(.*?)(</style>)`)
	idSelector = regexp.MustCompile(`#(-?[_a-zA-Z][-_a-zA-Z0-9]*)`)
)

// prefixIDs prefixes every ID an icon declares, and every reference to
// one, so icons embedded in the same document can't collide. Rules in the
// icon's <style> elements are scoped to scope, the CSS selector of the
// element that holds the icon, so they can't style other icons or the
// page around the diagram.
func prefixIDs(s, prefix, scope string) string {
	s = idAttrRe.ReplaceAllStringFunc(s, func(m string) string {
		g := idAttrRe.FindStringSubmatch(m)
		return g[1] + `id="` + prefix + g[2] + g[3] + `"`
	})
	s = hrefRe.ReplaceAllStringFunc(s, func(m string) string {
		g := hrefRe.FindStringSubmatch(m)
		return g[1] + `="#` + prefix + g[2] + g[3] + `"`
	})
	s = urlRe.ReplaceAllString(s, `url(#`+prefix+`$1)`)
	return styleElRe.ReplaceAllStringFunc(s, func(m string) string {
		g := styleElRe.FindStringSubmatch(m)
		return g[1] + scopeCSS(g[2], prefix, scope) + g[3]
	})
}

// scopeCSS rewrites a stylesheet so each rule only matches inside scope:
// every selector gets scope as its ancestor (a leading svg or :root, which
// named the icon's root, becomes scope itself), and #id selectors get the
// prefix the icon's IDs were given. At-rules that hold rules (@media,
// @supports) are scoped inside; other at-rules are kept as they are.
func scopeCSS(css, prefix, scope string) string {
	var b strings.Builder
	i := 0
	for i < len(css) {
		switch {
		case strings.HasPrefix(css[i:], "/*"):
			end := strings.Index(css[i+2:], "*/")
			if end < 0 {
				b.WriteString(css[i:])
				return b.String()
			}
			b.WriteString(css[i : i+2+end+2])
			i += 2 + end + 2
		case strings.HasPrefix(css[i:], "<![CDATA["), strings.HasPrefix(css[i:], "]]>"):
			n := len("]]>")
			if css[i] == '<' {
				n = len("<![CDATA[")
			}
			b.WriteString(css[i : i+n])
			i += n
		case css[i] == '}' || isSpace(css[i]):
			b.WriteByte(css[i])
			i++
		default:
			open := strings.IndexAny(css[i:], "{;")
			if open < 0 {
				b.WriteString(css[i:])
				return b.String()
			}
			head := css[i : i+open]
			if css[i+open] == ';' { // @import, @charset
				b.WriteString(css[i : i+open+1])
				i += open + 1
				continue
			}
			body, end := block(css, i+open)
			switch {
			case strings.HasPrefix(head, "@media"), strings.HasPrefix(head, "@supports"):
				b.WriteString(head + "{" + scopeCSS(body, prefix, scope) + "}")
			case strings.HasPrefix(head, "@"):
				b.WriteString(css[i:end])
			default:
				b.WriteString(scopeSelectors(head, prefix, scope) + "{" + body + "}")
			}
			i = end
		}
	}
	return b.String()
}

// block returns the text inside the braces opening at css[open] and the
// index just past the matching close brace.
func block(css string, open int) (body string, end int) {
	depth := 0
	for j := open; j < len(css); j++ {
		switch css[j] {
		case '{':
			depth++
		case '}':
			depth--
			if depth == 0 {
				return css[open+1 : j], j + 1
			}
		}
	}
	return css[open+1:], len(css)
}

// scopeSelectors scopes each selector of a comma-separated list.
func scopeSelectors(list, prefix, scope string) string {
	parts := splitTop(list, ',')
	for k, sel := range parts {
		lead := sel[:len(sel)-len(strings.TrimLeft(sel, " \t\r\n"))]
		sel = strings.TrimSpace(sel)
		sel = idSelector.ReplaceAllString(sel, "#"+prefix+"$1")
		switch rest, ok := cutRoot(sel); {
		case ok:
			sel = scope + rest
		default:
			sel = scope + " " + sel
		}
		parts[k] = lead + sel
	}
	return strings.Join(parts, ",")
}

// cutRoot removes a leading selector for the icon's own root element (svg
// or :root), returning what follows it.
func cutRoot(sel string) (string, bool) {
	for _, root := range []string{"svg", ":root"} {
		if rest, ok := strings.CutPrefix(sel, root); ok && (rest == "" || !isIdent(rest[0])) {
			return rest, true
		}
	}
	return "", false
}

// splitTop splits s at sep, ignoring separators inside parentheses or
// brackets (:is(a, b), [title="a,b"]).
func splitTop(s string, sep byte) []string {
	var parts []string
	depth, start := 0, 0
	for i := 0; i < len(s); i++ {
		switch s[i] {
		case '(', '[':
			depth++
		case ')', ']':
			depth--
		case sep:
			if depth == 0 {
				parts = append(parts, s[start:i])
				start = i + 1
			}
		}
	}
	return append(parts, s[start:])
}

func isSpace(c byte) bool { return c == ' ' || c == '\t' || c == '\n' || c == '\r' }

func isIdent(c byte) bool {
	return c == '-' || c == '_' || c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9'
}
