package svg

import "testing"

func TestScopeCSS(t *testing.T) {
	for _, c := range []struct{ in, want string }{
		{`.cls-1{fill:red}`, `#s .cls-1{fill:red}`},
		{`.a, .b > path{fill:#fff}`, `#s .a, #s .b > path{fill:#fff}`},
		{`#dot{fill:red}`, `#s #p-dot{fill:red}`},
		{`svg{color:red} svg .a{x:1} svgx{y:2}`, `#s{color:red} #s .a{x:1} #s svgx{y:2}`},
		{`:root{--c:red}`, `#s{--c:red}`},
		{`text{font:serif}`, `#s text{font:serif}`},
		{`/* .x{} */ .a{fill:red}`, `/* .x{} */ #s .a{fill:red}`},
		{`<![CDATA[ .a{fill:red} ]]>`, `<![CDATA[ #s .a{fill:red} ]]>`},
		{`@media (prefers-color-scheme: dark){.a{fill:#000}}`, `@media (prefers-color-scheme: dark){#s .a{fill:#000}}`},
		{`@font-face{font-family:X;src:url(x.woff)} .a{y:1}`, `@font-face{font-family:X;src:url(x.woff)} #s .a{y:1}`},
		{`@import "x.css"; .a{y:1}`, `@import "x.css"; #s .a{y:1}`},
		{`:is(.a, .b) path{y:1}`, `#s :is(.a, .b) path{y:1}`},
	} {
		if got := scopeCSS(c.in, "p-", "#s"); got != c.want {
			t.Errorf("scopeCSS(%q)\n got %q\nwant %q", c.in, got, c.want)
		}
	}
}

func TestPrefixIDsQuotes(t *testing.T) {
	in := `<g id='a'><use href='#a'/><use xlink:href="#a"/><rect data-id="keep" fill="url(#a)"/></g>`
	want := `<g id="p-a"><use href="#p-a"/><use xlink:href="#p-a"/><rect data-id="keep" fill="url(#p-a)"/></g>`
	if got := prefixIDs(in, "p-", "#s"); got != want {
		t.Errorf("got  %s\nwant %s", got, want)
	}
}
