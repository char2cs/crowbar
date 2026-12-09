package schedule

type Decorations interface {
	Get(
		target Target,
		surface string,
	) []Decoration
	Clear(
		target Target,
		surface string,
	) error
}
