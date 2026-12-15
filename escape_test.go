package diagram_test

import (
	"bytes"
	"encoding/xml"
	"io"
	"testing"

	"github.com/grindlemire/diagram"
)

// Control characters, which XML can't hold, must not make
// an output file unreadable.
func TestControlCharactersStayWellFormed(t *testing.T) {
	d := diagram.New("T\x01itle")
	a := d.Node("A\x02<&>\"", diagram.Desc("line\x1fone\nline two"), diagram.Tooltip("tip\x03"))
	g := d.Column("Group\x0b")
	b := g.Node("B")
	d.Connect(a, b, diagram.Label("calls\x07"))

	for name, render := range map[string]func(io.Writer) error{
		"svg":    func(w io.Writer) error { return d.RenderSVG(w) },
		"drawio": func(w io.Writer) error { return d.RenderDrawio(w) },
	} {
		var buf bytes.Buffer
		if err := render(&buf); err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		dec := xml.NewDecoder(&buf)
		for {
			_, err := dec.Token()
			if err == io.EOF {
				break
			}
			if err != nil {
				t.Errorf("%s is not well-formed XML: %v", name, err)
				break
			}
		}
	}
}
