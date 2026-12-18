package folder_test

import (
	"bytes"
	"errors"
	"reflect"
	"testing"

	"go.bytecodealliance.org/cm"

	witfolders "github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/folders"
	"github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/types"
	"github.com/char2cs/crowbar/extensions/git/internal/fake"
	"github.com/char2cs/crowbar/extensions/git/internal/fake/fault"
	fakefolder "github.com/char2cs/crowbar/extensions/git/internal/fake/folder"
	"github.com/char2cs/crowbar/extensions/git/internal/guest"
	"github.com/char2cs/crowbar/extensions/git/internal/host/folder"
)

type (
	folderResult = cm.Result[witfolders.FolderShape, types.Folder, types.Error]
	listResult   = cm.Result[witfolders.ErrorShape, cm.List[types.Folder], types.Error]
	textResult   = cm.Result[witfolders.ErrorShape, string, types.Error]
	unitResult   = cm.Result[types.Error, struct{}, types.Error]
)

func newPort(t *testing.T) (
	port *folder.Port,
	host *fake.Host,
) {
	t.Helper()
	host = fake.NewHost(t.TempDir())
	return folder.New(tableOver(host.Folders)), host
}

func tableOver(store *fakefolder.Folders) folder.Imports {
	return folder.Imports{
		Upsert: func(
			spec types.FolderSpec,
			expectedRev cm.Option[uint64],
		) folderResult {
			stored, err := store.Upsert(toFakeSpec(spec), expectedRev.Some())
			if err != nil {
				return cm.Err[folderResult](toBindingError(err))
			}
			return cm.OK[folderResult](toBindingFolder(stored))
		},
		Remove: func(
			spaceID string,
			key types.FolderKey,
		) unitResult {
			return toUnit(store.Remove(spaceID, string(key)))
		},
		List: func(spaceID string) listResult {
			listed, err := store.List(spaceID)
			if err != nil {
				return cm.Err[listResult](toBindingError(err))
			}
			bound := make([]types.Folder, 0, len(listed))
			for _, folder := range listed {
				bound = append(bound, toBindingFolder(folder))
			}
			return cm.OK[listResult](cm.ToList(bound))
		},
		AllocatePath: func(
			spaceID string,
			hint string,
		) textResult {
			return toText(store.AllocatePath(spaceID, hint))
		},
		PutIcon: func(image cm.List[uint8]) textResult {
			return toText(store.PutIcon(image.Slice()))
		},
		SetIgnorePatterns: func(
			spaceID string,
			key types.FolderKey,
			patterns cm.List[string],
		) unitResult {
			return toUnit(store.SetIgnorePatterns(spaceID, string(key), patterns.Slice()))
		},
	}
}

func toUnit(err error) unitResult {
	if err != nil {
		return cm.Err[unitResult](toBindingError(err))
	}
	return cm.OK[unitResult](struct{}{})
}

func toText(
	text string,
	err error,
) textResult {
	if err != nil {
		return cm.Err[textResult](toBindingError(err))
	}
	return cm.OK[textResult](text)
}

func toBindingError(err error) types.Error {
	var failure fault.Error
	if !errors.As(err, &failure) {
		return types.ErrorFailed(err.Error())
	}
	switch failure.Kind {
	case fault.KindDeniedRefused:
		return types.ErrorDenied(types.DenialRefused(failure.Message))
	case fault.KindDeniedNeedsApproval:
		return types.ErrorDenied(types.DenialNeedsApproval(failure.Message))
	case fault.KindUnavailable:
		return types.ErrorUnavailable(failure.Message)
	case fault.KindInvalid:
		return types.ErrorInvalid(failure.Message)
	case fault.KindNotFound:
		return types.ErrorNotFound(failure.Message)
	case fault.KindConflict:
		return types.ErrorConflict(failure.Revision)
	case fault.KindTimeout:
		return types.ErrorTimeout()
	case fault.KindCancelled:
		return types.ErrorCancelled()
	case fault.KindFull:
		return types.ErrorFull()
	}
	return types.ErrorFailed(failure.Message)
}

func toFakeSpec(spec types.FolderSpec) fakefolder.FolderSpec {
	return fakefolder.FolderSpec{
		SpaceID:   spec.SpaceID,
		Key:       string(spec.Key),
		Parent:    toFakeKey(spec.Parent),
		Path:      spec.Path.Some(),
		Style:     toFakeStyle(spec.Style),
		State:     toFakeState(spec.State),
		ForThread: spec.ForThread.Some(),
	}
}

