package condition

import (
	"errors"
	"fmt"
	"slices"
	"strings"
)

const (
	variantKill9StepPrefix    = "engine-kill9-"
	variantShutdownStepPrefix = "engine-shutdown-"
)

var ErrUnknownVariant = errors.New("scenario: unknown variant")

type Variant string

const (
	VariantSteady        Variant = "steady"
	VariantShellRestart  Variant = "shell-restart"
	VariantExtOff        Variant = "ext-off"
	VariantExtOnAfterOff Variant = "ext-on-after-off"
	VariantExtCrash      Variant = "ext-crash"
	VariantExtReinstall  Variant = "ext-uninstall-reinstall"
	VariantDiskFull      Variant = "disk-full"
	VariantSlowFS        Variant = "slow-fs"
	VariantProviderHang  Variant = "provider-hang"
	VariantNetDrop       Variant = "net-drop"
)

func fixedVariants() []Variant {
	return []Variant{
		VariantSteady,
		VariantShellRestart,
		VariantExtOff,
		VariantExtOnAfterOff,
		VariantExtCrash,
		VariantExtReinstall,
		VariantDiskFull,
		VariantSlowFS,
		VariantProviderHang,
		VariantNetDrop,
	}
}

func (v Variant) Validate() error {
	if slices.Contains(fixedVariants(), v) {
		return nil
	}
	if _, found := v.Kill9Step(); found {
		return nil
	}
	if _, found := v.ShutdownStep(); found {
		return nil
	}
	return fmt.Errorf("validate variant: %q, allowed %s, %s<step id> or %s<step id>: %w", string(v), JoinNames(fixedVariants()), variantKill9StepPrefix, variantShutdownStepPrefix, ErrUnknownVariant)
}

func (v Variant) Kill9Step() (
	step string,
	found bool,
) {
	step, found = strings.CutPrefix(string(v), variantKill9StepPrefix)
	if !found || step == "" {
		return "", false
	}
	return step, true
}

func (v Variant) ShutdownStep() (
	step string,
	found bool,
) {
	step, found = strings.CutPrefix(string(v), variantShutdownStepPrefix)
	if !found || step == "" {
		return "", false
	}
	return step, true
}
