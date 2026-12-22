package lsp

func NewAssistant(
	engine assistantEngine,
	threads Threads,
) Assistant {
	return assistantAccessor{engine: engine, threads: threads}
}

func NewNavigator(
	engine navigatorEngine,
	threads Threads,
) Navigator {
	return navigatorAccessor{engine: engine, threads: threads}
}

func NewActions(
	engine actionsEngine,
	threads Threads,
) Actions {
	return actionsAccessor{engine: engine, threads: threads}
}

func NewOutline(
	engine outlineEngine,
	threads Threads,
) Outline {
	return outlineAccessor{engine: engine, threads: threads}
}

func NewCommander(
	engine commanderEngine,
	threads Threads,
) Commander {
	return commanderAccessor{engine: engine, threads: threads}
}

func NewOpener(
	engine openerEngine,
	threads Threads,
) Opener {
	return openerAccessor{engine: engine, threads: threads}
}

func NewObserver(
	engine observerEngine,
	threads Threads,
) Observer {
	return observerAccessor{engine: engine, threads: threads}
}

func NewLifecycle(
	engine lifecycleEngine,
	threads Threads,
) Lifecycle {
	return lifecycleAccessor{engine: engine, threads: threads}
}
