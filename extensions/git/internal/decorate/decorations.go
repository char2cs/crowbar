package decorate

type Decorations interface {
	Set(
		target Target,
		surface string,
		items []Decoration,
	) error
	Clear(
		target Target,
		surface string,
	) error
}
