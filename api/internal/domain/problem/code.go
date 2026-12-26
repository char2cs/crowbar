package problem

import (
	"net/http"
	"slices"
)

type Code string

const (
	InvalidArgument  Code = "invalid_argument"
	Unauthorized     Code = "unauthorized"
	Forbidden        Code = "forbidden"
	NeedsApproval    Code = "needs_approval"
	NotFound         Code = "not_found"
	Conflict         Code = "conflict"
	Locked           Code = "locked"
	TooLarge         Code = "too_large"
	Unprocessable    Code = "unprocessable"
	FailedDependency Code = "failed_dependency"
	Internal         Code = "internal"
	BadGateway       Code = "bad_gateway"
	Unavailable      Code = "unavailable"
	Timeout          Code = "timeout"
)

const (
	ChatBusy                Code = "chat_busy"
	RequestOutcomeUncertain Code = "request_outcome_uncertain"
	RequestIDConflict       Code = "request_id_conflict"
	PromptSubmitUnsupported Code = "prompt_submit_unsupported"
	LiveTUIRequired         Code = "live_tui_required"
	SessionLost             Code = "session_lost"
	PromptWithProvider      Code = "prompt_with_provider"
	AgentNotStarted         Code = "agent_not_started"

	CatalogUnsupported        Code = "catalog_unsupported"
	CatalogTimeout            Code = "catalog_timeout"
	CatalogCommandUnavailable Code = "catalog_command_unavailable"
	CatalogOutputLimit        Code = "catalog_output_limit"
	CatalogCommandFailed      Code = "catalog_command_failed"
	CatalogMalformedOutput    Code = "catalog_malformed_output"
	CatalogSuperseded         Code = "catalog_superseded"

	HostDocumentRequiresLocalTransport Code = "host_document_requires_local_transport"
	DaemonStateDocument                Code = "daemon_state_document"
	DocumentChanged                    Code = "document_changed"

	IDConflict          Code = "id_conflict"
	OperationIDConflict Code = "operation_id_conflict"
	OperationRunning    Code = "operation_running"

	TreeCycle          Code = "tree_cycle"
	TreeNotAContainer  Code = "tree_not_a_container"
	TreeCrossContext   Code = "tree_cross_context"
	TreeSubtreeWorking Code = "tree_subtree_working"

	WatchLimit Code = "watch_limit"

	DaemonMigrating         Code = "daemon_migrating"
	DaemonHalted            Code = "daemon_halted"
	DaemonReportUnencodable Code = "daemon_report_unencodable"

	Interrupted Code = "interrupted"
	Partial     Code = "partial"
)

func (c Code) Status() int {
	switch c {
	case InvalidArgument:
		return http.StatusBadRequest
	case Unauthorized:
		return http.StatusUnauthorized
	case Forbidden, NeedsApproval, HostDocumentRequiresLocalTransport, DaemonStateDocument:
		return http.StatusForbidden
	case NotFound:
		return http.StatusNotFound
	case Conflict, Locked, ChatBusy, SessionLost, PromptWithProvider, RequestOutcomeUncertain, RequestIDConflict,
		CatalogSuperseded, IDConflict, OperationIDConflict, OperationRunning,
		TreeCycle, TreeNotAContainer, TreeCrossContext, TreeSubtreeWorking, DocumentChanged:
		return http.StatusConflict
	case TooLarge:
		return http.StatusRequestEntityTooLarge
	case Unprocessable, PromptSubmitUnsupported, LiveTUIRequired, CatalogUnsupported, AgentNotStarted:
		return http.StatusUnprocessableEntity
	case FailedDependency, CatalogCommandUnavailable:
		return http.StatusFailedDependency
	case BadGateway, CatalogOutputLimit, CatalogCommandFailed, CatalogMalformedOutput:
		return http.StatusBadGateway
	case WatchLimit:
		return http.StatusInsufficientStorage
	case Unavailable, DaemonMigrating, DaemonHalted:
		return http.StatusServiceUnavailable
	case Timeout, CatalogTimeout:
		return http.StatusGatewayTimeout
	case Internal, DaemonReportUnencodable, Interrupted, Partial:
		return http.StatusInternalServerError
	default:
		return http.StatusInternalServerError
	}
}

func categories() []Code {
	return []Code{
		InvalidArgument, Unauthorized, Forbidden, NotFound, Conflict, TooLarge, Unprocessable,
		FailedDependency, BadGateway, Unavailable, Timeout,
	}
}

func (c Code) isCategory() bool {
	return c == Locked || c == Internal || slices.Contains(categories(), c)
}

func CategoryFor(status int) Code {
	for _, c := range categories() {
		if c.Status() == status {
			return c
		}
	}
	return Internal
}

func statusesByRank() []int {
	return []int{
		http.StatusNotFound,
		http.StatusUnauthorized,
		http.StatusBadRequest,
		http.StatusRequestEntityTooLarge,
		http.StatusForbidden,
		http.StatusFailedDependency,
		http.StatusUnprocessableEntity,
		http.StatusGatewayTimeout,
		http.StatusBadGateway,
		http.StatusServiceUnavailable,
		http.StatusConflict,
	}
}

func (c Code) outranks(
	other Code,
) bool {
	if c.rank() != other.rank() {
		return c.rank() < other.rank()
	}
	return other.isCategory() && !c.isCategory()
}

func (c Code) rank() int {
	ranked := statusesByRank()
	index := slices.Index(ranked, c.Status())
	if index < 0 {
		return len(ranked)
	}
	return index
}
