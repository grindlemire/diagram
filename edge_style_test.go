package diagram_test

import (
	"bytes"
	"io"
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

func TestAnimatedEdge(t *testing.T) {
	d := diagram.New("t")
	a, b, c := d.Node("A"), d.Node("B"), d.Node("C")
	d.Connect(a, b, diagram.Animated)
	d.Connect(b, c)

	edge, _ := edgeSVG(t, diagram.Animated)
	if !regexp.MustCompile(`<path [^>]*stroke-dasharray="[^"]+"[^>]*class="[^"]*dg-flow-\d`).MatchString(edge) &&
		!regexp.MustCompile(`<path [^>]*class="[^"]*dg-flow-\d[^>]*stroke-dasharray=`).MatchString(edge) {
		t.Errorf("animated edge is not dashed with a flow class:\n%s", edge)
	}

	var svg, page, drawio bytes.Buffer
	if err := d.RenderSVG(&svg); err != nil {
		t.Fatal(err)
	}
	if err := d.RenderHTML(&page); err != nil {
		t.Fatal(err)
	}
	if err := d.RenderDrawio(&drawio); err != nil {
		t.Fatal(err)
	}
	if err := d.RenderPNG(io.Discard); err != nil {
		t.Fatal(err)
	}
	embed, err := d.HTMLFragment()
	if err != nil {
		t.Fatal(err)
	}
	for name, out := range map[string]string{"svg": svg.String(), "html": page.String(), "embed": string(embed)} {
		for _, want := range []string{"@keyframes dg-flow-12{to{stroke-dashoffset:-12}}", ".dg-flow-12{animation:dg-flow-12 0.5s linear infinite}", "@media (prefers-reduced-motion: reduce){.dg-flow-12{animation:none}}"} {
			if !strings.Contains(out, want) {
				t.Errorf("%s lacks %q", name, want)
			}
		}
	}
	if n := strings.Count(drawio.String(), "flowAnimation=1"); n != 1 {
		t.Errorf("draw.io has %d animated edges, want 1", n)
	}

	plain := diagram.New("t")
	plain.Connect(plain.Node("A"), plain.Node("B"))
	var still bytes.Buffer
	if err := plain.RenderSVG(&still); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(still.String(), "dg-flow") {
		t.Error("a diagram with no animated edges has flow CSS")
	}
}
