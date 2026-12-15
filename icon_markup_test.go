package diagram_test

import (
	"bytes"
	"encoding/xml"
	"io"
	"strings"
	"testing"

	"github.com/grindlemire/diagram"
	"github.com/grindlemire/diagram/icons"
)

// boundPrefixes fails t if any element or attribute in doc uses a namespace
// prefix that no enclosing element declares, which makes a standalone SVG
// file fail to parse.
func boundPrefixes(t *testing.T, doc []byte) {
	t.Helper()
	dec := xml.NewDecoder(bytes.NewReader(doc))
	var scopes []map[string]bool
	declared := func(p string) bool {
		if p == "" || p == "xmlns" || p == "xml" {
			return true
		}
		for i := len(scopes) - 1; i >= 0; i-- {
			if scopes[i][p] {
				return true
			}
		}
		return false
	}
	for {
		tok, err := dec.RawToken()
		if err == io.EOF {
			return
		}
		if err != nil {
			t.Fatal(err)
		}
		switch tok := tok.(type) {
		case xml.StartElement:
			scope := map[string]bool{}
			for _, a := range tok.Attr {
				if a.Name.Space == "xmlns" {
					scope[a.Name.Local] = true
				}
			}
			scopes = append(scopes, scope)
			if !declared(tok.Name.Space) {
				t.Errorf("element %s:%s uses an undeclared prefix", tok.Name.Space, tok.Name.Local)
			}
			for _, a := range tok.Attr {
				if !declared(a.Name.Space) {
					t.Errorf("attribute %s:%s on <%s> uses an undeclared prefix", a.Name.Space, a.Name.Local, tok.Name.Local)
				}
			}
		case xml.EndElement:
			scopes = scopes[:len(scopes)-1]
		}
	}
}

func TestIconNamespacesStayDeclared(t *testing.T) {
	ic, err := icons.FromSVG(strings.NewReader(`<svg xmlns="http://www.w3.org/2000/svg"
		xmlns:xlink="http://www.w3.org/1999/xlink"
		xmlns:sodipodi="http://sodipodi.sourceforge.net/DTD/sodipodi-0.dtd"
		viewBox="0 0 24 24" sodipodi:docname="logo.svg">
		<defs><circle id="dot" cx="12" cy="12" r="6"/></defs>
		<sodipodi:namedview pagecolor="#ffffff"/>
		<use xlink:href="#dot" fill="#336699"/>
	</svg>`))
	if err != nil {
		t.Fatal(err)
	}
	d := diagram.New("Namespaces")
	d.Node("Service", diagram.Icon(ic))
	var buf bytes.Buffer
	if err := d.RenderSVG(&buf); err != nil {
		t.Fatal(err)
	}
	boundPrefixes(t, buf.Bytes())
	if !strings.Contains(buf.String(), `xlink:href="#_icon-1-dot"`) {
		t.Errorf("the icon's xlink:href lost its prefixed ID:\n%s", buf.String())
	}
}

func TestIconStylesStayInTheirIcon(t *testing.T) {
	icon := func(colour string) *icons.Icon {
		ic, err := icons.FromSVG(strings.NewReader(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24">
			<style>.cls-1{fill:` + colour + `} text{font-family:serif}</style>
			<rect class="cls-1" width="24" height="24"/>
		</svg>`))
		if err != nil {
			t.Fatal(err)
		}
		return ic
	}
	d := diagram.New("Styles")
	d.Node("Red", diagram.Icon(icon("red")))
	d.Node("Blue", diagram.Icon(icon("blue")))
	var buf bytes.Buffer
	if err := d.RenderSVG(&buf); err != nil {
		t.Fatal(err)
	}
	out := buf.String()
	for _, want := range []string{
		`#_icon-1 .cls-1{fill:red}`, `#_icon-1 text{font-family:serif}`,
		`#_icon-2 .cls-1{fill:blue}`,
	} {
		if !strings.Contains(out, want) {
			t.Errorf("output lacks %q", want)
		}
	}
	if strings.Contains(out, "<style>.cls-1") {
		t.Error("an icon's stylesheet is not scoped to its symbol")
	}
}
