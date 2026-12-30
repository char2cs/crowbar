package api_test

import (
	"context"
	"crypto/tls"
	"net/http"
	"net/http/httptest"
	"regexp"
	"slices"
	"strings"
	"sync"
	"testing"
	"testing/fstest"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	crowbarapi "github.com/char2cs/crowbar/api/internal/api"
	"github.com/char2cs/crowbar/api/internal/api/hooklistener"
	"github.com/char2cs/crowbar/api/internal/api/middleware/idempotency"
	"github.com/char2cs/crowbar/api/internal/api/route/capability/decoration"
	"github.com/char2cs/crowbar/api/internal/api/route/capability/document"
	"github.com/char2cs/crowbar/api/internal/api/route/capability/ext"
	"github.com/char2cs/crowbar/api/internal/api/route/capability/relay"
	"github.com/char2cs/crowbar/api/internal/api/route/capability/runner"
	"github.com/char2cs/crowbar/api/internal/api/route/capability/slot"
	operationroute "github.com/char2cs/crowbar/api/internal/api/route/resource/operation"
	"github.com/char2cs/crowbar/api/internal/api/route/resource/pair"
	"github.com/char2cs/crowbar/api/internal/api/route/system/catalogue"
	"github.com/char2cs/crowbar/api/internal/api/route/system/hello"
	"github.com/char2cs/crowbar/api/internal/api/stream"
	browseraccess "github.com/char2cs/crowbar/api/internal/app/access/browser"
	fileaccess "github.com/char2cs/crowbar/api/internal/app/access/file"
	"github.com/char2cs/crowbar/api/internal/app/access/lsp/assistance"
	"github.com/char2cs/crowbar/api/internal/app/access/lsp/navigation"
	"github.com/char2cs/crowbar/api/internal/app/access/lsp/server"
	"github.com/char2cs/crowbar/api/internal/app/access/lsp/tracking"
	searchaccess "github.com/char2cs/crowbar/api/internal/app/access/search"
	terminalattachment "github.com/char2cs/crowbar/api/internal/app/access/terminal/attachment"
	"github.com/char2cs/crowbar/api/internal/app/access/terminal/launcher"
	"github.com/char2cs/crowbar/api/internal/app/access/terminal/profile"
	"github.com/char2cs/crowbar/api/internal/app/access/terminal/reaper"
	"github.com/char2cs/crowbar/api/internal/app/access/terminal/roster"
	"github.com/char2cs/crowbar/api/internal/app/access/terminal/theme"
	"github.com/char2cs/crowbar/api/internal/app/usecase/extension/contribution"
	"github.com/char2cs/crowbar/api/internal/app/usecase/extension/installation"
	"github.com/char2cs/crowbar/api/internal/app/usecase/extension/power"
	folderusecase "github.com/char2cs/crowbar/api/internal/app/usecase/folder"
	"github.com/char2cs/crowbar/api/internal/app/usecase/folder/arrangement"
	folderread "github.com/char2cs/crowbar/api/internal/app/usecase/folder/reading"
	"github.com/char2cs/crowbar/api/internal/app/usecase/folder/writing"
	permissionusecase "github.com/char2cs/crowbar/api/internal/app/usecase/permission"
	providerusecase "github.com/char2cs/crowbar/api/internal/app/usecase/provider"
	"github.com/char2cs/crowbar/api/internal/app/usecase/provider/catalog"
	"github.com/char2cs/crowbar/api/internal/app/usecase/provider/manifest"
	"github.com/char2cs/crowbar/api/internal/app/usecase/provider/selection"
	"github.com/char2cs/crowbar/api/internal/app/usecase/provider/slash"
	settingread "github.com/char2cs/crowbar/api/internal/app/usecase/setting/reading"
	settingwrite "github.com/char2cs/crowbar/api/internal/app/usecase/setting/writing"
	spacecreation "github.com/char2cs/crowbar/api/internal/app/usecase/space/creation"
	spaceedit "github.com/char2cs/crowbar/api/internal/app/usecase/space/editing"
	"github.com/char2cs/crowbar/api/internal/app/usecase/space/icon"
	spaceread "github.com/char2cs/crowbar/api/internal/app/usecase/space/reading"
	"github.com/char2cs/crowbar/api/internal/app/usecase/space/removal"
	threadusecase "github.com/char2cs/crowbar/api/internal/app/usecase/thread"
	"github.com/char2cs/crowbar/api/internal/app/usecase/thread/artifact"
	"github.com/char2cs/crowbar/api/internal/app/usecase/thread/attachment"
	"github.com/char2cs/crowbar/api/internal/app/usecase/thread/creation"
	"github.com/char2cs/crowbar/api/internal/app/usecase/thread/edit"
	"github.com/char2cs/crowbar/api/internal/app/usecase/thread/feed"
	"github.com/char2cs/crowbar/api/internal/app/usecase/thread/halt"
	"github.com/char2cs/crowbar/api/internal/app/usecase/thread/message"
	"github.com/char2cs/crowbar/api/internal/app/usecase/thread/read"
	"github.com/char2cs/crowbar/api/internal/app/usecase/thread/reply"
	"github.com/char2cs/crowbar/api/internal/app/usecase/thread/session"
	"github.com/char2cs/crowbar/api/internal/app/usecase/thread/structure"
	"github.com/char2cs/crowbar/api/internal/app/usecase/thread/surface"
	"github.com/char2cs/crowbar/api/internal/app/usecase/thread/upload"
	coreexposure "github.com/char2cs/crowbar/api/internal/core/exposure"
	"github.com/char2cs/crowbar/api/internal/core/logring"
	"github.com/char2cs/crowbar/api/internal/core/perf"
	domainclient "github.com/char2cs/crowbar/api/internal/domain/client"
	domainoperation "github.com/char2cs/crowbar/api/internal/domain/operation"
	"github.com/char2cs/crowbar/api/internal/domain/space"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
)

