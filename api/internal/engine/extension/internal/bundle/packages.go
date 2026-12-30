package bundle

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
	domainbundle "github.com/char2cs/crowbar/api/internal/domain/extension/bundle"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/archive"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/layout"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/quota"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/unpack"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/version"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/version/release"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/loader"
)

const (
	keyID           = "id"
	reasonReserved  = "id is reserved for an extension that comes with Crowbar: %s"
	reasonOtherID   = "the package listed as %s has id %s"
	reasonOverLimit = "larger than %d bytes"
)

type packages struct {
	release.Catalog
	release.Rotation
	release.Removal
	release.Reader
	release.Extraction

	home     string
	specs    unpack.SpecReader
	compiler unpack.Compiler
	admit    func(id extension.ID) error
}

func (u *packages) Install(
	ctx context.Context,
	pkg []byte,
) (
	unpacked unpack.Result,
	err error,
) {
	unpacked, err = u.unpackWithinLimit(ctx, pkg)
	if err != nil {
		return unpack.Result{}, err
	}
	if err = u.Activate(unpacked.ID, unpacked.Version); err != nil {
		return unpack.Result{}, err
	}
	return unpacked, nil
}

func (u *packages) unpackWithinLimit(
	ctx context.Context,
	pkg []byte,
) (
	unpacked unpack.Result,
	err error,
) {
	if len(pkg) > quota.MaxPackageBytes {
		return unpack.Result{}, archive.Rejectf(archive.PackageKey, reasonOverLimit, quota.MaxPackageBytes)
	}
	return u.unpackBytes(ctx, pkg, hexSum(pkg))
}

func (u *packages) Activate(
	id extension.ID,
	target string,
) error {
	return archive.Unwritten(u.Rotation.Activate(id, target))
}

func (u *packages) Stage(
	ctx context.Context,
	path string,
) (
	unpacked unpack.Result,
	err error,
) {
	raw, digest, err := archive.ReadPackage(path)
	if err != nil {
		return unpack.Result{}, err
	}
	return u.unpackBytes(ctx, raw, digest)
}

func (u *packages) unpackBytes(
	ctx context.Context,
	raw []byte,
	digest string,
) (
	unpacked unpack.Result,
	err error,
) {
	files, err := archive.Unzip(raw)
	if err != nil {
		return unpack.Result{}, err
	}
	spec, id, err := u.identify(files)
	if err != nil {
		return unpack.Result{}, err
	}
	created, err := u.Extract(id, spec.Version, files)
	if err != nil {
		return unpack.Result{}, archive.Unwritten(err)
	}
	if err = u.compile(ctx, spec, files); err != nil {
		return unpack.Result{}, abandon(err, created)
	}
	return unpack.Result{ID: id, Version: spec.Version, Digest: digest}, nil
}

func (u *packages) identify(
	files map[string][]byte,
) (
	spec unpack.Spec,
	id extension.ID,
	err error,
) {
	data, err := archive.ManifestOf(files)
	if err != nil {
		return unpack.Spec{}, "", err
	}
	if spec, id, err = u.named(data); err != nil {
		return unpack.Spec{}, "", err
	}
	return spec, id, archive.Verify(spec, files)
}

func (u *packages) named(
	manifest []byte,
) (
	spec unpack.Spec,
	id extension.ID,
	err error,
) {
	if spec, err = u.specs.Decode(manifest); err != nil {
		return unpack.Spec{}, "", err
	}
	if id, err = extension.NewID(spec.ID); err != nil {
		return unpack.Spec{}, "", archive.Reject(layout.ManifestName, err.Error())
	}
	if err = u.admit(id); err != nil {
		return unpack.Spec{}, "", err
	}
	return spec, id, nil
}

func (u *packages) compile(
	ctx context.Context,
	spec unpack.Spec,
	files map[string][]byte,
) error {
	module, err := u.compiler.Compile(ctx, files[spec.Wasm])
	if err == nil {
		return closeCompiled(ctx, module)
	}
	if ctx.Err() != nil || archive.WriteFailed(err) {
		return archive.Unwritten(err)
	}
	return archive.Reject(spec.Wasm, err.Error())
}

