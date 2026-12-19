package screen

type Geometry interface {
	HeaderState() (cols, rows int, alt bool, scrollbackLines int)
}
