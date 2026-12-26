package processhost

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/engine/extension/broker"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/processgate"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/processport"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/witresult"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/launch"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/verdict"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/tree"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry"
	witabi "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/abi"
	witprocess "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/process"
	wittypes "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/types"
)

const (
	processPrefix    = "process:"
	undeclaredReason = "template %q is not declared by the manifest"
	pairSeparator    = "="
)

type processImport struct {
	owner     extension.ID
	gate      processgate.Requirer
	roots     processgate.Scoper
	templates processport.ProcessTemplates
	broker    broker.Broker
	calls     processport.ProcessCalls
}

func New(
	owner extension.ID,
	gate processgate.Requirer,
	roots processgate.Scoper,
	templates processport.ProcessTemplates,
	host broker.Broker,
	calls processport.ProcessCalls,
) witprocess.Host {
	return &processImport{owner: owner, gate: gate, roots: roots, templates: templates, broker: host, calls: calls}
}

func (p *processImport) Run(
	ctx context.Context,
	cmd witprocess.Command,
) (
	result witabi.Result[witprocess.Child, wittypes.Error],
	err error,
) {
	proc, err := p.start(ctx, cmd)
	if err != nil {
		return witresult.BrokerFailed[witprocess.Child](err), nil
	}
	return witresult.Succeeded[witprocess.Child](processChild{proc: proc}), nil
}

func (p *processImport) Drain(
	ctx context.Context,
	capability string,
) {
	template, isProcess := strings.CutPrefix(capability, processPrefix)
	if !isProcess {
		return
	}
	p.broker.Runner.Drain(ctx, launch.StopScope{Owner: p.owner, Template: template})
}

func (p *processImport) start(
	ctx context.Context,
	cmd witprocess.Command,
) (
	proc broker.Process,
	err error,
) {
	command, declared := p.templates.Template(p.owner, cmd.Template)
	if !declared {
		return nil, verdict.Denied{Denial: verdict.Refuse(fmt.Sprintf(undeclaredReason, cmd.Template))}
	}
	call, err := p.gate.Require(ctx, registry.ProcessCapability(cmd.Template))
	if err != nil {
		return nil, err
	}
	if err = broker.CheckArgs(command, cmd.Args); err != nil {
		return nil, err
	}
	scope, err := p.roots.Scope(ctx, call)
	if err != nil {
		return nil, err
	}
	spec := p.spec(call, scope, command, cmd)
	spec.OnExit = p.calls.HoldOpen(ctx)
	return p.broker.Runner.Run(ctx, spec)
}

func (p *processImport) spec(
	call model.Context,
	scope tree.Scope,
	command launch.Command,
	cmd witprocess.Command,
) (
	spec launch.Spec,
) {
	spec = launch.Spec{
		Owner:    p.owner,
		Template: cmd.Template,
		Program:  command.Program,
		Args:     cmd.Args,
		Dir:      cmd.Cwd,
		Roots:    append([]string{scope.Space}, scope.Allocated...),
		Env:      passedEnv(command, cmd.Env),
		Origin:   call.Origin,
		TraceID:  call.TraceID,
	}
	if cmd.Stdin != nil {
		spec.Stdin = *cmd.Stdin
	}
	if cmd.TimeoutMs != nil {
		spec.Timeout = time.Duration(*cmd.TimeoutMs) * time.Millisecond
	}
	return spec
}

func passedEnv(
	command launch.Command,
	passed []witabi.Tuple2[string, string],
) (
	env []string,
) {
	variables := make([]launch.Variable, 0, len(passed))
	for _, pair := range passed {
		variables = append(variables, launch.Variable{Name: pair.F0, Value: pair.F1})
	}
	for _, kept := range broker.FilterEnv(command, variables) {
		env = append(env, kept.Name+pairSeparator+kept.Value)
	}
	return env
}
