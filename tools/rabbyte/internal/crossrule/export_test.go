package crossrule

func QuotedAll(line string) []string {
	return quotedAll(line)
}

func QuotedContinued(
	lead string,
	line string,
	keys ...string,
) []string {
	return quotedContinued(lead, line, keys...)
}

func Escapes(
	folder string,
	base string,
	reference string,
) bool {
	return escapes(folder, base, reference)
}
