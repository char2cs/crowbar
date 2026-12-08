package conform

import (
	"context"
	"regexp"
	"slices"
	"strings"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec"
)

const (
	stepFlags       = "flags"
	longFlagPattern = `^--[a-z0-9][a-z0-9-]*`
	injectedArgKey  = "arg"
)

func (l *live) flags(ctx context.Context) Step {
	help, err := l.runCLI(ctx, "--help")
	if err != nil {
		return warn(stepFlags, "--help failed: "+err.Error())
	}
	missing := slices.DeleteFunc(declaredFlags(l.descriptor), func(flag string) bool {
		return strings.Contains(help, flag)
	})
	if len(missing) > 0 {
		return warn(stepFlags, "not in --help (hidden, or renamed?): "+strings.Join(missing, " "))
	}
	return pass(stepFlags, "every declared flag is documented")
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

func sessionTokens(session spec.SessionSpec) (tokens []string) {
	for _, arg := range []*spec.ArgSpec{session.Resume, session.Assign} {
		if arg != nil {
			tokens = append(tokens, strings.Fields(arg.Arg)...)
		}
	}
	return tokens
}

func injectedArgs(descriptor *spec.Descriptor) (args []string) {
	all := injections(descriptor)
	for _, name := range injectionNames(descriptor) {
		for _, step := range all[name] {
			args = append(args, spec.ArgString(step.Args[injectedArgKey]))
		}
	}
	return args
}
