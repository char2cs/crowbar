package extension

import (
	"context"

	"github.com/char2cs/crowbar/api/tests/flows/variant/internal/journal"
)

type Admin struct {
	*journal.Log
}

func (a *Admin) Disable(
	_ context.Context,
	extension string,
) error {
	return a.Record("disable:" + extension)
}

func (a *Admin) Enable(
	_ context.Context,
	extension string,
) error {
	return a.Record("enable:" + extension)
}

func (a *Admin) Approve(
	_ context.Context,
	extension string,
) error {
	return a.Record("approve:" + extension)
}

func (a *Admin) Crash(
	_ context.Context,
	extension string,
) error {
	return a.Record("crash:" + extension)
}

func (a *Admin) Uninstall(
	_ context.Context,
	extension string,
) error {
	return a.Record("uninstall:" + extension)
}

func (a *Admin) Install(
	_ context.Context,
	extension string,
) error {
	return a.Record("install:" + extension)
}
