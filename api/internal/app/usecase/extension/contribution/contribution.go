package contribution

func New(
	source Source,
) Reader {
	return sourceReads{source: source}
}
