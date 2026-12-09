package discovery

type ModelPaths interface {
	Select(
		values []any,
		path string,
	) []any
	Field(
		row map[string]any,
		path string,
	) any
}