type (
	stubbrowseraccessAccess        struct{ browseraccess.Access }
	stubdecorationSnapshotter      struct{ decoration.Snapshotter }
	stubdocumentReader             struct{ document.Reader }
	stubdocumentWriter             struct{ document.Writer }
	stubextActions                 struct{ ext.Actions }
	stubextFiles                   struct{ ext.Files }
	stubextStatuses                struct{ ext.Statuses }
	stubextensionusecaseInstalls   struct{ installation.Installs }
	stubextensionusecasePower      struct{ power.Power }
	stubextensionusecaseReader     struct{ contribution.Reader }
	stubfileaccessChanger          struct{ fileaccess.Changer }
	stubfileaccessMaker            struct{ fileaccess.Maker }
	stubfileaccessViewer           struct{ fileaccess.Viewer }
	stubfolderusecaseArranger      struct{ arrangement.Arranger }
	stubfolderusecaseReader        struct{ folderread.Reader }
	stubfolderusecaseWriter        struct{ writing.Writer }
	stublspaccessActions           struct{ assistance.Actions }
	stublspaccessAssistant         struct{ assistance.Assistant }
	stublspaccessCommander         struct{ server.Commander }
	stublspaccessLifecycle         struct{ server.Lifecycle }
	stublspaccessNavigator         struct{ navigation.Navigator }
	stublspaccessObserver          struct{ tracking.Observer }
	stublspaccessOpener            struct{ tracking.Opener }
	stublspaccessOutline           struct{ navigation.Outline }
	stuboperationrouteDismisser    struct{ operationroute.Dismisser }
	stuboperationrouteReader       struct{ operationroute.Reader }
	stubpairCodes                  struct{ pair.Codes }
	stubpermissionusecaseApprovals struct{ permissionusecase.Approvals }
	stubproviderusecaseCatalog     struct{ catalog.Catalog }
	stubproviderusecaseDescriptors struct{}
)

func (stubproviderusecaseDescriptors) Descriptors(
	context.Context,
) (
	[]descriptor.Report,
	error,
) {
	return nil, nil
}

func (stubproviderusecaseDescriptors) UploadDescriptor(
	context.Context,
	[]byte,
) (
	string,
	error,
) {
	return "", nil
}

func (stubproviderusecaseDescriptors) RemoveDescriptor(
	context.Context,
	string,
) error {
	return nil
}

type (
	stubproviderusecaseManifest     struct{ manifest.Manifest }
	stubproviderusecaseSelection    struct{ selection.Selection }
	stubproviderusecaseSlash        struct{ slash.Slash }
	stubrelayAccess                 struct{ relay.Access }
	stubrunnerHooks                 struct{ runner.Hooks }
	stubrunnerMCP                   struct{ runner.MCP }
	stubsearchaccessAccess          struct{ searchaccess.Access }
	stubsettingusecaseReader        struct{ settingread.Reader }
	stubsettingusecaseWriter        struct{ settingwrite.Writer }
	stubslotReader                  struct{ slot.Reader }
	stubspaceusecaseCreator         struct{ spacecreation.Creator }
	stubspaceusecaseDeletions       struct{ spaceread.Deletions }
	stubspaceusecaseEditor          struct{ spaceedit.Editor }
	stubspaceusecaseIcons           struct{ icon.Icon }
	stubspaceusecaseReader          struct{ spaceread.Reader }
	stubspaceusecaseRemover         struct{ removal.Remover }
	stubterminalaccessAttachment    struct{ terminalattachment.Attachment }
	stubterminalaccessLauncher      struct{ launcher.Launcher }
	stubterminalaccessProfileEditor struct{ profile.Editor }
	stubterminalaccessProfiles      struct{ profile.Lister }
	stubterminalaccessReaper        struct{ reaper.Reaper }
	stubterminalaccessRoster        struct{ roster.Roster }
	stubterminalaccessTheme         struct{ theme.Theme }
	stubthreadusecaseAnswers        struct{ reply.Answers }
	stubthreadusecaseArtifacts      struct{ artifact.Artifact }
	stubthreadusecaseAttachments    struct{ attachment.Attachment }
	stubthreadusecaseCreation       struct{ creation.Creation }
	stubthreadusecaseEdits          struct{ edit.Edit }
	stubthreadusecaseFeeds          struct{ feed.Feed }
	stubthreadusecaseHalts          struct{ halt.Halt }
	stubthreadusecasePrompts        struct{ message.Prompts }
	stubthreadusecaseReads          struct{ read.Read }
	stubthreadusecaseSessions       struct{ session.Session }
	stubthreadusecaseStructure      struct{ structure.Structure }
	stubthreadusecaseSurface        struct{ surface.Surface }
	stubthreadusecaseUploads        struct{ upload.Upload }
)

type fakeClients struct {
	clients []domainclient.Client
}

func (f fakeClients) List(
	context.Context,
) (
	[]domainclient.Client,
	error,
) {
	return f.clients, nil
}

func (f fakeClients) Revoke(
	context.Context,
	string,
	time.Time,
) error {
	return nil
}

