package api

import (
	"context"
	"fmt"
	"net/http"
	"slices"

	"github.com/char2cs/crowbar/api/internal/api/middleware/paired"
	"github.com/char2cs/crowbar/api/internal/api/middleware/timing"

	"github.com/gin-gonic/gin"

	"github.com/char2cs/crowbar/api/internal/api/middleware"
	"github.com/char2cs/crowbar/api/internal/api/middleware/auth"
	"github.com/char2cs/crowbar/api/internal/api/middleware/idempotency"
	"github.com/char2cs/crowbar/api/internal/api/middleware/trace"
	"github.com/char2cs/crowbar/api/internal/api/route/capability/browser"
	"github.com/char2cs/crowbar/api/internal/api/route/capability/decoration"
	"github.com/char2cs/crowbar/api/internal/api/route/capability/document"
	"github.com/char2cs/crowbar/api/internal/api/route/capability/ext"
	"github.com/char2cs/crowbar/api/internal/api/route/capability/file"
	"github.com/char2cs/crowbar/api/internal/api/route/capability/lsp"
	"github.com/char2cs/crowbar/api/internal/api/route/capability/relay"
	"github.com/char2cs/crowbar/api/internal/api/route/capability/row"
	"github.com/char2cs/crowbar/api/internal/api/route/capability/runner"
	"github.com/char2cs/crowbar/api/internal/api/route/capability/search"
	"github.com/char2cs/crowbar/api/internal/api/route/capability/slot"
	"github.com/char2cs/crowbar/api/internal/api/route/capability/terminal"
	clientroute "github.com/char2cs/crowbar/api/internal/api/route/resource/client"
	extensionroute "github.com/char2cs/crowbar/api/internal/api/route/resource/extension"
	folderroute "github.com/char2cs/crowbar/api/internal/api/route/resource/folder"
	operationroute "github.com/char2cs/crowbar/api/internal/api/route/resource/operation"
	"github.com/char2cs/crowbar/api/internal/api/route/resource/pair"
	permissionroute "github.com/char2cs/crowbar/api/internal/api/route/resource/permission"
	providerroute "github.com/char2cs/crowbar/api/internal/api/route/resource/provider"
	settingroute "github.com/char2cs/crowbar/api/internal/api/route/resource/setting"
	spaceroute "github.com/char2cs/crowbar/api/internal/api/route/resource/space"
	threadroute "github.com/char2cs/crowbar/api/internal/api/route/resource/thread"
	"github.com/char2cs/crowbar/api/internal/api/route/response"
	"github.com/char2cs/crowbar/api/internal/api/route/system/catalogue"
	"github.com/char2cs/crowbar/api/internal/api/route/system/console"
	"github.com/char2cs/crowbar/api/internal/api/route/system/exposure"
	"github.com/char2cs/crowbar/api/internal/api/route/system/health"
	"github.com/char2cs/crowbar/api/internal/api/route/system/hello"
	"github.com/char2cs/crowbar/api/internal/api/route/system/pprof"
	"github.com/char2cs/crowbar/api/internal/api/route/system/system"
	"github.com/char2cs/crowbar/api/internal/api/stream"
)

const (
	maxRequestBodyBytes = 64 << 20
	maxMultipartMemory  = 8 << 20

	v1Prefix     = "/v1"
	threadsGroup = "/threads/:id"
	spacesGroup  = "/spaces/:id"
	rowsGroup    = "/spaces/:id/folders/:fid"
	lspGroup     = "/lsp"
	terminalHost = "/terminal"
	streamPath   = "/stream"

	emptyParamFormat = "path parameter %q must not be empty"
)

type Container struct {
	router *gin.Engine
}

func New(
	cases UseCases,
	access Access,
	hub stream.HandlerHub,
	options Options,
) *Container {
	router := newEngine(options)
	conns := auth.NewConns()
	v1 := mountOpen(router, cases, access, options)
	v1.Use(
		auth.Middleware(cases.Clients, conns),
		idempotency.New(options.Idempotency, pairedClient).Handler(),
	)
	mountResources(v1, cases, conns, options)
	mountCapabilities(v1, cases, access)
	mountSystem(v1, hub, options)
	if options.StaticFS != nil {
		RegisterStatic(router, options.StaticFS)
	}
	return &Container{router: router}
}

func (c *Container) Handler() http.Handler {
	return c.router
}

func newEngine(
	options Options,
) *gin.Engine {
	gin.SetMode(gin.ReleaseMode)
	router := gin.New()
	router.UseRawPath = true
	router.UnescapePathValues = true
	router.MaxMultipartMemory = maxMultipartMemory
	router.Use(
		middleware.PreAuthReadDeadline(options.PreAuthReadTimeout),
		middleware.Logger(v1Prefix+runner.HookPath, middleware.SlowRequest),
		timing.Middleware(options.Perf),
		middleware.Recovery(),
		middleware.CORS(),
		middleware.BodyLimit(maxRequestBodyBytes),
	)
	pprof.Mount(router)
	return router
}

