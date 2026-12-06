package engine

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
)

const (
	binaryName  = "crowbar"
	buildTags   = "testhooks,noEmbed"
	mainPackage = "./cmd/crowbar"
	envGoBin    = "GOBIN"
)

type Builder struct {
	APIDir string
	OutDir string
}

func (b Builder) Build(
	ctx context.Context,
) (
	binary Binary,
	err error,
) {
	cmd := exec.CommandContext(ctx, "go", "install", "-tags", buildTags, mainPackage)
	cmd.Dir = b.APIDir
	cmd.Env = append(os.Environ(), envGoBin+"="+b.OutDir)
	if output, runErr := cmd.CombinedOutput(); runErr != nil {
		return Binary{}, fmt.Errorf("install crowbar: %w: %s", runErr, output)
	}
	return Binary{Path: filepath.Join(b.OutDir, binaryName)}, nil
}