type fakeController struct {
	operationroute.Controller
	mu        sync.Mutex
	cancelled []string
}

func (f *fakeController) Cancel(
	_ context.Context,
	id string,
) (
	domainoperation.Operation,
	error,
) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.cancelled = append(f.cancelled, id)
	return domainoperation.Operation{ID: id}, nil
}

func (f *fakeController) cancelCount() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return len(f.cancelled)
}

type fakeStore struct {
	mu      sync.Mutex
	results map[string][]byte
}

func (f *fakeStore) Reserve(
	_ context.Context,
	client string,
	key string,
) (
	idempotency.Outcome,
	error,
) {
	f.mu.Lock()
	defer f.mu.Unlock()
	result, held := f.results[client+"/"+key]
	if !held {
		f.results[client+"/"+key] = nil
		return idempotency.Outcome{State: idempotency.Reserved}, nil
	}
	if result == nil {
		return idempotency.Outcome{State: idempotency.Pending}, nil
	}
	return idempotency.Outcome{State: idempotency.Completed, Result: result}, nil
}

func (f *fakeStore) Complete(
	_ context.Context,
	client string,
	key string,
	result []byte,
) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.results[client+"/"+key] = result
	return nil
}

type fakeExposure struct{}

func (fakeExposure) Status() coreexposure.Status {
	return coreexposure.Status{Fingerprint: testFingerprint}
}

func (fakeExposure) Enable(
	string,
) (
	coreexposure.Status,
	error,
) {
	return coreexposure.Status{}, nil
}

func (fakeExposure) Disable() (
	coreexposure.Status,
	error,
) {
	return coreexposure.Status{}, nil
}

type fakeCatalogue struct{}

func (fakeCatalogue) Catalogue() catalogue.View {
	return catalogue.View{Revision: catalogueRevision}
}

type fakeDeadLetters struct{}

func (fakeDeadLetters) DeadLetterCount(
	context.Context,
) (
	int,
	error,
) {
	return 0, nil
}

type fakeHub struct {
	stream.HandlerHub
}

const (
	testFingerprint   = "SHA256:aaaa bbbb cccc dddd eeee ffff"
	catalogueRevision = 7
	runnerToken       = "runner-token"
	clientToken       = "client-token"
	notPairedMessage  = "client is not paired"
)

type fixture struct {
	handler    http.Handler
	controller *fakeController
	icons      *fakeSpaceIcons
	ring       *perf.Ring
}

type fakeSpaces struct {
	spaceread.Reader
}

func (fakeSpaces) Get(
	_ context.Context,
	id string,
) (
	space.Space,
	error,
) {
	return space.Space{ID: id, Icon: space.Icon{HasImage: true}}, nil
}

type fakeSpaceIcons struct {
	icon.Icon
	mu     sync.Mutex
	images []string
	emojis []string
}

func (f *fakeSpaceIcons) SetImage(
	_ context.Context,
	id string,
) (
	space.Space,
	error,
) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.images = append(f.images, id)
	return space.Space{ID: id}, nil
}

func (f *fakeSpaceIcons) SetEmoji(
	_ context.Context,
	id string,
	emoji string,
) (
	space.Space,
	error,
) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.emojis = append(f.emojis, id+emoji)
	return space.Space{ID: id}, nil
}

func (f *fakeSpaceIcons) ClearIcon(
	_ context.Context,
	id string,
) (
	space.Space,
	error,
) {
	return space.Space{ID: id}, nil
}

func (f *fakeSpaceIcons) stored() (
	images []string,
	emojis []string,
) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return slices.Clone(f.images), slices.Clone(f.emojis)
}

func newFixture(
	t *testing.T,
	clients []domainclient.Client,
) fixture {
	t.Helper()
	return newFixtureAt(t, clients, t.TempDir())
}

