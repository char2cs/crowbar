package lsp

import (
	workbench "github.com/char2cs/crowbar/api/internal/engine/workbench/lsp"
)

func NewAssistant(
	engine workbench.Assistant,
	threads Threads,
) Assistant {
	return assistantAccessor{engine: engine, threads: threads}
}

func NewNavigator(
	engine workbench.Navigator,
	threads Threads,
) Navigator {
	return navigatorAccessor{engine: engine, threads: threads}
}

func NewActions(
	engine workbench.Actions,
	threads Threads,
) Actions {
	return actionsAccessor{engine: engine, threads: threads}
}

func NewOutline(
	engine workbench.Outline,
	threads Threads,
) Outline {
	return outlineAccessor{engine: engine, threads: threads}
}

func NewCommander(
	engine workbench.Commander,
	threads Threads,
) Commander {
	return commanderAccessor{engine: engine, threads: threads}
}

func NewOpener(
	engine workbench.Opener,
	threads Threads,
) Opener {
	return openerAccessor{engine: engine, threads: threads}
}

func NewObserver(
	engine workbench.Observer,
	threads Threads,
) Observer {
	return observerAccessor{engine: engine, threads: threads}
}

func NewLifecycle(
	engine workbench.Lifecycle,
	threads Threads,
) Lifecycle {
	return lifecycleAccessor{engine: engine, threads: threads}
}
