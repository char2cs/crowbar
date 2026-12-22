package build

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/char2cs/crowbar/api/tests/extkit/manifest"
	"github.com/char2cs/crowbar/api/tests/extkit/session/command"
	"github.com/char2cs/crowbar/api/tests/extkit/session/config"
)

const (
	cargoFile    = "Cargo.toml"
	goModFile    = "go.mod"
	witDir       = "wit"
	workDir      = ".work"
	stageDir     = "stage"
	targetDir    = "target"
	rustTriple   = "wasm32-wasip2"
	rustRelease  = "release"
	wasmGlob     = "*.wasm"
	tinygoOutput = "guest.wasm"
)

var (
	ErrNoGuest     = errors.New("extkit: directory holds neither Cargo.toml nor go.mod")
	ErrGuestOutput = errors.New("extkit: guest build did not produce exactly one wasm component")
)

type Compiler struct {
	run command.Run
}

func New(
	run command.Run,
) Compiler {
	return Compiler{run: run}
}

func (b Compiler) Build(
	ctx context.Context,
	guest string,
	out string,
) (
	path string,
	err error,
) {
	source := filepath.Join(guest, manifest.FileName)
	spec, err := manifest.ReadManifest(source)
	if err != nil {
		return "", fmt.Errorf("build %s: %w", guest, err)
	}
	work := filepath.Join(out, workDir, spec.ID)
	defer func() { err = errors.Join(err, os.RemoveAll(work)) }()
	stage := filepath.Join(work, stageDir)
	if err = os.MkdirAll(stage, config.DirMode); err != nil {
		return "", fmt.Errorf("build %s: %w", guest, err)
	}
	wasm, err := b.compile(ctx, guest, work, spec)
	if err != nil {
		return "", fmt.Errorf("build %s: %w", guest, err)
	}
	if err = assemble(guest, stage, wasm, spec); err != nil {
		return "", fmt.Errorf("build %s: %w", guest, err)
	}
	return Pack(source, stage, out)
}

func (b Compiler) compile(
	ctx context.Context,
	guest string,
	work string,
	spec manifest.Manifest,
) (
	wasm string,
	err error,
) {
	if exists(filepath.Join(guest, cargoFile)) {
		return b.compileRust(ctx, guest, work)
	}
	if exists(filepath.Join(guest, goModFile)) {
		return b.compileTinyGo(ctx, guest, work, spec)
	}
	return "", ErrNoGuest
}

func (b Compiler) compileRust(
	ctx context.Context,
	guest string,
	work string,
) (
	wasm string,
	err error,
) {
	target := filepath.Join(work, targetDir)
	args := []string{"build", "--release", "--target", rustTriple, "--target-dir", target}
	if err = b.run(ctx, guest, "cargo", args...); err != nil {
		return "", err
	}
	built, err := filepath.Glob(filepath.Join(target, rustTriple, rustRelease, wasmGlob))
	if err != nil {
		return "", err
	}
	if len(built) != 1 {
		return "", fmt.Errorf("%d components: %w", len(built), ErrGuestOutput)
	}
	return built[0], nil
}

func (b Compiler) compileTinyGo(
	ctx context.Context,
	guest string,
	work string,
	spec manifest.Manifest,
) (
	wasm string,
	err error,
) {
	wasm = filepath.Join(work, tinygoOutput)
	args := []string{"build", "-target=wasip2", "-no-debug"}
	if exists(filepath.Join(guest, witDir)) {
		args = append(args, "-wit-package", witDir, "-wit-world", spec.World)
	}
	args = append(args, "-o", wasm, ".")
	if err = b.run(ctx, guest, "tinygo", args...); err != nil {
		return "", err
	}
	return wasm, nil
}

func assemble(
	guest string,
	stage string,
	wasm string,
	spec manifest.Manifest,
) error {
	body, err := os.ReadFile(filepath.Clean(wasm))
	if err != nil {
		return err
	}
	if err = writeInside(stage, spec.Wasm, body); err != nil {
		return err
	}
	for _, name := range bundledDirs() {
		if !exists(filepath.Join(guest, name)) {
			continue
		}
		if err = os.CopyFS(filepath.Join(stage, name), os.DirFS(filepath.Join(guest, name))); err != nil {
			return err
		}
	}
	return nil
}

func writeInside(
	dir string,
	name string,
	body []byte,
) (
	err error,
) {
	root, err := os.OpenRoot(dir)
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, root.Close()) }()
	return root.WriteFile(name, body, config.FileMode)
}

func exists(
	path string,
) bool {
	_, err := os.Stat(path)
	return err == nil
}

func bundledDirs() []string {
	return []string{"tools", "events", "interfaces", "ui"}
}