func newFixtureAt(
	t *testing.T,
	clients []domainclient.Client,
	home string,
) fixture {
	t.Helper()
	gin.SetMode(gin.TestMode)
	controller := &fakeController{}
	icons := &fakeSpaceIcons{}
	ring := perf.New()
	cases := crowbarapi.UseCases{
		Clients:             fakeClients{clients: clients},
		OperationController: controller,
		SpaceReader:         stubspaceusecaseReader{},
		SpaceCreator:        stubspaceusecaseCreator{},
		SpaceEditor:         stubspaceusecaseEditor{},
		SpaceIcons:          stubspaceusecaseIcons{},
		SpaceRemover:        stubspaceusecaseRemover{},
		SpaceDeletions:      stubspaceusecaseDeletions{},
		Permissions:         stubpermissionusecaseApprovals{},
		ExtensionInstalls:   stubextensionusecaseInstalls{},
		ExtensionPower:      stubextensionusecasePower{},
		ExtensionReader:     stubextensionusecaseReader{},
		SettingReader:       stubsettingusecaseReader{},
		SettingWriter:       stubsettingusecaseWriter{},
		OperationReader:     stuboperationrouteReader{},
		OperationDismisser:  stuboperationrouteDismisser{},
		Slots:               stubslotReader{},
		PairCodes:           stubpairCodes{},
		Folders: folderusecase.Usecase{
			Reader:   stubfolderusecaseReader{},
			Writer:   stubfolderusecaseWriter{},
			Arranger: stubfolderusecaseArranger{},
		},
		Threads: threadusecase.Usecase{
			Creation:    stubthreadusecaseCreation{},
			Reads:       stubthreadusecaseReads{},
			Edits:       stubthreadusecaseEdits{},
			Surface:     stubthreadusecaseSurface{},
			Structure:   stubthreadusecaseStructure{},
			Prompts:     stubthreadusecasePrompts{},
			Answers:     stubthreadusecaseAnswers{},
			Halts:       stubthreadusecaseHalts{},
			Sessions:    stubthreadusecaseSessions{},
			Attachments: stubthreadusecaseAttachments{},
			Uploads:     stubthreadusecaseUploads{},
			Feeds:       stubthreadusecaseFeeds{},
			Artifacts:   stubthreadusecaseArtifacts{},
		},
		Providers: providerusecase.Usecase{
			Catalog:     stubproviderusecaseCatalog{},
			Selection:   stubproviderusecaseSelection{},
			Manifest:    stubproviderusecaseManifest{},
			Descriptors: stubproviderusecaseDescriptors{},
			Slash:       stubproviderusecaseSlash{},
		},
	}
	access := crowbarapi.Access{
		FileViewer:         stubfileaccessViewer{},
		FileMaker:          stubfileaccessMaker{},
		FileChanger:        stubfileaccessChanger{},
		Search:             stubsearchaccessAccess{},
		TerminalLauncher:   stubterminalaccessLauncher{},
		TerminalRoster:     stubterminalaccessRoster{},
		TerminalReaper:     stubterminalaccessReaper{},
		TerminalAttachment: stubterminalaccessAttachment{},
		TerminalTheme:      stubterminalaccessTheme{},
		TerminalProfiles:   stubterminalaccessProfiles{},
		TerminalEditor:     stubterminalaccessProfileEditor{},
		Browser:            stubbrowseraccessAccess{},
		LSPAssistant:       stublspaccessAssistant{},
		LSPNavigator:       stublspaccessNavigator{},
		LSPActions:         stublspaccessActions{},
		LSPOutline:         stublspaccessOutline{},
		LSPCommander:       stublspaccessCommander{},
		LSPOpener:          stublspaccessOpener{},
		LSPObserver:        stublspaccessObserver{},
		LSPLifecycle:       stublspaccessLifecycle{},
		DocumentReader:     stubdocumentReader{},
		DocumentWriter:     stubdocumentWriter{},
		RunnerMCP:          stubrunnerMCP{},
		RunnerHooks:        stubrunnerHooks{},
		Relay:              stubrelayAccess{},
		ExtensionFiles:     stubextFiles{},
		ExtensionActions:   stubextActions{},
		ExtensionStatuses:  stubextStatuses{},
		Decorations:        stubdecorationSnapshotter{},
	}
	cases.SpaceReader = fakeSpaces{}
	cases.SpaceIcons = icons
	options := crowbarapi.Options{
		Exposure:           fakeExposure{},
		Catalogue:          fakeCatalogue{},
		DeadLetters:        fakeDeadLetters{},
		Idempotency:        &fakeStore{results: map[string][]byte{}},
		Logs:               logring.New(),
		Perf:               ring,
		StaticFS:           fstest.MapFS{"index.html": {Data: []byte("<html>app</html>")}},
		PreAuthReadTimeout: time.Minute,
		Home:               home,
		Version:            "0.1.0",
		Now:                time.Now,
	}
	return fixture{
		handler:    crowbarapi.New(cases, access, fakeHub{}, options).Handler(),
		controller: controller,
		icons:      icons,
		ring:       ring,
	}
}

type routeClass int

const (
	guarded routeClass = iota
	open
)

type route struct {
	method string
	path   string
	class  routeClass
}

