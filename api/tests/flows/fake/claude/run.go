package main

import (
	"context"
	"errors"
	"time"

	"github.com/char2cs/crowbar/api/tests/flows/fake/claude/internal/host"
	"github.com/char2cs/crowbar/api/tests/flows/fake/claude/internal/terminal"

	"github.com/char2cs/crowbar/api/tests/flows/fake/utter"
)

const (
	exitKilled    = 143
	exitRefused   = 1
	exitFailure   = 2
	exitClean     = 0
	versionText   = "2.1.281 (Claude Code)"
	pluginListing = "[]"
	readyNotice   = "claude ready"
	refusedNotice = "No conversation found with session ID: "
)

func Run(
	ctx context.Context,
	env host.Environment,
) int {
	started := time.Now()
	invocation := ParseInvocation(env.Args)
	screen := terminal.NewScreen(env.Stdout)
	if invocation.Version {
		screen.Line(versionText)
		return exitClean
	}
	if invocation.Plugin {
		screen.Line(pluginListing)
		return exitClean
	}
	launch, err := OpenLaunch(env, invocation, screen, started)
	if errors.Is(err, ErrNoConversation) {
		if launch.Dialog != "" {
			awaitDismissal(ctx, env, launch.Dialog, screen)
		}
		screen.Line(refusedNotice + invocation.Resume)
		return exitRefused
	}
	if err != nil {
		screen.Line(err.Error())
		return exitFailure
	}
	return converse(ctx, launch, screen)
}

func awaitDismissal(
	ctx context.Context,
	env host.Environment,
	dialog string,
	screen *terminal.Screen,
) {
	screen.Line(dialog)
	terminal.NewInput(env.Stdin).Next(ctx)
}

func converse(
	ctx context.Context,
	launch Launch,
	screen *terminal.Screen,
) int {
	screen.Line(readyNotice)
	if err := launch.Ready(); err != nil {
		screen.Line(err.Error())
		return exitFailure
	}
	startSession(ctx, launch)
	launch.Input.Listen(func(line string) { launch.Session.Overhear(ctx, line) })
	if launch.Line != nil && launch.Refused == nil {
		screen.Paint(terminal.EnableBracketed + terminal.FooterRows)
		launch.Line.Leave(utter.Draft{})
		screen.Mute()
	}
	err := serve(ctx, launch)
	var exit host.ExitError
	if errors.As(err, &exit) {
		return exit.Code
	}
	if err != nil && ctx.Err() == nil {
		screen.Line(err.Error())
		return exitFailure
	}
	launch.Session.Close(context.WithoutCancel(ctx))
	return exitKilled
}

func serve(
	ctx context.Context,
	launch Launch,
) error {
	if launch.Refused != nil {
		return launch.Refused
	}
	if launch.Prompt != "" {
		if err := launch.Session.Prompt(ctx, launch.Prompt); err != nil {
			return err
		}
		repaint(launch)
	}
	for {
		line, open := launch.Input.Next(ctx)
		if !open {
			break
		}
		if line == "" {
			continue
		}
		if launch.Session.Joining() {
			line += launch.Input.Drain()
		}
		if err := launch.Heard(line); err != nil {
			return err
		}
		if err := launch.Session.Take(ctx, line); err != nil {
			return err
		}
		repaint(launch)
	}
	<-ctx.Done()
	return ctx.Err()
}

func repaint(
	launch Launch,
) {
	if launch.Line == nil {
		return
	}
	launch.Line.Leave(launch.Session.Drafted)
	if !launch.Input.Waiting() {
		launch.Line.Rest()
	}
}

func startSession(
	ctx context.Context,
	launch Launch,
) {
	if launch.Resumed {
		launch.Session.Resume(ctx)
		return
	}
	launch.Session.Start(ctx)
}
