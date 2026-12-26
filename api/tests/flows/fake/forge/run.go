package main

import (
	"errors"
	"fmt"
	"io"
	"os"

	"github.com/char2cs/crowbar/api/tests/flows/fake/forge/internal/fixture"
	"github.com/char2cs/crowbar/api/tests/flows/fake/forge/internal/invocation"
)

const (
	exitClean          = 0
	exitSignedOut      = 1
	exitUnsupported    = 2
	exitWriteFailed    = 3
	exitGhSignedOut    = 4
	exitFixtureInvalid = 5
	nameGh             = "gh"
	nameGlab           = "glab"
	verbAuth           = "auth"
	verbStatus         = "status"
	verbAPI            = "api"
	verbUser           = "user"
	verbPR             = "pr"
	verbMR             = "mr"
	verbList           = "list"
	versionFlag        = "--version"
	versionFormat      = "%s version 0.0.0 (flows fake)\n"
	signedOutFormat    = "%s: not logged in (flows fake); run %s auth login\n"
	signedInFormat     = "Logged in to fake-forge as fake (%s flows fake)\n"
	errorFormat        = "%v\n"
)

func main() {
	os.Exit(run(invocation.ProcessEnvironment()))
}

func run(
	env invocation.Environment,
) int {
	args := invocation.Arguments(env.Args)
	fixtures := fixture.Open(env)
	if args.Starts(versionFlag) {
		return say(env.Stdout, exitClean, versionFormat, env.Name)
	}
	if fixtures.SignedOut(env.Name) {
		return say(env.Stderr, signedOutCode(env.Name, args), signedOutFormat, env.Name, env.Name)
	}
	if args.Starts(verbAuth, verbStatus) {
		return say(env.Stderr, exitClean, signedInFormat, env.Name)
	}
	return answer(env, fixtures, args)
}

func say(
	out io.Writer,
	code int,
	format string,
	values ...any,
) int {
	if _, err := fmt.Fprintf(out, format, values...); err != nil {
		return exitWriteFailed
	}
	return code
}

func signedOutCode(
	name string,
	args invocation.Arguments,
) int {
	if name == nameGh && !args.Starts(verbAuth, verbStatus) {
		return exitGhSignedOut
	}
	return exitSignedOut
}

func answer(
	env invocation.Environment,
	fixtures fixture.Set,
	args invocation.Arguments,
) int {
	handlers := map[string]func(invocation.Environment, fixture.Set, invocation.Arguments) error{
		nameGh:   gh,
		nameGlab: glab,
	}
	handler, known := handlers[env.Name]
	if !known {
		return say(env.Stderr, exitUnsupported, errorFormat, invocation.UnsupportedError{Name: env.Name, Args: args})
	}
	err := handler(env, fixtures, args)
	if err == nil {
		return exitClean
	}
	if errors.Is(err, invocation.ErrUnsupported) {
		return say(env.Stderr, exitUnsupported, errorFormat, err)
	}
	return say(env.Stderr, exitFixtureInvalid, errorFormat, err)
}
