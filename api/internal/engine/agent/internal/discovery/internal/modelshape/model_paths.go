package modelshape

type ModelPaths struct {
	Select func(values []any, path string) []any
	Field  func(row map[string]any, path string) any
}
