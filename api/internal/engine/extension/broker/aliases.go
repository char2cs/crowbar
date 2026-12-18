package broker

import (
	"github.com/char2cs/crowbar/api/internal/engine/extension/broker/internal/clock"
	"github.com/char2cs/crowbar/api/internal/engine/extension/broker/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/extension/broker/internal/process"
	"github.com/char2cs/crowbar/api/internal/engine/extension/broker/internal/secret"
)

type Backend = model.Backend

func SystemBackend() (backend Backend) {
	return secret.System()
}

type Clock = clock.Clock

func SystemClock() (system Clock) {
	return clock.System()
}

type Command = model.Command

type Depth = model.Depth

const (
	DepthSingle = model.DepthSingle
	DepthTree   = model.DepthTree
)

type Entry = model.Entry

type Kind = model.Kind

const (
	KindFile    = model.KindFile
	KindDir     = model.KindDir
	KindSymlink = model.KindSymlink
	KindOther   = model.KindOther
)

type Limits = model.Limits

func DefaultLimits() (limits Limits) {
	return process.DefaultLimits()
}

const MaxReadLength = model.MaxReadLength

type OutputChunk = model.OutputChunk

type OutputStream = model.OutputStream

const (
	Stdout = model.Stdout
	Stderr = model.Stderr
)

type Process = process.Process

type Request = model.Request

type Response = model.Response

type Scope = model.Scope

type Spec = model.Spec

type StopScope = model.StopScope

type Variable = model.Variable
