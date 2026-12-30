package extension_test

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/usecase/extension"
	domainextension "github.com/char2cs/crowbar/api/internal/domain/extension"
	domainhealth "github.com/char2cs/crowbar/api/internal/domain/extension/health"
	"github.com/char2cs/crowbar/api/internal/domain/extension/notice"
	"github.com/char2cs/crowbar/api/internal/domain/tool"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry"
	"github.com/char2cs/crowbar/api/internal/engine/extension/shape"
)

type fakeLife struct {
	steps []string
}

func (f *fakeLife) Review(
	context.Context,
	domainextension.ID,
) (
	string,
	error,
) {
	return "", nil
}

func (f *fakeLife) Install(
	_ context.Context,
	path string,
) (
	*registry.Record,
	domainextension.InstallResult,
	error,
) {
	f.steps = append(f.steps, "install "+path)
	return &registry.Record{ID: "demo"}, domainextension.Installed, nil
}

func (f *fakeLife) Accept(
	context.Context,
	domainextension.ID,
	registry.Decision,
) error {
	return nil
}

func (f *fakeLife) Find(
	context.Context,
	domainextension.ID,
) (
	*registry.Record,
	error,
) {
	return nil, nil
}

func (f *fakeLife) Uninstall(
	context.Context,
	domainextension.ID,
) error {
	return nil
}

func (f *fakeLife) Enable(
	_ context.Context,
	id domainextension.ID,
	decision registry.Decision,
) error {
	f.steps = append(f.steps, "enable "+id.String()+" by "+decision.Client)
	return nil
}

func (f *fakeLife) Disable(
	context.Context,
	domainextension.ID,
) error {
	return nil
}

func (f *fakeLife) Restart(
	domainextension.ID,
) {
}

func (f *fakeLife) List(
	context.Context,
) (
	[]*registry.Record,
	error,
) {
	return nil, nil
}

func (f *fakeLife) Entry(
	domainextension.ID,
) (
	registry.Entry,
	bool,
) {
	return registry.Entry{}, false
}

func (f *fakeLife) Waiting(
	context.Context,
	domainextension.ID,
) (
	notice.Review[registry.Entry],
	bool,
	error,
) {
	return notice.Review[registry.Entry]{}, false, nil
}

func (f *fakeLife) StatusLines(
	domainextension.ID,
) []notice.StatusLine {
	return nil
}

func (f *fakeLife) Facts(
	domainextension.ID,
) notice.Facts {
	return notice.Facts{}
}

func (f *fakeLife) LeftOutBy(
	context.Context,
	domainextension.ID,
) (
	[]tool.Limits,
	error,
) {
	return nil, nil
}

func (f *fakeLife) Health(
	domainextension.ID,
) domainhealth.Health {
	return domainhealth.Health{}
}

func (f *fakeLife) KeychainAvailable(
	context.Context,
) (
	bool,
	error,
) {
	return true, nil
}

func (f *fakeLife) Grants(
	context.Context,
	domainextension.ID,
) (
	[]registry.Grant,
	error,
) {
	return nil, nil
}

func (f *fakeLife) Now() time.Time {
	return time.Unix(1, 0)
}

func (f *fakeLife) Contributions() registry.Snapshot {
	return registry.Snapshot{Revision: 7}
}

func (f *fakeLife) Catalogue() registry.Catalogue {
	return registry.Catalogue{Revision: 9}
}

func (f *fakeLife) SafeMode() shape.SafeMode {
	return shape.SafeMode{}
}

func TestNewWiresEveryRole(t *testing.T) {
	t.Parallel()
	life := &fakeLife{}
	cases := extension.New(life, life, life, life, life, life, life)

	_, installErr := cases.Installs.Install(context.Background(), "/tmp/a.crowbar-ext")
	enableErr := cases.Power.Enable(context.Background(), "demo", "phone", "")

	require.NoError(t, installErr)
	require.NoError(t, enableErr)
	assert.Equal(t, []string{"install /tmp/a.crowbar-ext", "enable demo by phone"}, life.steps)
	assert.Equal(t, uint64(7), cases.Reads.Contributions().Cursor)
}
