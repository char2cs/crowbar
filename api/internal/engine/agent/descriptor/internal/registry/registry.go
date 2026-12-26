package registry

import (
	"io/fs"
	"sync"

	"github.com/char2cs/crowbar/api/internal/core/svgicon"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/conform/report"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec"
)

const keptParses = 64

type registry struct {
	homeDir string
	files   fs.FS
	icons   *svgicon.Validator

	mu      sync.Mutex
	loaded  map[string]func() (*spec.Descriptor, error)
	checked map[string]func() (*spec.Descriptor, []RuleFailure)
	audited map[string]func() ([]report.Summary, error)
}

func New(
	homeDir string,
	files fs.FS,
	icons *svgicon.Validator,
) *registry {
	return &registry{
		homeDir: homeDir,
		files:   files,
		icons:   icons,
		loaded:  map[string]func() (*spec.Descriptor, error){},
		checked: map[string]func() (*spec.Descriptor, []RuleFailure){},
		audited: map[string]func() ([]report.Summary, error){},
	}
}

func parsedOnce[T any](
	mu *sync.Mutex,
	held map[string]T,
	raw []byte,
	parse func([]byte) T,
) T {
	mu.Lock()
	defer mu.Unlock()
	if found, ok := held[string(raw)]; ok {
		return found
	}
	if len(held) >= keptParses {
		clear(held)
	}
	made := parse(raw)
	held[string(raw)] = made
	return made
}
