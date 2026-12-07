package lsp

import (
	workbench "github.com/char2cs/crowbar/api/internal/engine/workbench/lsp"
)

func NewAssistant(
	engine workbench.Engine,
	threads Threads,
) Assistant {
	return accessor{engine: engine, threads: threads}
}

func NewNavigator(
	engine workbench.Engine,
	threads Threads,
) Navigator {
	return accessor{engine: engine, threads: threads}
}

func NewActions(
	engine workbench.Engine,
	threads Threads,
) Actions {
	return accessor{engine: engine, threads: threads}
}

func NewOutline(
	engine workbench.Engine,
	threads Threads,
) Outline {
	return accessor{engine: engine, threads: threads}
}

func NewCommander(
	engine workbench.Engine,
	threads Threads,
) Commander {
	return accessor{engine: engine, threads: threads}
}

func NewOpener(
	engine workbench.Engine,
	threads Threads,
) Opener {
	return accessor{engine: engine, threads: threads}
}

func NewObserver(
	engine workbench.Engine,
	threads Threads,
) Observer {
	return accessor{engine: engine, threads: threads}
}

func NewLifecycle(
	engine workbench.Engine,
	threads Threads,
) Lifecycle {
	return accessor{engine: engine, threads: threads}
}
