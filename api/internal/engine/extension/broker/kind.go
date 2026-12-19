package broker

import (
	"github.com/char2cs/crowbar/api/internal/engine/extension/broker/internal/model"
)

type Kind = model.Kind

const (
	KindFile    = model.KindFile
	KindDir     = model.KindDir
	KindSymlink = model.KindSymlink
	KindOther   = model.KindOther
)
