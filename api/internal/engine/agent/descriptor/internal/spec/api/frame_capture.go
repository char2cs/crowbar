package api

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec/wire"
)

const CapturedNamespace = "captured"

type FrameCapture struct {
	In      wire.Ref          `yaml:"in"`
	When    wire.WhenMap      `yaml:"when"`
	Capture map[string]string `yaml:"capture"`
}
