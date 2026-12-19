package spy

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry"
)

type FakeLife struct {
	Steps    []string
	Record   *registry.Record
	Declared *registry.Entry
	Fail     error
}

func (f *FakeLife) Install(
	_ context.Context,
	path string,
) (
	*registry.Record,
	error,
) {
	f.Steps = append(f.Steps, "install "+path)
	return f.Record, f.Fail
}

func (f *FakeLife) Uninstall(
	_ context.Context,
	id domain.ExtensionID,
) error {
	f.Steps = append(f.Steps, "uninstall "+id.String())
	return f.Fail
}

func (f *FakeLife) Enable(
	_ context.Context,
	id domain.ExtensionID,
) error {
	f.Steps = append(f.Steps, "enable "+id.String())
	return f.Fail
}

func (f *FakeLife) Disable(
	_ context.Context,
	id domain.ExtensionID,
) error {
	f.Steps = append(f.Steps, "disable "+id.String())
	return f.Fail
}

func (f *FakeLife) Restart(
	id domain.ExtensionID,
) {
	f.Steps = append(f.Steps, "restart "+id.String())
}

func (f *FakeLife) List(
	context.Context,
) (
	[]*registry.Record,
	error,
) {
	return []*registry.Record{f.Record}, f.Fail
}

func (f *FakeLife) Entry(
	domain.ExtensionID,
) (
	registry.Entry,
	bool,
) {
	if f.Declared == nil {
		return registry.Entry{}, false
	}
	return *f.Declared, true
}
