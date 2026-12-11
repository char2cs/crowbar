package bundle

import (
	"context"
	"errors"
	"os"

	"github.com/char2cs/crowbar/api/internal/domain"
)

const (
	keyID          = "id"
	reasonReserved = "the id %s is reserved for the extension bundled in the Engine"
	reasonNotGit   = "the bundled package must have id %s, not %s"
)

type Unpacker struct {
	bundleVersions

	specs    bundleSpecReader
	compiler bundleCompiler
	admit    func(id domain.ExtensionID) error
}

func NewUnpacker(
	home string,
	specs bundleSpecReader,
	compiler bundleCompiler,
) *Unpacker {
	return &Unpacker{bundleVersions: bundleVersions{home: home}, specs: specs, compiler: compiler, admit: refuseReserved}
}

func NewBundledUnpacker(
	home string,
	specs bundleSpecReader,
	compiler bundleCompiler,
) *Unpacker {
	return &Unpacker{bundleVersions: bundleVersions{home: home}, specs: specs, compiler: compiler, admit: requireReserved}
}

func (u *Unpacker) Install(
	ctx context.Context,
	path string,
) (
	unpacked Unpacked,
	err error,
) {
	unpacked, err = u.Stage(ctx, path)
	if err != nil {
		return Unpacked{}, err
	}
	if err = u.swap(unpacked.ID, unpacked.Version); err != nil {
		return Unpacked{}, err
	}
	return unpacked, nil
}

func (u *Unpacker) Stage(
	ctx context.Context,
	path string,
) (
	unpacked Unpacked,
	err error,
) {
	raw, digest, err := readPackage(path)
	if err != nil {
		return Unpacked{}, err
	}
	archive, err := unzip(raw)
	if err != nil {
		return Unpacked{}, err
	}
	spec, id, err := u.identify(archive)
	if err != nil {
		return Unpacked{}, err
	}
	created, err := u.unpack(id, spec.Version, archive)
	if err != nil {
		return Unpacked{}, err
	}
	if err = u.compile(ctx, spec, archive); err != nil {
		return Unpacked{}, abandon(err, created)
	}
	return Unpacked{ID: id, Version: spec.Version, Digest: digest}, nil
}

func (u *Unpacker) identify(
	archive map[string][]byte,
) (
	spec UnpackSpec,
	id domain.ExtensionID,
	err error,
) {
	data, err := manifestOf(archive)
	if err != nil {
		return UnpackSpec{}, "", err
	}
	if spec, err = u.specs.Decode(data); err != nil {
		return UnpackSpec{}, "", err
	}
	if id, err = domain.NewExtensionID(spec.ID); err != nil {
		return UnpackSpec{}, "", reject(manifestName, err.Error())
	}
	if err = u.admit(id); err != nil {
		return UnpackSpec{}, "", err
	}
	return spec, id, verify(spec, archive)
}

func refuseReserved(
	id domain.ExtensionID,
) error {
	if id == bundledID {
		return rejectf(keyID, reasonReserved, id)
	}
	return nil
}

func requireReserved(
	id domain.ExtensionID,
) error {
	if id != bundledID {
		return rejectf(keyID, reasonNotGit, bundledID, id)
	}
	return nil
}

func (u *Unpacker) compile(
	ctx context.Context,
	spec UnpackSpec,
	archive map[string][]byte,
) error {
	_, err := u.compiler.Compile(ctx, archive[spec.Wasm])
	if err == nil || ctx.Err() != nil {
		return err
	}
	return reject(spec.Wasm, err.Error())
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
