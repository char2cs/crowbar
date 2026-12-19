package modelshape

type ItemMapping struct {
	KeepWhen    *FieldMatch
	OrderBy     string
	DefaultWhen *FieldMatch
	Item        ItemShape
}
