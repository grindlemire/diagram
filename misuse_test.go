package diagram_test

import (
	"bytes"
	"io"
	"math"
	"strings"
	"testing"

	"github.com/grindlemire/diagram"
	"github.com/grindlemire/diagram/icons/generic"
)

// Options that would silently do nothing are reported instead.
func TestOptionMisuseIsAnError(t *testing.T) {
	for _, c := range []struct {
		name  string
		build func(d *diagram.Diagram)
		want  string
	}{
		{"Size on a Person", func(d *diagram.Diagram) {
			d.Node("User", diagram.Person, diagram.Size(300, 200))
		}, `node "User": Size doesn't apply to a Person or an icon-only node`},
		{"Size before IconOnly", func(d *diagram.Diagram) {
			d.Node("API", diagram.Size(300, 200), diagram.Icon(generic.Activity), diagram.IconOnly)
		}, `node "API": Size doesn't apply to a Person or an icon-only node`},
		{"Gap on a Canvas", func(d *diagram.Diagram) {
			d.Canvas("C", diagram.Gap(10))
		}, `canvas "C": Gap doesn't apply to a Canvas`},
		{"Alignment on a Canvas", func(d *diagram.Diagram) {
			d.Canvas("C", diagram.AlignEnd)
		}, `canvas "C": alignment doesn't apply to a Canvas`},
		{"bad Shape", func(d *diagram.Diagram) {
			d.Node("A", diagram.Shape(200))
		}, `node "A": Shape(200): not a shape`},
		{"bad IconPlacement", func(d *diagram.Diagram) {
			d.Node("A", diagram.IconPlacement(9))
		}, `node "A": IconPlacement(9): not a placement`},
		{"bad Alignment", func(d *diagram.Diagram) {
			d.Row("R", diagram.Alignment(77))
		}, `row "R": Alignment(77): not an alignment`},
		{"bad Justify", func(d *diagram.Diagram) {
			d.Row("R", diagram.Justify(9))
		}, `row "R": Justify(9): not a justification`},
		{"bad LabelAt", func(d *diagram.Diagram) {
			d.Connect(d.Node("A"), d.Node("B"), diagram.LabelAt(9))
		}, `LabelAt(9): not a position`},
		{"bad Head", func(d *diagram.Diagram) {
			d.Connect(d.Node("A"), d.Node("B"), diagram.Head(99))
		}, `Head(99): not an arrowhead`},
		{"bad Tail", func(d *diagram.Diagram) {
			d.Connect(d.Node("A"), d.Node("B"), diagram.Tail(0))
		}, `Tail(0): not an arrowhead`},
	} {
		t.Run(c.name, func(t *testing.T) {
			d := diagram.New("t")
			c.build(d)
			err := d.Validate()
			if err == nil || !strings.Contains(err.Error(), c.want) {
				t.Errorf("Validate() = %v, want an error containing %q", err, c.want)
			}
		})
	}
}

func TestUniformAppliesToACanvas(t *testing.T) {
	d := diagram.New("t")
	c := d.Canvas("C", diagram.Uniform)
	c.Node("A", 0, 0)
	c.Node("A much longer label", 300, 0)
	if err := d.Validate(); err != nil {
		t.Fatal(err)
	}
}

func TestBadRenderOptionsAreErrors(t *testing.T) {
	d := diagram.New("t")
	d.Node("A")
	for _, c := range []struct {
		name   string
		render func() error
		want   string
	}{
		{"Margin NaN", func() error { return d.RenderSVG(io.Discard, diagram.Margin(math.NaN())) }, "Margin(NaN): want a finite, non-negative number"},
		{"Margin Inf", func() error { return d.RenderSVG(io.Discard, diagram.Margin(math.Inf(1))) }, "Margin(+Inf)"},
		{"Scale Inf", func() error { return d.RenderPNG(io.Discard, diagram.Scale(math.Inf(1))) }, "Scale(+Inf): want a finite, positive number"},
		{"WithTheme nil", func() error { return d.RenderSVG(io.Discard, diagram.WithTheme(nil)) }, "WithTheme(nil)"},
		{"nil diagram", func() error { return (*diagram.Diagram)(nil).RenderSVG(io.Discard) }, "nil diagram"},
		{"nil diagram Validate", (*diagram.Diagram)(nil).Validate, "nil diagram"},
		{"nil page", func() error { return diagram.WriteDrawio(io.Discard, []*diagram.Diagram{d, nil}) }, "nil diagram"},
	} {
		t.Run(c.name, func(t *testing.T) {
			err := c.render()
			if err == nil || !strings.Contains(err.Error(), c.want) {
				t.Errorf("got %v, want an error containing %q", err, c.want)
			}
		})
	}
}

func TestNilRenderOptionsAreSkipped(t *testing.T) {
	d := diagram.New("t")
	d.Node("A")
	for name, render := range map[string]func() error{
		"svg":    func() error { return d.RenderSVG(io.Discard, nil) },
		"png":    func() error { return d.RenderPNG(io.Discard, nil) },
		"html":   func() error { return d.RenderHTML(io.Discard, nil) },
		"drawio": func() error { return d.RenderDrawio(io.Discard, nil) },
		"embed":  func() error { return d.RenderEmbed(io.Discard, nil) },
	} {
		if err := render(); err != nil {
			t.Errorf("%s: %v", name, err)
		}
	}
}

func TestTransparentHTMLPage(t *testing.T) {
	d := diagram.New("t")
	d.Node("A")
	var plain, clear bytes.Buffer
	if err := d.RenderHTML(&plain); err != nil {
		t.Fatal(err)
	}
	if err := d.RenderHTML(&clear, diagram.Transparent); err != nil {
		t.Fatal(err)
	}
	const rule = "html,body{background:transparent}"
	if strings.Contains(plain.String(), rule) || !strings.Contains(clear.String(), rule) {
		t.Errorf("Transparent should, and only it should, clear the page background")
	}
}