func mountOpen(
	router *gin.Engine,
	cases UseCases,
	access Access,
	options Options,
) (v1 *gin.RouterGroup) {
	base := router.Group("")
	base.Use(rejectEmptyPathParams(), trace.Middleware())
	hello.New(options.Version).Register(base)
	v1 = base.Group(v1Prefix)
	pair.RegisterOpen(v1, cases.PairCodes, options.Now)
	runner.Register(v1, access.RunnerMCP, access.RunnerHooks)
	relay.Register(v1, access.Relay)
	return v1
}

func mountResources(
	v1 *gin.RouterGroup,
	cases UseCases,
	conns *auth.Conns,
	options Options,
) {
	pictures := spaceroute.Pictures{Files: newIcons(), Uploads: newIcons(), Emojis: newIcons(), Home: options.Home}
	spaceroute.Register(
		v1,
		cases.SpaceReader,
		cases.SpaceCreator,
		cases.SpaceEditor,
		cases.SpaceIcons,
		cases.SpaceRemover,
		cases.SpaceDeletions,
		pictures,
	)
	folderroute.Register(v1, cases.Folders, cases.OperationController)
	threadroute.Register(v1, cases.Threads, cases.Providers.Slash)
	providerroute.Register(v1, cases.Providers)
	pair.RegisterGuarded(v1, cases.PairCodes, options.Exposure, options.Now)
	clientroute.Register(v1, cases.Clients, conns, options.Now)
	permissionroute.Register(v1, cases.Permissions)
	extensionroute.Register(v1, cases.ExtensionInstalls, cases.ExtensionPower, cases.ExtensionReader)
	settingroute.Register(v1, cases.SettingReader, cases.SettingWriter)
	operationroute.Register(v1, cases.OperationReader, cases.OperationController, cases.OperationDismisser)
}

func mountCapabilities(
	v1 *gin.RouterGroup,
	cases UseCases,
	access Access,
) {
	threads := v1.Group(threadsGroup)
	spaces := v1.Group(spacesGroup)
	rows := v1.Group(rowsGroup, row.Address(access.Rows))
	file.Register(rows, access.RowFileViewer, access.RowFileMaker, access.RowFileChanger)
	file.Register(threads, access.FileViewer, access.FileMaker, access.FileChanger)
	file.Register(spaces, access.SpaceFileViewer, access.SpaceFileMaker, access.SpaceFileChanger)
	search.Register(threads, access.Search)
	mountTerminal(v1, threads, spaces, rows, access)
	lsp.Register(
		threads.Group(lspGroup),
		access.LSPAssistant,
		access.LSPNavigator,
		access.LSPActions,
		access.LSPOutline,
		access.LSPCommander,
		access.LSPOpener,
		access.LSPObserver,
		access.LSPLifecycle,
	)
	browser.Register(v1, access.Browser)
	document.Register(v1, access.DocumentReader, access.DocumentWriter)
	ext.Register(v1, access.ExtensionFiles, access.ExtensionActions, access.ExtensionStatuses)
	slot.Register(v1, cases.Slots)
	decoration.Register(spaces, access.Decorations)
}

func mountTerminal(
	v1 *gin.RouterGroup,
	threads *gin.RouterGroup,
	spaces *gin.RouterGroup,
	rows *gin.RouterGroup,
	access Access,
) {
	terminal.Register(
		threads,
		spaces,
		rows,
		v1.Group(terminalHost),
		access.TerminalLauncher,
		access.TerminalRoster,
		access.TerminalReaper,
		access.TerminalAttachment,
		access.TerminalTheme,
		access.TerminalProfiles,
		access.TerminalEditor,
	)
}

func mountSystem(
	v1 *gin.RouterGroup,
	hub stream.HandlerHub,
	options Options,
) {
	exposure.Register(v1, options.Exposure)
	catalogue.Register(v1, options.Catalogue)
	health.Register(v1, options.Version, options.DeadLetters)
	console.Register(v1, options.Logs)
	system.Register(v1, options.Perf)
	v1.GET(streamPath, stream.NewHandler(hub).Stream)
}

func pairedClient(
	ctx context.Context,
) (
	client string,
	ok bool,
) {
	caller, ok := paired.From(ctx)
	return caller.ID, ok
}

func rejectEmptyPathParams() gin.HandlerFunc {
	return func(c *gin.Context) {
		key, found := emptyParam(c.Params)
		if !found {
			c.Next()
			return
		}
		response.WriteErr(c, http.StatusBadRequest, fmt.Sprintf(emptyParamFormat, key))
		c.Abort()
	}
}

func emptyParam(
	params gin.Params,
) (
	key string,
	found bool,
) {
	index := slices.IndexFunc(params, func(param gin.Param) bool {
		return param.Value == ""
	})
	if index < 0 {
		return "", false
	}
	return params[index].Key, true
}
