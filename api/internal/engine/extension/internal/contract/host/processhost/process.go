package processhost

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/engine/extension/broker"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/boundary"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/gate"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/outcome"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/verdict"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime"
)

const (
	processPrefix    = "process:"
	undeclaredReason = "template %q is not declared by the manifest"
	pairSeparator    = "="
)

type Process interface {
	Run(
		ctx context.Context,
		cmd runtime.ProcessCommand,
	) (
		result runtime.Result[runtime.ProcessChild, runtime.Error],
		err error,
	)
	Drain(
		ctx context.Context,
		capability string,
	)
}
type process struct {
	owner     domain.ExtensionID
	gate      gate.Gate
	roots     boundary.Roots
	templates Templates
	broker    *broker.Broker
}

func New(
	owner domain.ExtensionID,
	gate gate.Gate,
	roots boundary.Roots,
	templates Templates,
	host *broker.Broker,
) Process {
	return &process{owner: owner, gate: gate, roots: roots, templates: templates, broker: host}
}

func (p *process) Run(
	ctx context.Context,
	cmd runtime.ProcessCommand,
) (
	result runtime.Result[runtime.ProcessChild, runtime.Error],
	err error,
) {
	proc, err := p.start(ctx, cmd)
	if err != nil {
		return outcome.BrokerFailed[runtime.ProcessChild](err), nil
	}
	return outcome.Succeeded[runtime.ProcessChild](processChild{proc: proc}), nil
}

func (p *process) Drain(
	ctx context.Context,
	capability string,
) {
	template, isProcess := strings.CutPrefix(capability, processPrefix)
	if !isProcess {
		return
	}
	p.broker.Drain(ctx, broker.StopScope{Owner: p.owner, Template: template})
}

func (p *process) start(
	ctx context.Context,
	cmd runtime.ProcessCommand,
) (
	proc *broker.Process,
	err error,
) {
	command, declared := p.templates.Template(p.owner, cmd.Template)
	if !declared {
		return nil, verdict.Denied{Denial: verdict.Refused{Reason: fmt.Sprintf(undeclaredReason, cmd.Template)}}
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

func (p *process) spec(
	call model.Context,
	scope broker.Scope,
	command broker.Command,
	cmd runtime.ProcessCommand,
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
	passed []runtime.Tuple2[string, string],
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
