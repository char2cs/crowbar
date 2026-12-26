package live

import (
	"context"
	"fmt"
	"path/filepath"
	"sync"

	"github.com/char2cs/crowbar/api/tests/flows/engine"
	"github.com/char2cs/crowbar/api/tests/flows/engine/provider"
	"github.com/char2cs/crowbar/api/tests/flows/engine/sandbox"
)

const (
	warmDirName = "warm"
	coldStartID = "UF-ONB-06"
)

type warmEngine struct {
	once sync.Once
	home sandbox.Home
	err  error
}

func (l Live) warm(
	ctx context.Context,
	home sandbox.Home,
) error {
	if !l.config.WarmCache {
		return nil
	}
	l.warmed.once.Do(func() {
		l.warmed.home, l.warmed.err = l.compileOnce(context.WithoutCancel(ctx))
	})
	if l.warmed.err != nil {
		return fmt.Errorf("warm engine: %w", l.warmed.err)
	}
	return home.AdoptWasmCache(l.warmed.home)
}

func (l Live) compileOnce(
	ctx context.Context,
) (
	home sandbox.Home,
	err error,
) {
	home, err = sandbox.NewHome(ctx, filepath.Join(l.config.Scratch, warmDirName), l.config.Binary.Path)
	if err != nil {
		return sandbox.Home{}, err
	}
	process, err := engine.Start(ctx, engine.Spec{
		Binary:   l.config.Binary,
		Home:     home,
		Dir:      sandbox.LaunchDir,
		Version:  l.config.Version,
		Timeouts: l.config.Timeouts,
		Fakes:    provider.FakesDir(),
	})
	if err != nil {
		return sandbox.Home{}, err
	}
	return home, process.Stop(ctx)
}
