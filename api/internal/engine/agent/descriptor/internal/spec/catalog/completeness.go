package catalog

type Completeness string

const (
	CompletenessComplete     = Completeness("complete")
	CompletenessModelVisible = Completeness("model_visible")
	CompletenessPluginOnly   = Completeness("plugin_only")
)
