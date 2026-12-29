package descriptor

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/conform/live"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/conform/providerport"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/conform/report"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/conform/serve"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/registry"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec/api"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec/catalog"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec/discover"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec/event"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec/expr"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec/inject"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec/modelspec"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec/payload"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec/prompt"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec/runtimespec"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec/session"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec/surface"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec/task"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec/telemetry"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec/wire"
)

type AnswerEventSpec = event.AnswerEventSpec

type APISpec = api.Spec

const (
	APIDeliveryStdio     = api.DeliveryStdio
	APIDeliveryWebsocket = api.DeliveryWebsocket
	APIDeliveryHTTP      = api.DeliveryHTTP
)

type AtWorkSpec = prompt.AtWorkSpec

type AuthSpec = api.AuthSpec

type CallStep = payload.CallStep

type CatalogBuiltin = catalog.Builtin

type CatalogCompleteness = catalog.Completeness

const (
	CatalogCompletenessComplete     = catalog.CompletenessComplete
	CatalogCompletenessModelVisible = catalog.CompletenessModelVisible
	CatalogCompletenessPluginOnly   = catalog.CompletenessPluginOnly
)

type CatalogItemMapping = catalog.ItemMapping

type CatalogPipelineSpec = catalog.PipelineSpec

const (
	CatalogAdapterJSONTextSection      = catalog.AdapterJSONTextSection
	CatalogAdapterJSONInventoryDetails = catalog.AdapterJSONInventoryDetails
)

type CatalogWorkspaceDir = catalog.WorkspaceDir

type Channel = wire.Channel

const (
	ChannelAPI   = wire.ChannelAPI
	ChannelHooks = wire.ChannelHooks
)

type ChannelBlock = wire.ChannelBlock

type ConnectMap = wire.ConnectMap

type DiffFilesSpec = payload.DiffFilesSpec

const (
	DiffAdded   = payload.DiffAdded
	DiffDeleted = payload.DiffDeleted
)

type Descriptor = spec.Descriptor

type EffortSpec = modelspec.EffortSpec

const EffortFallbackKey = modelspec.EffortFallbackKey

type EventSpec = event.Spec

type EventTable = event.Table

type Expr = expr.Expr

type ExprAlternative = expr.Alternative

type FieldMap = wire.FieldMap

type FrameCapture = api.FrameCapture

const CapturedNamespace = api.CapturedNamespace

type HandshakeSpec = session.HandshakeSpec

const (
	HookSessionStart    = runtimespec.HookSessionStart
	HookUserPrompt      = runtimespec.HookUserPrompt
	HookTurnStop        = runtimespec.HookTurnStop
	HookToolPre         = runtimespec.HookToolPre
	HookToolPost        = runtimespec.HookToolPost
	HookSubagentPre     = runtimespec.HookSubagentPre
	HookSubagentPost    = runtimespec.HookSubagentPost
	HookNotification    = runtimespec.HookNotification
	HookPermission      = runtimespec.HookPermission
	HookCompactPre      = runtimespec.HookCompactPre
	HookCompactPost     = runtimespec.HookCompactPost
	HookTelemetry       = runtimespec.HookTelemetry
	HookToolFail        = runtimespec.HookToolFail
	HookElicitation     = runtimespec.HookElicitation
	HookMessageDelta    = runtimespec.HookMessageDelta
	HookReasoningDelta  = runtimespec.HookReasoningDelta
	HookToolOutputDelta = runtimespec.HookToolOutputDelta
	HookTurnFailed      = runtimespec.HookTurnFailed
	HookTerminalInput   = runtimespec.HookTerminalInput
	HookIdle            = runtimespec.HookIdle
	HookPlanUpdate      = runtimespec.HookPlanUpdate
	HookPlanStep        = runtimespec.HookPlanStep
	HookSubagentResult  = runtimespec.HookSubagentResult
	HookDiffUpdate      = runtimespec.HookDiffUpdate
	HookMessageComplete = runtimespec.HookMessageComplete
	FailureAuth         = runtimespec.FailureAuth
)

type InjectSpec = inject.Spec

type InjectStep = inject.Step

type InjectSteps = inject.Steps

type InjectedPromptSpec = task.InjectedPromptSpec

const (
	InjectedPromptTaskNotification = task.InjectedPromptTaskNotification
	InjectedPromptSubagentResult   = task.InjectedPromptSubagentResult
)

type LeadingSigilsSpec = prompt.LeadingSigilsSpec

type LiveOptions = live.Options

type LiveReport = live.Result

type LocationsSpec = payload.LocationsSpec

type MCPWireSpec = runtimespec.MCPWireSpec

const (
	WireKindJSONFile    = runtimespec.WireKindJSONFile
	WireKindConfigFlags = runtimespec.WireKindConfigFlags
	WireKindRelay       = runtimespec.WireKindRelay
)

type ModelDiscoverSpec = discover.ModelDiscoverSpec

type ModelManifestSpec = modelspec.ManifestSpec

type ModelSpec = modelspec.Spec

type PatchSpec = payload.PatchSpec

type PermissionLevelSpec = surface.PermissionLevelSpec

type PermissionSpec = surface.PermissionSpec

type PresentationSpec = surface.PresentationSpec

type PromptSubmitSpec = prompt.SubmitSpec

const DeliveryRestartTUI = prompt.DeliveryRestartTUI

type PromptTypeSpec = prompt.TypeSpec

const (
	InputPaste       = prompt.InputPaste
	DuringTurn       = prompt.DuringTurn
	DuringCompaction = prompt.DuringCompaction
)

type RateLimitSpec = event.RateLimitSpec

type SpawnPlanner = providerport.SpawnPlanner

type ScreenMatcher = providerport.ScreenMatcher

type HookParser = providerport.HookParser

type Resumer = serve.Resumer

type Argver = serve.Argver

type ServeOpener = serve.Opener

type VersionChecker = serve.VersionChecker

type Report = report.Summary

type RequestSpec = api.RequestSpec

type Source = report.Source

type RunningTasksSpec = task.RunningTasksSpec

type RuleFailure = registry.RuleFailure

type Runtime = providerport.Runtime

type RuntimeFactory = providerport.Factory

type RuntimeSpec = runtimespec.Spec

type SlashCatalogSpec = catalog.SlashCatalogSpec

const (
	MaxCatalogItems = catalog.MaxCatalogItems
)

type StepsSpec = payload.StepsSpec

type StreamSpec = api.StreamSpec

type SurfaceSpec = surface.Spec

const (
	SurfaceTerminal = surface.Terminal
)

type TaskRef = task.Ref

type TelemetryCallbackSpec = telemetry.CallbackSpec

type TelemetryProbeSpec = telemetry.ProbeSpec

type TelemetryRateLimitMap = telemetry.RateLimitMap

type TelemetrySpec = telemetry.Spec

const (
	FactContextCapacityTokens = telemetry.FactContextCapacityTokens
	FactContextUsedTokens     = telemetry.FactContextUsedTokens
	FactContextUsedPercent    = telemetry.FactContextUsedPercent
	FactContextRemainPercent  = telemetry.FactContextRemainPercent
	FactCostTotalUSD          = telemetry.FactCostTotalUSD
	FactCostAPIDurationMS     = telemetry.FactCostAPIDurationMS
	FactModelID               = telemetry.FactModelID
	FactModelDisplayName      = telemetry.FactModelDisplayName
)

type VersionRange = runtimespec.VersionRange

type WhenMap = wire.WhenMap

type WireRef = wire.Ref