func inventory() []route {
	return []route{
		{http.MethodGet, "/v1/hello", open},
		{http.MethodPost, "/v1/pair", open},
		{http.MethodGet, "/v1/runners/:segid/mcp/:server", open},
		{http.MethodPost, "/v1/runners/:segid/mcp/:server", open},
		{http.MethodPost, "/v1/spaces/:id/runners/:segid/hooks/:provider/:event", open},
		{http.MethodPost, "/v1/relays/:relay/mcp/:server", open},

		{http.MethodPost, "/v1/pair/code", guarded},
		{http.MethodGet, "/v1/access", guarded},
		{http.MethodPut, "/v1/access", guarded},
		{http.MethodGet, "/v1/catalogue", guarded},
		{http.MethodGet, "/v1/health", guarded},
		{http.MethodGet, "/v1/console/logs", guarded},
		{http.MethodGet, "/v1/system/browse", guarded},
		{http.MethodGet, "/v1/system/perf", guarded},
		{http.MethodPost, "/v1/system/perf", guarded},
		{http.MethodGet, "/v1/stream", guarded},
		{http.MethodGet, "/v1/clients", guarded},
		{http.MethodDelete, "/v1/clients/:id", guarded},
		{http.MethodGet, "/v1/permissions", guarded},
		{http.MethodPost, "/v1/permissions", guarded},
		{http.MethodDelete, "/v1/permissions/:id", guarded},
		{http.MethodGet, "/v1/extensions", guarded},
		{http.MethodPost, "/v1/extensions", guarded},
		{http.MethodGet, "/v1/extensions/contributions", guarded},
		{http.MethodDelete, "/v1/extensions/:id", guarded},
		{http.MethodPost, "/v1/extensions/:id/enable", guarded},
		{http.MethodPost, "/v1/extensions/:id/disable", guarded},
		{http.MethodPost, "/v1/extensions/:id/accept", guarded},
		{http.MethodPost, "/v1/extensions/:id/restart", guarded},
		{http.MethodGet, "/v1/settings", guarded},
		{http.MethodGet, "/v1/settings/:key", guarded},
		{http.MethodPut, "/v1/settings/:key", guarded},
		{http.MethodDelete, "/v1/settings/:key", guarded},
		{http.MethodGet, "/v1/operations", guarded},
		{http.MethodDelete, "/v1/operations/:id", guarded},
		{http.MethodPost, "/v1/operations/:id/cancel", guarded},
		{http.MethodPost, "/v1/operations/:id/retry", guarded},
		{http.MethodGet, "/v1/providers", guarded},
		{http.MethodPut, "/v1/providers", guarded},
		{http.MethodGet, "/v1/providers/descriptors", guarded},
		{http.MethodPost, "/v1/providers/descriptors", guarded},
		{http.MethodDelete, "/v1/providers/descriptors/:id", guarded},
		{http.MethodGet, "/v1/providers/permission-level", guarded},
		{http.MethodPut, "/v1/providers/permission-level", guarded},
		{http.MethodGet, "/v1/providers/model-manifest-fetch", guarded},
		{http.MethodPut, "/v1/providers/model-manifest-fetch", guarded},
		{http.MethodGet, "/v1/slots/:slot", guarded},
		{http.MethodGet, "/v1/documents/content", guarded},
		{http.MethodPut, "/v1/documents/content", guarded},
		{http.MethodGet, "/v1/browser/peer", guarded},
		{http.MethodPost, "/v1/ext/:id/action", guarded},
		{http.MethodGet, "/v1/ext/:id/ui/*rel", guarded},
		{http.MethodGet, "/v1/ext/:id/status", guarded},
		{http.MethodGet, "/v1/terminal/theme", guarded},
		{http.MethodPut, "/v1/terminal/theme", guarded},
		{http.MethodGet, "/v1/terminal/profiles", guarded},
		{http.MethodPost, "/v1/terminal/profiles", guarded},
		{http.MethodGet, "/v1/terminal/profiles/:id", guarded},
		{http.MethodPut, "/v1/terminal/profiles/:id", guarded},
		{http.MethodDelete, "/v1/terminal/profiles/:id", guarded},

		{http.MethodGet, "/v1/spaces", guarded},
		{http.MethodPost, "/v1/spaces", guarded},
		{http.MethodGet, "/v1/spaces/:id", guarded},
		{http.MethodPatch, "/v1/spaces/:id", guarded},
		{http.MethodDelete, "/v1/spaces/:id", guarded},
		{http.MethodGet, "/v1/spaces/:id/icon", guarded},
		{http.MethodPut, "/v1/spaces/:id/icon", guarded},
		{http.MethodDelete, "/v1/spaces/:id/icon", guarded},
		{http.MethodPut, "/v1/spaces/:id/icon/emoji", guarded},
		{http.MethodGet, "/v1/spaces/:id/tree", guarded},
		{http.MethodPost, "/v1/spaces/:id/folders", guarded},
		{http.MethodPatch, "/v1/spaces/:id/folders/:fid", guarded},
		{http.MethodDelete, "/v1/spaces/:id/folders/:fid", guarded},
		{http.MethodPost, "/v1/spaces/:id/folders/:fid/retry", guarded},
		{http.MethodGet, "/v1/spaces/:id/folders/:fid/icon", guarded},
		{http.MethodGet, "/v1/spaces/:id/decorations", guarded},
		{http.MethodGet, "/v1/spaces/:id/files/tree", guarded},
		{http.MethodPost, "/v1/spaces/:id/files", guarded},
		{http.MethodPatch, "/v1/spaces/:id/files", guarded},
		{http.MethodDelete, "/v1/spaces/:id/files", guarded},
		{http.MethodPost, "/v1/spaces/:id/files/copy", guarded},
		{http.MethodGet, "/v1/spaces/:id/terminals", guarded},
		{http.MethodPost, "/v1/spaces/:id/terminals", guarded},
		{http.MethodDelete, "/v1/spaces/:id/terminals/:sessionId", guarded},
		{http.MethodGet, "/v1/spaces/:id/terminals/:sessionId/ws", guarded},
		{http.MethodGet, "/v1/spaces/:id/folders/:fid/files/tree", guarded},
		{http.MethodPost, "/v1/spaces/:id/folders/:fid/files", guarded},
		{http.MethodPatch, "/v1/spaces/:id/folders/:fid/files", guarded},
		{http.MethodDelete, "/v1/spaces/:id/folders/:fid/files", guarded},
		{http.MethodPost, "/v1/spaces/:id/folders/:fid/files/copy", guarded},
		{http.MethodGet, "/v1/spaces/:id/folders/:fid/terminals", guarded},
		{http.MethodPost, "/v1/spaces/:id/folders/:fid/terminals", guarded},
		{http.MethodDelete, "/v1/spaces/:id/folders/:fid/terminals/:sessionId", guarded},
		{http.MethodGet, "/v1/spaces/:id/folders/:fid/terminals/:sessionId/ws", guarded},

		{http.MethodGet, "/v1/threads/:id/files/tree", guarded},
		{http.MethodPost, "/v1/threads/:id/files", guarded},
		{http.MethodPatch, "/v1/threads/:id/files", guarded},
		{http.MethodDelete, "/v1/threads/:id/files", guarded},
		{http.MethodPost, "/v1/threads/:id/files/copy", guarded},
		{http.MethodPost, "/v1/threads/:id/search", guarded},
		{http.MethodPost, "/v1/threads/:id/search/replace", guarded},
		{http.MethodGet, "/v1/threads/:id/terminals", guarded},
		{http.MethodPost, "/v1/threads/:id/terminals", guarded},
		{http.MethodDelete, "/v1/threads/:id/terminals/:sessionId", guarded},
		{http.MethodGet, "/v1/threads/:id/terminals/:sessionId/ws", guarded},
		{http.MethodGet, "/v1/threads/:id/lsp/diagnostics", guarded},
		{http.MethodGet, "/v1/threads/:id/lsp/status", guarded},
		{http.MethodPost, "/v1/threads/:id/lsp/codeAction", guarded},
		{http.MethodPost, "/v1/threads/:id/lsp/codeLens", guarded},
		{http.MethodPost, "/v1/threads/:id/lsp/codeLensResolve", guarded},
		{http.MethodPost, "/v1/threads/:id/lsp/completion", guarded},
		{http.MethodPost, "/v1/threads/:id/lsp/definition", guarded},
		{http.MethodPost, "/v1/threads/:id/lsp/didChange", guarded},
		{http.MethodPost, "/v1/threads/:id/lsp/didClose", guarded},
		{http.MethodPost, "/v1/threads/:id/lsp/didOpen", guarded},
		{http.MethodPost, "/v1/threads/:id/lsp/didSave", guarded},
		{http.MethodPost, "/v1/threads/:id/lsp/documentSymbol", guarded},
		{http.MethodPost, "/v1/threads/:id/lsp/executeCommand", guarded},
		{http.MethodPost, "/v1/threads/:id/lsp/formatting", guarded},
		{http.MethodPost, "/v1/threads/:id/lsp/hover", guarded},
		{http.MethodPost, "/v1/threads/:id/lsp/references", guarded},
		{http.MethodPost, "/v1/threads/:id/lsp/rename", guarded},
		{http.MethodPost, "/v1/threads/:id/lsp/restart", guarded},
		{http.MethodPost, "/v1/threads/:id/lsp/semanticTokens", guarded},
		{http.MethodPost, "/v1/threads/:id/lsp/semanticTokensRange", guarded},
		{http.MethodPost, "/v1/threads/:id/lsp/signatureHelp", guarded},

		{http.MethodGet, "/v1/spaces/:id/threads", guarded},
		{http.MethodPost, "/v1/spaces/:id/threads", guarded},
		{http.MethodGet, "/v1/spaces/:id/threads/:threadId", guarded},
		{http.MethodDelete, "/v1/spaces/:id/threads/:threadId", guarded},
		{http.MethodPost, "/v1/spaces/:id/threads/:threadId/rename", guarded},
		{http.MethodPatch, "/v1/spaces/:id/threads/:threadId/selection", guarded},
		{http.MethodPut, "/v1/spaces/:id/threads/:threadId/permission-level", guarded},
		{http.MethodPatch, "/v1/spaces/:id/threads/:threadId/placement", guarded},
		{http.MethodPost, "/v1/spaces/:id/threads/:threadId/move/cancel", guarded},
		{http.MethodPost, "/v1/spaces/:id/threads/:threadId/switch-to-terminal", guarded},
		{http.MethodPost, "/v1/spaces/:id/threads/:threadId/switch-to-native", guarded},
		{http.MethodPost, "/v1/spaces/:id/threads/:threadId/prompts", guarded},
		{http.MethodPost, "/v1/spaces/:id/threads/:threadId/prompts/:requestId/retract", guarded},
		{http.MethodPost, "/v1/spaces/:id/threads/:threadId/choices/:choiceId/answer", guarded},
		{http.MethodPost, "/v1/spaces/:id/threads/:threadId/terminal-wait/answer", guarded},
		{http.MethodPost, "/v1/spaces/:id/threads/:threadId/switch", guarded},
		{http.MethodPost, "/v1/spaces/:id/threads/:threadId/resume", guarded},
		{http.MethodPost, "/v1/spaces/:id/threads/:threadId/retry", guarded},
		{http.MethodPost, "/v1/spaces/:id/threads/:threadId/compact", guarded},
		{http.MethodPost, "/v1/spaces/:id/threads/:threadId/shells/:shellId/stop", guarded},
		{http.MethodPost, "/v1/spaces/:id/threads/:threadId/stop", guarded},
		{http.MethodPost, "/v1/spaces/:id/threads/:threadId/kill", guarded},
		{http.MethodPost, "/v1/spaces/:id/threads/:threadId/attachments", guarded},
		{http.MethodPost, "/v1/spaces/:id/threads/:threadId/attachments/uploads", guarded},
		{http.MethodPut, "/v1/spaces/:id/threads/:threadId/attachments/uploads/:uploadId", guarded},
		{http.MethodDelete, "/v1/spaces/:id/threads/:threadId/attachments/uploads/:uploadId", guarded},
		{http.MethodPost, "/v1/spaces/:id/threads/:threadId/attachments/uploads/:uploadId/complete", guarded},
		{http.MethodGet, "/v1/spaces/:id/threads/:threadId/attachments/:file", guarded},
		{http.MethodHead, "/v1/spaces/:id/threads/:threadId/attachments/:file", guarded},
		{http.MethodGet, "/v1/spaces/:id/threads/:threadId/blobs/:ref", guarded},
		{http.MethodGet, "/v1/spaces/:id/threads/:threadId/handoff", guarded},
		{http.MethodGet, "/v1/spaces/:id/threads/:threadId/rows", guarded},
		{http.MethodGet, "/v1/spaces/:id/threads/:threadId/rows/:seq", guarded},
		{http.MethodGet, "/v1/spaces/:id/threads/:threadId/slash-catalog", guarded},
		{http.MethodGet, "/v1/spaces/:id/threads/:threadId/telemetry", guarded},
	}
}

