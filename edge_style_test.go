package diagram_test

import (
	"bytes"
	"regexp"
	"strings"
	"testing"

	"github.com/grindlemire/diagram"
)

// edgeSVG renders a diagram with one bent, labelled edge styled by opts and
// returns the SVG of that edge's group and of its label.
func edgeSVG(t *testing.T, opts ...diagram.EdgeOption) (edge, label string) {
	t.Helper()
	d := diagram.New("t")
	c := d.Canvas("")
	a := c.Node("A", 0, 0)
	b := c.Node("B", 300, 200)
	d.Connect(a, b, append([]diagram.EdgeOption{diagram.Label("calls"), diagram.Exit(diagram.Right), diagram.Enter(diagram.Top)}, opts...)...)
	var buf bytes.Buffer
	if err := d.RenderSVG(&buf); err != nil {
		t.Fatal(err)
	}
	s := buf.String()
	group := regexp.MustCompile(`(?s)<g id="edge:[^"]*"[^>]*>.*?</g>`).FindString(s)
	lbl := regexp.MustCompile(`(?s)<g class="edge-label"[^>]*>.*?</g>`).FindString(s)
	if group == "" || lbl == "" {
		t.Fatalf("no edge or label in:\n%s", s)
	}
	return group, lbl
}

func TestEdgeRadius(t *testing.T) {
	def, _ := edgeSVG(t)
	if !strings.Contains(def, "Q") {
		t.Errorf("default edge has no rounded bends:\n%s", def)
	}
	sharp, _ := edgeSVG(t, diagram.Radius(0))
	if strings.Contains(sharp, "Q") {
		t.Errorf("Radius(0) edge has rounded bends:\n%s", sharp)
	}
	if round, _ := edgeSVG(t, diagram.Radius(14)); round == def {
		t.Error("Radius(14) draws the same bends as the default")
	}
}

func TestEdgeFillColoursTheLabel(t *testing.T) {
	_, lbl := edgeSVG(t, diagram.Fill(diagram.Hex("#111827")))
	if !strings.Contains(lbl, `fill="#111827"`) {
		t.Errorf("label background not filled:\n%s", lbl)
	}
	if !strings.Contains(lbl, `fill="#ffffff"`) {
		t.Errorf("label text on a dark fill is not white:\n%s", lbl)
	}
	_, own := edgeSVG(t, diagram.Fill(diagram.Hex("#111827")), diagram.TextColor(diagram.Hex("#fbbf24")))
	if !strings.Contains(own, `fill="#fbbf24"`) {
		t.Errorf("TextColor lost on a filled label:\n%s", own)
	}
}

func TestEdgeRadiusDrawio(t *testing.T) {
	d := diagram.New("t")
	a, b := d.Node("A"), d.Node("B")
	d.Connect(a, b, diagram.Radius(0))
	var buf bytes.Buffer
	if err := d.RenderDrawio(&buf); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(buf.String(), "edgeStyle=orthogonalEdgeStyle;rounded=0;") {
		t.Errorf("Radius(0) edge is not sharp in draw.io:\n%s", buf.String())
	}
}
