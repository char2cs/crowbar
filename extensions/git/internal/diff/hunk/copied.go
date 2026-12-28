package hunk

type copied struct {
	from    cursor
	above   int
	header  int
	body    int
	changed bool
}