func (r route) url() string {
	return regexp.MustCompile(`[:*][A-Za-z]+`).ReplaceAllString(r.path, "x")
}

func (r route) key() string {
	return r.method + " " + r.path
}

type call struct {
	method  string
	path    string
	bearer  string
	secure  bool
	headers map[string]string
}

func (f fixture) serve(
	t *testing.T,
	c call,
) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequestWithContext(t.Context(), c.method, c.path, nil)
	if c.secure {
		req.TLS = &tls.ConnectionState{}
	}
	if c.bearer != "" {
		req.Header.Set("Authorization", "Bearer "+c.bearer)
	}
	for name, value := range c.headers {
		req.Header.Set(name, value)
	}
	rec := httptest.NewRecorder()
	f.handler.ServeHTTP(rec, req)
	return rec
}

func pairedClients() []domainclient.Client {
	return []domainclient.Client{
		{ID: "c1", Name: "laptop", TokenHash: domainclient.HashToken(clientToken)},
	}
}

func mountedRoutes(
	t *testing.T,
	f fixture,
) (
	mounted []string,
) {
	t.Helper()
	engine, ok := f.handler.(*gin.Engine)
	require.True(t, ok, "the api container serves a gin engine")
	for _, r := range engine.Routes() {
		if strings.HasPrefix(r.Path, "/v1/") {
			mounted = append(mounted, r.Method+" "+r.Path)
		}
	}
	slices.Sort(mounted)
	return mounted
}

