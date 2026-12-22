package activation

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"path/filepath"
	"time"

	"github.com/char2cs/crowbar/api/tests/flows/binding"
	"github.com/char2cs/crowbar/api/tests/flows/budget/internal/limit"
	"github.com/char2cs/crowbar/api/tests/flows/budget/internal/session"
)

const (
	installs       = 20
	installDirFmt  = "i%d"
	extensionsPath = "/v1/extensions"
)

func (p *probe) install(
	ctx context.Context,
) (
	compile limit.Samples,
	err error,
) {
	for index := range installs {
		elapsed, runErr := p.installOnce(ctx, index)
		if runErr != nil {
			return compile, runErr
		}
		compile = append(compile, elapsed)
	}
	return compile, nil
}

func (p *probe) installOnce(
	ctx context.Context,
	index int,
) (
	elapsed time.Duration,
	err error,
) {
	spec, _, err := session.NewSpec(ctx, p.config.Binary, p.config.Fakes, filepath.Join(p.root, fmt.Sprintf(installDirFmt, index)))
	if err != nil {
		return 0, fmt.Errorf("install: %w", err)
	}
	open, err := session.OpenSession(ctx, spec)
	if err != nil {
		return 0, fmt.Errorf("install: %w", err)
	}
	defer func() { err = errors.Join(err, open.Close(ctx)) }()
	body, err := json.Marshal(map[string]string{"path": p.config.Package})
	if err != nil {
		return 0, fmt.Errorf("install: %w", err)
	}
	start := time.Now()
	if _, err = open.Call(ctx, binding.Request{Method: http.MethodPost, Path: extensionsPath, Body: body}); err != nil {
		return 0, fmt.Errorf("install: %w", err)
	}
	return time.Since(start), nil
}
