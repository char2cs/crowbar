package modelshape

type ModelItemMapping struct {
	KeepWhen    *ModelFieldMatch
	OrderBy     string
	DefaultWhen *ModelFieldMatch
	Item        ModelItemShape
}
