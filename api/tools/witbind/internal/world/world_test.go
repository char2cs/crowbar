package world_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/tools/witbind/internal/render"
)

const worldWit = `
interface wall-clock { now: func() -> u64; }
interface plain { record r { a: u8 } }
world w { import wall-clock; import plain; }
`

func TestEmit(t *testing.T) {
	output := render.Generate(t, worldWit)
	render.RequireFragments(t, output, "world_witbind.go", []string{
		"WallClock wallclock.Host",
		"wallClock *wallclock.Binding",
		"wallclock.NewBinding(ctx, engine)",
		"linked.add(wallclock.ID, inst, err)",
		"b.wallClock.Instantiate(ctx, imports.WallClock)",
		"b.plain.Instantiate(ctx)",
	})
}
