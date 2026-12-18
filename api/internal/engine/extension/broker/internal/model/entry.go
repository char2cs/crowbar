package model

import (
	"time"
)

type Entry struct {
	Name    string
	Kind    Kind
	Size    int64
	ModTime time.Time
}

type Kind int

const (
	KindFile Kind = iota
	KindDir
	KindSymlink
	KindOther
)

type Depth int

const (
	DepthSingle Depth = iota
	DepthTree
)

const MaxReadLength = 4 << 20
