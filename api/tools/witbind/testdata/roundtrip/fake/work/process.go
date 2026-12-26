//go:build roundtrip

package work

import (
	"context"
	"sync"

	"github.com/char2cs/crowbar/api/tools/witbind/testdata/roundtrip/verify"

	rtabi "github.com/char2cs/crowbar/api/tools/witbind/testdata/roundtrip/bindings/abi"
	rtprocess "github.com/char2cs/crowbar/api/tools/witbind/testdata/roundtrip/bindings/process"
	rttypes "github.com/char2cs/crowbar/api/tools/witbind/testdata/roundtrip/bindings/types"
)

type Process struct {
	v     *verify.Verifier
	mu    sync.Mutex
	kills int
	drops int
}

func NewProcess(v *verify.Verifier) *Process {
	return &Process{v: v}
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

func processCommand() rtprocess.Command {
	return rtprocess.Command{
		Template:  "git",
		Args:      []string{"status", "-s"},
		Cwd:       "/cwd",
		Env:       []rtabi.Tuple2[string, string]{verify.Pair("A", "B")},
		Stdin:     verify.Ptr([]uint8{1, 2}),
		TimeoutMs: verify.Ptr(uint32(1000)),
	}
}

func (p *Process) Run(
	_ context.Context,
	cmd rtprocess.Command,
) (
	rtabi.Result[rtprocess.Child, rttypes.Error],
	error,
) {
	return verify.Reply[rtprocess.Child](p.v, "process.run", cmd, processCommand(), &child{owner: p})
}
