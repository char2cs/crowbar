package internal

func buildSteps() []step {
	return []step{
		{"adapter", plain(openAdapter)},
		{"bus", plain(openBus)},
		{"repositories", openRepositories},
		{"workbench", plain(openWorkbench)},
		{"mcp", plain(openMCP)},
		{"registry", plain(openRegistry)},
		{"toolset", plain(openToolset)},
		{"hooks", openHooks},
		{"agent", openAgent},
		{"broker", openBroker},
		{"wasm", openWasm},
		{"extension", openExtension},
		{"migrate", openMigrate},
		{"app", openApp},
		{"reconcile", runReconcile},
		{"hub", openHub},
		{"api", plain(openAPI)},
	}
}
