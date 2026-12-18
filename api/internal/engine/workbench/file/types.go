package file

import (
	"github.com/char2cs/crowbar/api/internal/engine/workbench/file/internal/ignore"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/file/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/file/internal/sink"
)

type (
	Change        = model.FileChange
	Content       = model.FileContent
	Node          = model.FileNode
	IgnoreMatcher = ignore.Matcher
	IgnoreSource  = ignore.Source
	Emitter       = sink.Emitter
)
