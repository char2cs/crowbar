package internal

func buildSteps() []step {
	return []step{
		{"adapter", plain(openAdapter)},
		{"repositories", openRepositories},
		{"bus", plain(openBus)},
		{"workbench", plain(openWorkbench)},
		{"mcp", plain(openMCP)},
		{"registry", plain(openRegistry)},
		{"toolset", plain(openToolset)},
		{"hooks", openHooks},
		{"agent", openAgent},
		{"broker", openBroker},
		{"wasm", openWasm},
		{"extension", openExtension},
		{"app", openApp},
		{"reconcile", runReconcile},
		{"hub", openHub},
		{"api", plain(openAPI)},
	}
}
