package model

type Geometry interface {
	Cols() int

	Rows() int

	HeaderState() (cols, rows int, alt bool, scrollbackLines int)
}
