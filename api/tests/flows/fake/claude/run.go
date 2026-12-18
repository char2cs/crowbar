package main

import (
	"context"
	"errors"

	"github.com/char2cs/crowbar/api/tests/flows/fake/script/utter"
)

const (
	exitKilled        = 143
	exitRefused       = 1
	exitFailure       = 2
	exitReplyMismatch = 3
	exitClean         = 0
	versionText       = "2.1.281 (Claude Code)"
	pluginListing     = "[]"
	readyNotice       = "claude ready"
	refusedNotice     = "No conversation found with session ID: "
)

func Run(
	ctx context.Context,
	env Environment,
) int {
	invocation := ParseInvocation(env.Args)
	screen := NewScreen(env.Stdout)
	if invocation.Version {
		screen.Line(versionText)
		return exitClean
	}
	if invocation.Plugin {
		screen.Line(pluginListing)
		return exitClean
	}
	launch, err := OpenLaunch(env, invocation, screen)
	if errors.Is(err, ErrNoConversation) {
		screen.Line(refusedNotice + invocation.Resume)
		return exitRefused
	}
	if err != nil {
		screen.Line(err.Error())
		return exitFailure
	}
	return converse(ctx, launch, screen)
}

func converse(
	ctx context.Context,
	launch Launch,
	screen *Screen,
) int {
	screen.Line(readyNotice)
	startSession(ctx, launch)
	if launch.Typing != nil {
		screen.Paint(enableBracketed)
		paintComposer(screen, launch.Typing.Ghost, utter.Draft{})
		screen.Mute()
	}
	err := serve(ctx, launch, screen)
	var exit ExitError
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
	screen *Screen,
) error {
	if launch.Prompt != "" {
		if err := launch.Session.Prompt(ctx, launch.Prompt); err != nil {
			return err
		}
		repaint(screen, launch)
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
		if err := launch.Session.Prompt(ctx, line); err != nil {
			return err
		}
		repaint(screen, launch)
	}
	<-ctx.Done()
	return ctx.Err()
}

func repaint(
	screen *Screen,
	launch Launch,
) {
	if launch.Typing != nil {
		paintComposer(screen, launch.Typing.Ghost, launch.Session.drafted)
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