func TestNew_RouteInventory(t *testing.T) {
	f := newFixture(t, nil)

	var expected []string
	for _, r := range inventory() {
		expected = append(expected, r.key())
	}
	slices.Sort(expected)

	assert.Equal(t, expected, mountedRoutes(t, f))
}

func TestNew_AuthClassOfEveryRoute(t *testing.T) {
	f := newFixture(t, nil)

	for _, r := range inventory() {
		t.Run(r.key(), func(t *testing.T) {
			rec := f.serve(t, call{method: r.method, path: r.url(), secure: true})

			refusedByAuth := rec.Code == http.StatusUnauthorized && strings.Contains(rec.Body.String(), notPairedMessage)
			assert.Equal(t, r.class == guarded, refusedByAuth)
		})
	}
}

func TestNew_Authentication(t *testing.T) {
	tests := []struct {
		name   string
		secure bool
		bearer string
		want   int
	}{
		{name: "local socket needs no token", secure: false, want: http.StatusOK},
		{name: "tls without a token is refused", secure: true, want: http.StatusUnauthorized},
		{name: "tls with an unknown token is refused", secure: true, bearer: "stranger", want: http.StatusUnauthorized},
		{name: "tls with a paired client token", secure: true, bearer: clientToken, want: http.StatusOK},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := newFixture(t, pairedClients())

			rec := f.serve(t, call{method: http.MethodGet, path: "/v1/catalogue", secure: tt.secure, bearer: tt.bearer})

			assert.Equal(t, tt.want, rec.Code)
		})
	}
}

func TestNew_RunnerTokenReachesNoPermissionOrExtensionRoute(t *testing.T) {
	tests := []struct {
		name   string
		method string
		path   string
	}{
		{name: "enable an extension", method: http.MethodPost, path: "/v1/extensions/git/enable"},
		{name: "disable an extension", method: http.MethodPost, path: "/v1/extensions/git/disable"},
		{name: "install an extension", method: http.MethodPost, path: "/v1/extensions"},
		{name: "accept an update", method: http.MethodPost, path: "/v1/extensions/git/accept"},
		{name: "approve a permission", method: http.MethodPost, path: "/v1/permissions"},
		{name: "revoke a permission", method: http.MethodDelete, path: "/v1/permissions/p1"},
	}
	for _, tt := range tests {
		t.Run(tt.name+" on the hook listener", func(t *testing.T) {
			f := newFixture(t, pairedClients())
			listener := hooklistener.Gate(f.handler)
			req := httptest.NewRequestWithContext(t.Context(), tt.method, tt.path, nil)
			req.Header.Set("X-Crowbar-Runner-Token", runnerToken)
			req.Header.Set("Authorization", "Bearer "+runnerToken)
			rec := httptest.NewRecorder()

			listener.ServeHTTP(rec, req)

			assert.Equal(t, http.StatusNotFound, rec.Code)
		})
		t.Run(tt.name+" over tls", func(t *testing.T) {
			f := newFixture(t, pairedClients())

			rec := f.serve(t, call{method: tt.method, path: tt.path, secure: true, bearer: runnerToken})

			assert.Equal(t, http.StatusUnauthorized, rec.Code)
		})
	}
}

func TestNew_LegacyV0Is426(t *testing.T) {
	tests := []struct {
		name   string
		method string
		path   string
		secure bool
	}{
		{name: "a develop route", method: http.MethodGet, path: "/v0/projects", secure: false},
		{name: "a develop route over tls", method: http.MethodGet, path: "/v0/projects", secure: true},
		{name: "a develop write", method: http.MethodPost, path: "/v0/chats/c1/prompts", secure: false},
		{name: "the develop stream", method: http.MethodGet, path: "/v0/stream", secure: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := newFixture(t, nil)

			rec := f.serve(t, call{method: tt.method, path: tt.path, secure: tt.secure})

			assert.Equal(t, http.StatusUpgradeRequired, rec.Code)
			assert.Contains(t, rec.Body.String(), hello.Message)
		})
	}
}

