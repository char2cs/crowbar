package bundled

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"slices"

	"github.com/char2cs/crowbar/api/tests/flows/scenario/arrange"
	"github.com/char2cs/crowbar/api/tests/flows/variant/stage"
	"github.com/char2cs/crowbar/api/tests/flows/variant/verdict"
)

const (
	SampleFixture     = "sample"
	SampleExtensionID = "workflow"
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

func samplePackages() []samplePackage {
	return []samplePackage{
		{id: SampleExtensionID, file: SampleFixture, guest: sampleGuest},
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
	declared []arrange.Fixture,
) bool {
	return slices.ContainsFunc(declared, func(fixture arrange.Fixture) bool {
		return fixture.Extension == SampleFixture
	})
}

func InstallSamples(
	ctx context.Context,
	session stage.Session,
	declared []arrange.Fixture,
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
	jobs []verdict.Job,
) bool {
	return slices.ContainsFunc(jobs, func(job verdict.Job) bool {
		return hasSample(job.Scenario.Given)
	})
}
