package extkit

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

const (
	cargoFile    = "Cargo.toml"
	goModFile    = "go.mod"
	witDir       = "wit"
	workDir      = ".work"
	stageDir     = "stage"
	targetDir    = "target"
	rustTriple   = "wasm32-unknown-unknown"
	rustRelease  = "release"
	wasmGlob     = "*.wasm"
	tinygoOutput = "guest.wasm"
	rustOutput   = "component.wasm"
)

var (
	ErrNoGuest     = errors.New("extkit: directory holds neither Cargo.toml nor go.mod")
	ErrGuestOutput = errors.New("extkit: guest build did not produce exactly one wasm component")
)

type HarnessBuilder struct {
	run HarnessRun
}

func NewHarnessBuilder(
	run HarnessRun,
) HarnessBuilder {
	return HarnessBuilder{run: run}
}

func (b HarnessBuilder) Build(
	ctx context.Context,
	guest string,
	out string,
) (
	path string,
	err error,
) {
	source := filepath.Join(guest, manifestName)
	manifest, err := ReadManifest(source)
	if err != nil {
		return "", fmt.Errorf("build %s: %w", guest, err)
	}
	work := filepath.Join(out, workDir, manifest.ID)
	defer func() { err = errors.Join(err, os.RemoveAll(work)) }()
	stage := filepath.Join(work, stageDir)
	if err = os.MkdirAll(stage, dirMode); err != nil {
		return "", fmt.Errorf("build %s: %w", guest, err)
	}
	wasm, err := b.compile(ctx, guest, work, manifest)
	if err != nil {
		return "", fmt.Errorf("build %s: %w", guest, err)
	}
	if err = assemble(guest, stage, wasm, manifest); err != nil {
		return "", fmt.Errorf("build %s: %w", guest, err)
	}
	return Pack(source, stage, out)
}

func (b HarnessBuilder) compile(
	ctx context.Context,
	guest string,
	work string,
	manifest HarnessManifest,
) (
	wasm string,
	err error,
) {
	if exists(filepath.Join(guest, cargoFile)) {
		return b.compileRust(ctx, guest, work)
	}
	if exists(filepath.Join(guest, goModFile)) {
		return b.compileTinyGo(ctx, guest, work, manifest)
	}
	return "", ErrNoGuest
}

func (b HarnessBuilder) compileRust(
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
	wasm = filepath.Join(work, rustOutput)
	if err = b.run(ctx, guest, "wasm-tools", "component", "new", built[0], "-o", wasm); err != nil {
		return "", err
	}
	return wasm, nil
}

func (b HarnessBuilder) compileTinyGo(
	ctx context.Context,
	guest string,
	work string,
	manifest HarnessManifest,
) (
	wasm string,
	err error,
) {
	wasm = filepath.Join(work, tinygoOutput)
	args := []string{"build", "-target=wasip2", "-no-debug"}
	if exists(filepath.Join(guest, witDir)) {
		args = append(args, "-wit-package", witDir, "-wit-world", manifest.World)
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
	manifest HarnessManifest,
) error {
	body, err := os.ReadFile(filepath.Clean(wasm))
	if err != nil {
		return err
	}
	if err = writeInside(stage, manifest.Wasm, body); err != nil {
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
	return root.WriteFile(name, body, fileMode)
}

func exists(
	path string,
) bool {
	_, err := os.Stat(path)
	return err == nil
}

func bundledDirs() []string {
	return []string{"tools", "events", "ui"}
}
