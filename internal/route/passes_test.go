package route

import (
	"testing"

	"github.com/grindlemire/diagram/internal/layout"
	"github.com/grindlemire/diagram/internal/model"
	"github.com/grindlemire/diagram/themes"
)

// twoEdges lays out A, a wall, and C in a row with the edges A→C, labelled
// label, and A→Wall, and sketches them.
func twoEdges(t *testing.T, label string) *router {
	t.Helper()
	d := model.New("test")
	c := &model.Element{Kind: model.KindCanvas, Parent: d.Root, Diagram: d}
	d.Root.Children = append(d.Root.Children, c)
	var ns []*model.Element
	for i, label := range []string{"A", "Wall", "C"} {
		n := &model.Element{Kind: model.KindNode, Label: label, X: float64(200 * i),
			Width: model.Some(100.0), Height: model.Some(40.0), Parent: c, Diagram: d}
		c.Children = append(c.Children, n)
		ns = append(ns, n)
	}
	for i, to := range []*model.Element{ns[2], ns[1]} {
		d.Edges = append(d.Edges, &model.Edge{From: ns[0], To: to, Src: model.Src{File: "x.go", Line: i + 1}})
	}
	d.Edges[0].Label = label
	res, err := layout.Layout(d, themes.Light)
	if err != nil {
		t.Fatal(err)
	}
	return Start(res).r
}

// segsOf counts edge i's recorded segments.
func (r *router) segsOf(i int) int {
	n := 0
	for _, s := range r.segs {
		if s.edge == i {
			n++
		}
	}
	return n
}

// When choosing sides again finds no route, the edge keeps its earlier
// route, and the other edges must still see it.
func TestReselectFailureKeepsTheRoute(t *testing.T) {
	r := twoEdges(t, "")
	j := r.jobs[0]
	want := r.segsOf(j.i)
	if want == 0 || j.err != nil {
		t.Fatalf("A→C has no sketch to start from (err %v)", j.err)
	}
	// A waypoint inside the wall leaves no route to find.
	j.e.E.Via = []model.Point{{X: 250, Y: 20}}
	r.reselect(j)
	if j.err != nil {
		t.Fatalf("reselect kept the error: %v", j.err)
	}
	if got := r.segsOf(j.i); got != want {
		t.Errorf("A→C has %d recorded segments after a failed reselect, want %d", got, want)
	}
}

// Checking whether a route is clean must leave the routing state as it
// found it, label included.
func TestCleanKeepsTheLabel(t *testing.T) {
	r := twoEdges(t, "calls")
	if err := (&Session{r}).Finish(); err != nil {
		t.Fatal(err)
	}
	j := r.jobs[0]
	labels := func() int {
		n := 0
		for _, i := range r.labelEdge {
			if i == j.i {
				n++
			}
		}
		return n
	}
	before, segs := labels(), r.segsOf(j.i)
	if before == 0 {
		t.Fatal("A→C's label isn't recorded to begin with")
	}
	r.clean(j)
	if got := labels(); got != before {
		t.Errorf("A→C has %d recorded labels after clean, want %d", got, before)
	}
	if got := r.segsOf(j.i); got != segs {
		t.Errorf("A→C has %d recorded segments after clean, want %d", got, segs)
	}
}

// Every measure of a routing must count a crossing with a diagonal
// straight edge the same way.
func TestCrossingCountsAgree(t *testing.T) {
	r := twoEdges(t, "")
	r.jobs[0].e.Points = []model.Point{{X: 0, Y: 0}, {X: 100, Y: 100}}
	r.jobs[1].e.Points = []model.Point{{X: 0, Y: 50}, {X: 100, Y: 50}}
	if got := r.tangle(r.jobs[0], r.jobs[1]); got != crossCost {
		t.Errorf("tangle = %v, want %v", got, crossCost)
	}
	if got := r.diagramTally().crossings; got != 1 {
		t.Errorf("diagramTally counts %d crossings, want 1", got)
	}
	if got, want := r.score(), float64(crossCost); got != want {
		t.Errorf("score = %v, want %v", got, want)
	}
}
