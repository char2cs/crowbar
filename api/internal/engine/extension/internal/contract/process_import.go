package contract

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/engine/extension/broker"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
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

type ProcessImport struct {
	owner     domain.ExtensionID
	gate      *ProcessGate
	roots     *ProcessRoots
	templates ProcessTemplates
	broker    *broker.Broker
}

func NewProcessImport(
	owner domain.ExtensionID,
	gate *ProcessGate,
	roots *ProcessRoots,
	templates ProcessTemplates,
	host *broker.Broker,
) *ProcessImport {
	return &ProcessImport{owner: owner, gate: gate, roots: roots, templates: templates, broker: host}
}

func (p *ProcessImport) Run(
	ctx context.Context,
	cmd witprocess.Command,
) (
	result witabi.Result[witprocess.Child, wittypes.Error],
	err error,
) {
	proc, err := p.start(ctx, cmd)
	if err != nil {
		return brokerFailed[witprocess.Child](err), nil
	}
	return succeeded[witprocess.Child](processChild{proc: proc}), nil
}

func (p *ProcessImport) Drain(
	ctx context.Context,
	capability string,
) {
	template, isProcess := strings.CutPrefix(capability, processPrefix)
	if !isProcess {
		return
	}
	p.broker.Drain(ctx, broker.StopScope{Owner: p.owner, Template: template})
}

func (p *ProcessImport) start(
	ctx context.Context,
	cmd witprocess.Command,
) (
	proc *broker.Process,
	err error,
) {
	command, declared := p.templates.Template(p.owner, cmd.Template)
	if !declared {
		return nil, model.Denied{Denial: model.Refused{Reason: fmt.Sprintf(undeclaredReason, cmd.Template)}}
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
	return p.broker.Run(ctx, p.spec(call, scope, command, cmd))
}

func (p *ProcessImport) spec(
	call model.Context,
	scope broker.Scope,
	command broker.Command,
	cmd witprocess.Command,
) (
	spec broker.Spec,
) {
	spec = broker.Spec{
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
	command broker.Command,
	passed []witabi.Tuple2[string, string],
) (
	env []string,
) {
	variables := make([]broker.Variable, 0, len(passed))
	for _, pair := range passed {
		variables = append(variables, broker.Variable{Name: pair.F0, Value: pair.F1})
	}
	for _, kept := range broker.FilterEnv(command, variables) {
		env = append(env, kept.Name+pairSeparator+kept.Value)
	}
	return env
}
