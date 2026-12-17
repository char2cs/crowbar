package variant

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"slices"

	"github.com/char2cs/crowbar/api/tests/flows/scenario"
)

const (
	sampleFixture     = "sample"
	sampleExtensionID = "workflow"
	sampleGuest       = "workflow"
	forgeExtensionID  = "forge"
	forgeFile         = "forge"
	forgeGuest        = "provider"
	consumerID        = "consumer"
	consumerFile      = "consumer"
	consumerGuest     = "consumer"
	ExtensionsDir     = "extensions"
	samplesDirMode    = 0o700
)

type samplePackage struct {
	id    string
	file  string
	guest string
}

type Build func(ctx context.Context, guest string, out string) (string, error)

func samplePackages() []samplePackage {
	return []samplePackage{
		{id: sampleExtensionID, file: sampleFixture, guest: sampleGuest},
		{id: forgeExtensionID, file: forgeFile, guest: forgeGuest},
		{id: consumerID, file: consumerFile, guest: consumerGuest},
	}
}

func packageFile(
	extension string,
) string {
	for _, pack := range samplePackages() {
		if pack.id == extension {
			return pack.file
		}
	}
	return extension
}

func BuildSamples(
	ctx context.Context,
	build Build,
	guests string,
	out string,
) error {
	if err := os.MkdirAll(out, samplesDirMode); err != nil {
		return fmt.Errorf("build samples: %w", err)
	}
	for _, pack := range samplePackages() {
		built, err := build(ctx, filepath.Join(guests, pack.guest), out)
		if err != nil {
			return fmt.Errorf("build sample %q: %w", pack.id, err)
		}
		if err = os.Rename(built, filepath.Join(out, pack.file+packageSuffix)); err != nil {
			return fmt.Errorf("build sample %q: %w", pack.id, err)
		}
	}
	return nil
}

func hasSample(
	declared []scenario.Fixture,
) bool {
	return slices.ContainsFunc(declared, func(fixture scenario.Fixture) bool {
		return fixture.Extension == sampleFixture
	})
}

func installSamples(
	ctx context.Context,
	session Session,
	declared []scenario.Fixture,
) error {
	if !hasSample(declared) {
		return nil
	}
	for _, pack := range samplePackages() {
		if err := session.Extensions.Reinstaller.Install(ctx, pack.id); err != nil {
			return fmt.Errorf("install sample %q: %w", pack.id, err)
		}
	}
	for _, pack := range samplePackages() {
		if err := session.Extensions.Approver.Approve(ctx, pack.id); err != nil {
			return fmt.Errorf("approve sample %q: %w", pack.id, err)
		}
		if err := session.Extensions.Toggler.Enable(ctx, pack.id); err != nil {
			return fmt.Errorf("enable sample %q: %w", pack.id, err)
		}
	}
	return nil
}

func NeedsSamples(
	jobs []Job,
) bool {
	return slices.ContainsFunc(jobs, func(job Job) bool {
		return hasSample(job.Scenario.Given)
	})
}
