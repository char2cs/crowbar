package bundle

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"maps"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/archive"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/layout"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/fault"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/quota"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/unpack"
)

type bundled struct {
	*packages
}

func (b bundled) Install(
	ctx context.Context,
	pkg []byte,
) (
	unpacked unpack.Result,
	err error,
) {
	if len(pkg) > quota.MaxPackageBytes {
		return b.packages.Install(ctx, pkg)
	}
	unpacked, intact, err := b.installed(pkg)
	if err != nil || intact {
		return unpacked, err
	}
	return b.packages.Install(ctx, pkg)
}

func (b bundled) installed(
	pkg []byte,
) (
	unpacked unpack.Result,
	intact bool,
	err error,
) {
	members, err := archive.Listing(pkg)
	if err != nil {
		return unpack.Result{}, false, err
	}
	manifest, err := archive.ManifestOf(members)
	if err != nil {
		return unpack.Result{}, false, err
	}
	spec, id, err := b.named(manifest)
	if err != nil {
		return unpack.Result{}, false, err
	}
	if err = archive.VerifyListing(spec, members); err != nil {
		return unpack.Result{}, false, err
	}
	current, err := b.Current(id)
	if errors.Is(err, fault.ErrNotFound) {
		return unpack.Result{}, false, nil
	}
	if err != nil {
		return unpack.Result{}, false, err
	}
	if current != spec.Version {
		return unpack.Result{}, false, nil
	}
	digests := maps.Clone(spec.Files)
	digests[layout.ManifestName] = hexSum(manifest)
	intact, err = layout.HoldsDigests(b.VersionDir(id, spec.Version), digests)
	return unpack.Result{ID: id, Version: spec.Version, Digest: hexSum(pkg)}, intact, err
}

func hexSum(
	data []byte,
) string {
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}
