package refuse

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/tests/flows/engine/daemon"
	"github.com/char2cs/crowbar/api/tests/flows/variant/bundled"
	"github.com/char2cs/crowbar/api/tests/flows/variant/endpoint"
	"github.com/char2cs/crowbar/api/tests/flows/variant/ledger"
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

type ExtensionControl struct {
	Resolver endpoint.Resolver
	Link     endpoint.Link
	Commands endpoint.Commands
	Version  daemon.APIVersion
	Packages string
}

func (c ExtensionControl) Disable(
	ctx context.Context,
	extension string,
) error {
	return c.act(ctx, ActionExtensionDisable, extension)
}

func (c ExtensionControl) Enable(
	ctx context.Context,
	extension string,
) error {
	return c.act(ctx, ActionExtensionEnable, extension)
}

func (c ExtensionControl) Crash(
	ctx context.Context,
	extension string,
) error {
	return c.act(ctx, ActionExtensionCrash, extension)
}

func (c ExtensionControl) Uninstall(
	ctx context.Context,
	extension string,
) error {
	return c.run(ctx, extCommand, uninstallCommand, extension)
}

func (c ExtensionControl) Install(
	ctx context.Context,
	extension string,
) error {
	return c.run(ctx, extCommand, installCommand, bundled.ExtensionPackage(c.Packages, extension))
}

func (c ExtensionControl) act(
	ctx context.Context,
	action string,
	extension string,
) error {
	request, err := c.Resolver.Resolve(c.Version, action, map[string]any{extensionArg: extension})
	if err != nil {
		return fmt.Errorf("%s %q: %w", action, extension, err)
	}
	response, err := c.Link.Do(ctx, request)
	if err != nil {
		return fmt.Errorf("%s %q: %w", action, extension, err)
	}
	return ledger.ExpectResponse(response, nil)
}

func (c ExtensionControl) run(
	ctx context.Context,
	args ...string,
) error {
	result, err := c.Commands.Run(ctx, "", args...)
	if err != nil {
		return fmt.Errorf("run %v: %w", args, err)
	}
	return ledger.ExpectCommand(result, 0, "", "")
}

func (c ExtensionControl) Approve(
	ctx context.Context,
	extension string,
) error {
	list, err := c.Resolver.Resolve(c.Version, ActionPermissionList, nil)
	if err != nil {
		return fmt.Errorf("list permissions: %w", err)
	}
	response, err := c.Link.Do(ctx, list)
	if err != nil {
		return fmt.Errorf("list permissions: %w", err)
	}
	if err = ledger.ExpectResponse(response, nil); err != nil {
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

func (c ExtensionControl) approve(
	ctx context.Context,
	grant permission,
) error {
	request, err := c.Resolver.Resolve(
		c.Version,
		ActionPermissionApprove,
		map[string]any{grantExtensionArg: grant.Extension, grantCapabilityArg: grant.Capability},
	)
	if err != nil {
		return fmt.Errorf("approve %s %s: %w", grant.Extension, grant.Capability, err)
	}
	response, err := c.Link.Do(ctx, request)
	if err != nil {
		return fmt.Errorf("approve %s %s: %w", grant.Extension, grant.Capability, err)
	}
	return ledger.ExpectResponse(response, nil)
}
