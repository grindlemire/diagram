package diagram_test

import (
	"io"
	"sync"
	"testing"

	"github.com/grindlemire/diagram"
)

// A finished diagram is built once and then rendered from many goroutines,
// as an HTTP handler serving it would. Run with -race.
func TestConcurrentRender(t *testing.T) {
	d := diagram.New("Concurrent")
	api := d.Node("API")
	col := d.Column("Data")
	db := col.Node("Postgres", diagram.Cylinder)
	cache := col.Node("Redis")
	d.Connect(api, db, diagram.Label("SQL"))
	d.Connect(api, cache)

	renders := []func() error{
		func() error { return d.RenderSVG(io.Discard) },
		func() error { return d.RenderHTML(io.Discard) },
		func() error { return d.RenderPNG(io.Discard) },
		func() error { return d.RenderDrawio(io.Discard) },
		func() error { return d.RenderEmbed(io.Discard) },
		func() error { _, err := d.HTMLFragment(); return err },
		d.Validate,
	}
	var wg sync.WaitGroup
	for range 2 {
		for _, render := range renders {
			wg.Go(func() {
				if err := render(); err != nil {
					t.Error(err)
				}
			})
		}
	}
	wg.Wait()
}
