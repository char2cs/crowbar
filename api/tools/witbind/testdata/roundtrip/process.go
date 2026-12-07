//go:build roundtrip

package roundtrip

import (
	"context"
	"sync"

	"github.com/char2cs/crowbar/api/tools/witbind/testdata/roundtrip/bindings"
)

type Process struct {
	v     *Verifier
	mu    sync.Mutex
	kills int
	drops int
}

func (p *Process) Kills() int {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.kills
}

func (p *Process) Drops() int {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.drops
}

func processCommand() bindings.ProcessCommand {
	return bindings.ProcessCommand{
		Template:  "git",
		Args:      []string{"status", "-s"},
		Cwd:       "/cwd",
		Env:       []bindings.Tuple2[string, string]{pair("A", "B")},
		Stdin:     ptr([]uint8{1, 2}),
		TimeoutMs: ptr(uint32(1000)),
	}
}

func (p *Process) Run(
	_ context.Context,
	cmd bindings.ProcessCommand,
) (
	bindings.Result[bindings.ProcessChild, bindings.Error],
	error,
) {
	return reply[bindings.ProcessChild](p.v, "process.run", cmd, processCommand(), &child{owner: p})
}
