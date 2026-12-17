package variant

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/tests/flows/engine"
)

const (
	extensionArg       = "id"
	grantExtensionArg  = "extension"
	grantCapabilityArg = "grant"
	grantNeedsApproval = "needs-approval"
	extCommand         = "ext"
	installCommand     = "install"
	uninstallCommand   = "uninstall"
)

type extensionControl struct {
	resolver Resolver
	link     Link
	commands Commands
	version  engine.APIVersion
	packages string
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
	if err := c.approvePending(ctx, extension); err != nil {
		return err
	}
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
	return c.run(ctx, extCommand, installCommand, extensionPackage(c.packages, extension))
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

type permission struct {
	Extension  string `json:"extension"`
	Capability string `json:"capability"`
	State      string `json:"state"`
}

func (c extensionControl) approvePending(
	ctx context.Context,
	extension string,
) error {
	list, err := c.resolver.Resolve(c.version, ActionPermissionList, nil)
	if err != nil {
		return fmt.Errorf("list permissions: %w", err)
	}
	response, err := c.link.Do(ctx, list)
	if err != nil {
		return fmt.Errorf("list permissions: %w", err)
	}
	if err = expectResponse(response, nil); err != nil {
		return fmt.Errorf("list permissions: %w", err)
	}
	var held []permission
	if err = response.Data(&held); err != nil {
		return fmt.Errorf("list permissions: %w", err)
	}
	for _, grant := range held {
		if grant.Extension != extension || grant.State != grantNeedsApproval {
			continue
		}
		if err = c.approve(ctx, grant); err != nil {
			return err
		}
	}
	return nil
}

func (c extensionControl) approve(
	ctx context.Context,
	grant permission,
) error {
	request, err := c.resolver.Resolve(
		c.version,
		ActionPermissionApprove,
		map[string]any{grantExtensionArg: grant.Extension, grantCapabilityArg: grant.Capability},
	)
	if err != nil {
		return fmt.Errorf("approve %s %s: %w", grant.Extension, grant.Capability, err)
	}
	response, err := c.link.Do(ctx, request)
	if err != nil {
		return fmt.Errorf("approve %s %s: %w", grant.Extension, grant.Capability, err)
	}
	return expectResponse(response, nil)
}