func TestNew_UnmatchedPaths(t *testing.T) {
	tests := []struct {
		name         string
		path         string
		wantStatus   int
		wantContains string
	}{
		{name: "unknown v1 path is a json 404", path: "/v1/nothing", wantStatus: http.StatusNotFound, wantContains: `"error"`},
		{name: "unknown api path is a json 404", path: "/api/nothing", wantStatus: http.StatusNotFound, wantContains: `"error"`},
		{name: "other paths fall back to the app", path: "/some/page", wantStatus: http.StatusOK, wantContains: "<html>app</html>"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := newFixture(t, nil)

			rec := f.serve(t, call{method: http.MethodGet, path: tt.path})

			assert.Equal(t, tt.wantStatus, rec.Code)
			assert.Contains(t, rec.Body.String(), tt.wantContains)
		})
	}
}

func TestNew_Hello(t *testing.T) {
	tests := []struct {
		name   string
		path   string
		secure bool
		want   int
	}{
		{name: "current revision", path: "/v1/hello?client-revision=1", want: http.StatusOK},
		{name: "open over tls without a token", path: "/v1/hello?client-revision=1", secure: true, want: http.StatusOK},
		{name: "revision below the minimum", path: "/v1/hello?client-revision=0", want: http.StatusUpgradeRequired},
		{name: "revision missing", path: "/v1/hello", want: http.StatusBadRequest},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := newFixture(t, nil)

			rec := f.serve(t, call{method: http.MethodGet, path: tt.path, secure: tt.secure})

			assert.Equal(t, tt.want, rec.Code)
		})
	}
}

func TestNew_PerfSamplesRequests(t *testing.T) {
	f := newFixture(t, pairedClients())
	f.serve(t, call{method: http.MethodPost, path: "/v1/system/perf?enabled=true", bearer: clientToken})

	f.serve(t, call{method: http.MethodGet, path: "/v1/hello?client-revision=1"})

	rec := f.serve(t, call{method: http.MethodGet, path: "/v1/system/perf", bearer: clientToken})
	assert.Equal(t, http.StatusOK, rec.Code)
	assert.Contains(t, rec.Body.String(), "http.GET /v1/hello")
}

func TestNew_MiddlewareOrder(t *testing.T) {
	tests := []struct {
		name      string
		call      call
		want      int
		wantTrace bool
	}{
		{
			name:      "empty path parameter is refused before auth",
			call:      call{method: http.MethodPost, path: "/v1/operations//cancel", secure: true},
			want:      http.StatusBadRequest,
			wantTrace: false,
		},
		{
			name:      "trace precedes the open routes",
			call:      call{method: http.MethodGet, path: "/v1/hello?client-revision=1"},
			want:      http.StatusOK,
			wantTrace: true,
		},
		{
			name:      "trace precedes auth",
			call:      call{method: http.MethodGet, path: "/v1/catalogue", secure: true},
			want:      http.StatusUnauthorized,
			wantTrace: true,
		},
		{
			name:      "a caller trace id is echoed",
			call:      call{method: http.MethodGet, path: "/v1/catalogue", headers: map[string]string{"X-Trace-Id": "t-1"}},
			want:      http.StatusOK,
			wantTrace: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := newFixture(t, nil)

			rec := f.serve(t, tt.call)

			assert.Equal(t, tt.want, rec.Code)
			assert.Equal(t, tt.wantTrace, rec.Header().Get("X-Trace-Id") != "")
		})
	}
}

func cancelWithKeys(
	t *testing.T,
	f fixture,
	keys []string,
) (
	bodies []string,
) {
	t.Helper()
	for _, key := range keys {
		rec := f.serve(t, call{
			method:  http.MethodPost,
			path:    "/v1/operations/op1/cancel",
			headers: map[string]string{idempotency.Header: key},
		})
		require.Equal(t, http.StatusOK, rec.Code)
		bodies = append(bodies, rec.Body.String())
	}
	return bodies
}

func TestNew_IdempotencyKey(t *testing.T) {
	tests := []struct {
		name       string
		keys       []string
		wantCancel int
	}{
		{name: "a repeated key runs once", keys: []string{"k1", "k1"}, wantCancel: 1},
		{name: "different keys run each", keys: []string{"k1", "k2"}, wantCancel: 2},
		{name: "no key runs each", keys: []string{"", ""}, wantCancel: 2},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := newFixture(t, nil)

			bodies := cancelWithKeys(t, f, tt.keys)

			assert.Equal(t, tt.wantCancel, f.controller.cancelCount())
			assert.Equal(t, bodies[0], bodies[1])
		})
	}
}

func TestNew_DebugIsLocalOnly(t *testing.T) {
	tests := []struct {
		name   string
		secure bool
		want   int
	}{
		{name: "local socket", secure: false, want: http.StatusOK},
		{name: "tls", secure: true, want: http.StatusForbidden},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := newFixture(t, nil)

			rec := f.serve(t, call{method: http.MethodGet, path: "/debug/pprof/cmdline", secure: tt.secure})

			assert.Equal(t, tt.want, rec.Code)
		})
	}
}
