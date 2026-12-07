package broker

import "github.com/char2cs/crowbar/api/internal/engine/extension/broker/internal/fs"

type Kind = fs.Kind

const (
	KindFile    = fs.KindFile
	KindDir     = fs.KindDir
	KindSymlink = fs.KindSymlink
	KindOther   = fs.KindOther
)
