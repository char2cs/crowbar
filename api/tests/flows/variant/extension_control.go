package variant

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/tests/flows/engine"
)

const (
	extensionArg     = "id"
	extCommand       = "ext"
	installCommand   = "install"
	uninstallCommand = "uninstall"
)

type extensionControl struct {
	resolver Resolver
	link     Link
	commands Commands
	version  engine.APIVersion
	fixtures string
}

func (c extensionControl) Disable(
	ctx context.Context,
	extension string,
) error {
	return c.act(ctx, ActionExtensionDisable, extension)
}

func (c extensionControl) Enable(
	ctx context.Context,
	extension string,
) error {
	return c.act(ctx, ActionExtensionEnable, extension)
}

func (c extensionControl) Crash(
	ctx context.Context,
	extension string,
) error {
	return c.act(ctx, ActionExtensionCrash, extension)
}

func (c extensionControl) Uninstall(
	ctx context.Context,
	extension string,
) error {
	return c.run(ctx, extCommand, uninstallCommand, extension)
}

func (c extensionControl) Install(
	ctx context.Context,
	extension string,
) error {
	return c.run(ctx, extCommand, installCommand, extensionPackage(c.fixtures, extension))
}

func (c extensionControl) act(
	ctx context.Context,
	action string,
	extension string,
) error {
	request, err := c.resolver.Resolve(c.version, action, map[string]any{extensionArg: extension})
	if err != nil {
		return fmt.Errorf("%s %q: %w", action, extension, err)
	}
	response, err := c.link.Do(ctx, request)
	if err != nil {
		return fmt.Errorf("%s %q: %w", action, extension, err)
	}
	return expectResponse(response, nil)
}

func (c extensionControl) run(
	ctx context.Context,
	args ...string,
) error {
	result, err := c.commands.Run(ctx, "", args...)
	if err != nil {
		return fmt.Errorf("run %v: %w", args, err)
	}
	return expectCommand(result, 0, "", "")
}
