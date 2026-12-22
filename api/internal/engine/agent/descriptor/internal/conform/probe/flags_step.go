package probe

import (
	"context"
	"regexp"
	"slices"
	"strings"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/conform/step"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/conform/template"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec/coerce"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec/session"
)

const (
	stepFlags       = "flags"
	longFlagPattern = `^--[a-z0-9][a-z0-9-]*`
	injectedArgKey  = "arg"
)

func Flags(
	ctx context.Context,
	l Host,
) step.Outcome {
	help, err := l.RunCLI(ctx, "--help")
	if err != nil {
		return step.Warn(stepFlags, "--help failed: "+err.Error())
	}
	missing := slices.DeleteFunc(declaredFlags(l.Descriptor()), func(flag string) bool {
		return strings.Contains(help, flag)
	})
	if len(missing) > 0 {
		return step.Warn(stepFlags, "not in --help (hidden, or renamed?): "+strings.Join(missing, " "))
	}
	return step.Pass(stepFlags, "every declared flag is documented")
}

func declaredFlags(descriptor *spec.Descriptor) (flags []string) {
	longFlag := regexp.MustCompile(longFlagPattern)
	tokens := slices.Concat(descriptor.Spawn.Args, sessionTokens(descriptor.Session), injectedArgs(descriptor))
	for _, token := range tokens {
		flag := longFlag.FindString(token)
		if flag != "" && !slices.Contains(flags, flag) {
			flags = append(flags, flag)
		}
	}
	return flags
}

func sessionTokens(sessionSpec session.Spec) (tokens []string) {
	for _, arg := range []*session.ArgSpec{sessionSpec.Resume, sessionSpec.Assign} {
		if arg != nil {
			tokens = append(tokens, strings.Fields(arg.Arg)...)
		}
	}
	return tokens
}

func injectedArgs(descriptor *spec.Descriptor) (args []string) {
	all := template.Injections(descriptor)
	for _, name := range template.InjectionNames(descriptor) {
		for _, outcome := range all[name] {
			args = append(args, coerce.ArgString(outcome.Args[injectedArgKey]))
		}
	}
	return args
}