func closeCompiled(
	ctx context.Context,
	module loader.Module,
) error {
	if err := module.Close(ctx); err != nil {
		return fmt.Errorf("close compiled component: %w", err)
	}
	return nil
}

func (u *packages) Wasm(
	id extension.ID,
) (
	[]byte,
	error,
) {
	data, err := u.Manifest(id)
	if err != nil {
		return nil, err
	}
	spec, err := u.specs.Decode(data)
	if err != nil {
		return nil, err
	}
	return u.File(id, spec.Wasm)
}

func (u *packages) Inspect(
	ctx context.Context,
	path string,
) (
	unpacked unpack.Result,
	err error,
) {
	if err = ctx.Err(); err != nil {
		return unpack.Result{}, err
	}
	raw, digest, err := archive.ReadPackage(path)
	if err != nil {
		return unpack.Result{}, err
	}
	files, err := archive.Unzip(raw)
	if err != nil {
		return unpack.Result{}, err
	}
	spec, id, err := u.identify(files)
	if err != nil {
		return unpack.Result{}, err
	}
	return unpack.Result{ID: id, Version: spec.Version, Digest: digest}, nil
}

func (u *packages) Receive(
	src string,
) (
	incoming string,
	err error,
) {
	if err = archive.RequireSize(src); err != nil {
		return "", err
	}
	dir := filepath.Join(u.home, layout.IncomingDir)
	if err = os.MkdirAll(dir, layout.DirMode); err != nil {
		return "", archive.Unwritten(err)
	}
	tmp, err := os.CreateTemp(dir, layout.TempPattern)
	if err != nil {
		return "", archive.Unwritten(err)
	}
	if err = archive.CopyLimited(tmp, src); err != nil {
		return "", errors.Join(err, os.Remove(tmp.Name()))
	}
	incoming = filepath.Join(dir, filepath.Base(src))
	if err = os.Rename(tmp.Name(), incoming); err != nil {
		return "", errors.Join(archive.Unwritten(err), os.Remove(tmp.Name()))
	}
	return incoming, archive.Unwritten(layout.SyncDir(dir))
}

func refusing(
	reserved domainbundle.Bundle,
) func(
	id extension.ID,
) error {
	return func(
		id extension.ID,
	) error {
		if reserved.Holds(id) {
			return archive.Rejectf(keyID, reasonReserved, id)
		}
		return nil
	}
}

func requiring(
	listed extension.ID,
) func(
	id extension.ID,
) error {
	return func(
		id extension.ID,
	) error {
		if id != listed {
			return archive.Rejectf(keyID, reasonOtherID, listed, id)
		}
		return nil
	}
}

func abandon(
	cause error,
	created string,
) error {
	if created == "" {
		return cause
	}
	return errors.Join(cause, os.RemoveAll(created))
}

func NewUnpacker(
	home string,
	specs unpack.SpecReader,
	compiler unpack.Compiler,
	reserved domainbundle.Bundle,
) Unpacker {
	return assemble(newPackages(version.New(home), home, specs, compiler, refusing(reserved)))
}

func NewBundledUnpacker(
	home string,
	specs unpack.SpecReader,
	compiler unpack.Compiler,
	listed extension.ID,
) Unpacker {
	opened := newPackages(version.NewRebuildable(home), home, specs, compiler, requiring(listed))
	unpacker := assemble(opened)
	unpacker.Staging = bundled{opened}
	return unpacker
}

func newPackages(
	versions version.Set,
	home string,
	specs unpack.SpecReader,
	compiler unpack.Compiler,
	admit func(id extension.ID) error,
) *packages {
	return &packages{
		Catalog:    versions.Catalog,
		Rotation:   versions.Rotation,
		Removal:    versions.Removal,
		Reader:     versions.Reader,
		Extraction: versions.Extraction,
		home:       home,
		specs:      specs,
		compiler:   compiler,
		admit:      admit,
	}
}

func assemble(
	opened *packages,
) (
	unpacker Unpacker,
) {
	return Unpacker{
		Staging:  opened,
		Intake:   opened,
		Catalog:  opened.Catalog,
		Rotation: opened,
		Removal:  opened.Removal,
		Reader:   opened.Reader,
	}
}
