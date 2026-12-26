package process

import (
	"fmt"

	"go.bytecodealliance.org/cm"

	witprocess "github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/process"
	"github.com/char2cs/crowbar/extensions/git/internal/cli/spawn"
	"github.com/char2cs/crowbar/extensions/git/internal/host"
)

type port struct {
	imports Imports
}

func (p port) Run(cmd spawn.Command) (
	started spawn.Child,
	err error,
) {
	result := p.imports.Run(encodeCommand(cmd))
	if witErr := result.Err(); witErr != nil {
		return nil, fmt.Errorf("process: run %s: %w", cmd.Template, host.Error(p.imports.Release, *witErr))
	}
	return &child{imports: p.imports, handle: *result.OK()}, nil
}

func encodeCommand(cmd spawn.Command) witprocess.Command {
	env := make([][2]string, 0, len(cmd.Env))
	for _, pair := range cmd.Env {
		env = append(env, [2]string{pair.Key, pair.Value})
	}
	return witprocess.Command{
		Template:  cmd.Template,
		Args:      cm.ToList(cmd.Args),
		CWD:       cmd.Cwd,
		Env:       cm.ToList(env),
		Stdin:     optionalStdin(cmd.Stdin),
		TimeoutMs: optionalTimeout(cmd.TimeoutMs),
	}
}

func optionalStdin(stdin []byte) cm.Option[cm.List[uint8]] {
	if len(stdin) == 0 {
		return cm.None[cm.List[uint8]]()
	}
	return cm.Some(cm.ToList(stdin))
}

func optionalTimeout(timeoutMs uint32) cm.Option[uint32] {
	if timeoutMs == 0 {
		return cm.None[uint32]()
	}
	return cm.Some(timeoutMs)
}