func toFakeKey(key cm.Option[types.FolderKey]) *string {
	held := key.Some()
	if held == nil {
		return nil
	}
	text := string(*held)
	return &text
}

func toFakeStyle(style types.Style) fakefolder.Style {
	return fakefolder.Style{
		Icon:      style.Icon,
		Font:      style.Font.String(),
		Label:     style.Label,
		Subtext:   style.Subtext.Some(),
		TitleFrom: style.TitleFrom.String(),
		View:      style.View.Some(),
	}
}

func toFakeState(state types.FolderState) fakefolder.FolderState {
	if detail := state.Busy(); detail != nil {
		return fakefolder.FolderState{Phase: fakefolder.PhaseBusy, Detail: *detail}
	}
	if detail := state.Failed(); detail != nil {
		return fakefolder.FolderState{Phase: fakefolder.PhaseFailed, Detail: *detail}
	}
	return fakefolder.FolderState{Phase: fakefolder.PhaseReady}
}

func toBindingFolder(folder fakefolder.Folder) types.Folder {
	return types.Folder{
		Spec:     toBindingSpec(folder.Spec),
		ID:       folder.ID,
		Rev:      folder.Rev,
		Detached: folder.Detached,
	}
}

func toBindingSpec(spec fakefolder.FolderSpec) types.FolderSpec {
	return types.FolderSpec{
		SpaceID:   spec.SpaceID,
		Key:       types.FolderKey(spec.Key),
		Parent:    toBindingKey(spec.Parent),
		Path:      toOption(spec.Path),
		Style:     toBindingStyle(spec.Style),
		State:     toBindingState(spec.State),
		ForThread: toOption(spec.ForThread),
	}
}

func toOption(value *string) cm.Option[string] {
	if value == nil {
		return cm.None[string]()
	}
	return cm.Some(*value)
}

func toBindingKey(key *string) cm.Option[types.FolderKey] {
	if key == nil {
		return cm.None[types.FolderKey]()
	}
	return cm.Some(types.FolderKey(*key))
}

func toBindingStyle(style fakefolder.Style) types.Style {
	return types.Style{
		Icon:      style.Icon,
		Font:      toBindingFont(style.Font),
		Label:     style.Label,
		Subtext:   toOption(style.Subtext),
		TitleFrom: toBindingTitleFrom(style.TitleFrom),
		View:      toOption(style.View),
	}
}

func toBindingFont(font string) types.Font {
	switch font {
	case "heading":
		return types.FontHeading
	case "mono":
		return types.FontMono
	}
	return types.FontText
}

func toBindingTitleFrom(source string) types.TitleFrom {
	if source == "thread" {
		return types.TitleFromThread
	}
	return types.TitleFromLabel
}

func toBindingState(state fakefolder.FolderState) types.FolderState {
	switch state.Phase {
	case fakefolder.PhaseBusy:
		return types.FolderStateBusy(state.Detail)
	case fakefolder.PhaseFailed:
		return types.FolderStateFailed(state.Detail)
	}
	return types.FolderStateReady()
}

func repoSpec(
	space string,
	key string,
) folder.Spec {
	return folder.Spec{
		SpaceID: space,
		Key:     key,
		Style:   folder.Style{Font: folder.FontText, Label: key, TitleFrom: folder.TitleFromLabel},
		State:   folder.State{Phase: folder.PhaseReady},
	}
}

func failureOf(
	t *testing.T,
	err error,
) guest.Error {
	t.Helper()
	if err == nil {
		t.Fatal("want an error, got nil")
	}
	return guest.AsError(err)
}

func requireKind(
	t *testing.T,
	err error,
	want guest.ErrorKind,
) {
	t.Helper()
	if got := failureOf(t, err).Kind; got != want {
		t.Fatalf("kind = %s, want %s (%v)", got, want, err)
	}
}

func requireNoError(
	t *testing.T,
	err error,
) {
	t.Helper()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

type upsertCase struct {
	name     string
	seed     bool
	expected *uint64
	wantRev  uint64
	conflict uint64
}

func (c upsertCase) run(t *testing.T) {
	port, _ := newPort(t)
	if c.seed {
		_, err := port.Upsert(repoSpec("s1", "repo:/a"), nil)
		requireNoError(t, err)
	}
	folder, err := port.Upsert(repoSpec("s1", "repo:/a"), c.expected)
	if c.conflict != 0 {
		requireRevision(t, err, c.conflict)
		return
	}
	requireNoError(t, err)
	requireStored(t, port, folder, c.wantRev)
}

func requireRevision(
	t *testing.T,
	err error,
	want uint64,
) {
	t.Helper()
	if got := failureOf(t, err).Revision; got != want {
		t.Fatalf("revision = %d, want %d", got, want)
	}
}

func requireStored(
	t *testing.T,
	port *folder.Port,
	folder folder.Folder,
	wantRev uint64,
) {
	t.Helper()
	if folder.Rev != wantRev || folder.ID == "" {
		t.Fatalf("folder = %+v, want rev %d with an id", folder, wantRev)
	}
	listed, err := port.List("s1")
	requireNoError(t, err)
	if len(listed) != 1 || listed[0].Rev != wantRev {
		t.Fatalf("listed = %+v", listed)
	}
}

func TestUpsertThenListRoundTrips(t *testing.T) {
	cases := []upsertCase{
		{name: "creates", wantRev: 1},
		{name: "updates at the current revision", seed: true, expected: revision(1), wantRev: 2},
		{name: "conflicts on a stale revision", seed: true, expected: revision(7), conflict: 1},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

type keyedCase struct {
	name string
	key  string
	want guest.ErrorKind
}

func seededPort(t *testing.T) (
	port *folder.Port,
	host *fake.Host,
) {
	port, host = newPort(t)
	_, err := port.Upsert(repoSpec("s1", "repo:/a"), nil)
	requireNoError(t, err)
	return port, host
}

func (c keyedCase) runRemove(t *testing.T) {
	port, _ := seededPort(t)
	err := port.Remove("s1", c.key)
	if c.want != "" {
		requireKind(t, err, c.want)
		return
	}
	requireNoError(t, err)
	listed, err := port.List("s1")
	requireNoError(t, err)
	if len(listed) != 0 {
		t.Fatalf("listed = %+v", listed)
	}
}

func (c keyedCase) runIgnore(t *testing.T) {
	port, host := seededPort(t)
	err := port.SetIgnorePatterns("s1", c.key, []string{"build/", "*.log"})
	if c.want != "" {
		requireKind(t, err, c.want)
		return
	}
	requireNoError(t, err)
	got := host.Folders.IgnorePatterns("s1", c.key)
	if len(got) != 2 || got[0] != "build/" {
		t.Fatalf("patterns = %v", got)
	}
}

func keyedCases() []keyedCase {
	return []keyedCase{
		{name: "known key", key: "repo:/a"},
		{name: "unknown key", key: "repo:/b", want: guest.KindNotFound},
	}
}

func TestRemoveDeletesAndRefusesUnknownKeys(t *testing.T) {
	for _, tc := range keyedCases() {
		t.Run(tc.name, tc.runRemove)
	}
}

func TestSetIgnorePatterns(t *testing.T) {
	for _, tc := range keyedCases() {
		t.Run(tc.name, tc.runIgnore)
	}
}

func TestAllocatePathRecordsTheHint(t *testing.T) {
	port, host := newPort(t)
	first, err := port.AllocatePath("s1", "repo")
	requireNoError(t, err)
	second, err := port.AllocatePath("s1", "repo")
	requireNoError(t, err)
	recorded := host.Folders.Allocations()
	want := []fakefolder.Allocation{
		{SpaceID: "s1", Hint: "repo", Path: first},
		{SpaceID: "s1", Hint: "repo", Path: second},
	}
	if first == second || !reflect.DeepEqual(recorded, want) {
		t.Fatalf("paths %q %q recorded %+v", first, second, recorded)
	}
}

func TestPutIconStoresTheImage(t *testing.T) {
	port, host := newPort(t)
	image := []byte{1, 2, 3}
	reference, err := port.PutIcon(image)
	requireNoError(t, err)
	stored, found := host.Folders.Icon(reference)
	if !found || !bytes.Equal(stored, image) {
		t.Fatalf("icon %q = %v, found %v", reference, stored, found)
	}
}

func revision(value uint64) *uint64 {
	return &value
}
