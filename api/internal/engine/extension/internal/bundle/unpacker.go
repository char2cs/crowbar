package bundle

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime"
)

const (
	keyID          = "id"
	reasonReserved = "id is reserved for the extension bundled in the Engine: %s"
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
	if id == GitID {
		return rejectf(keyID, reasonReserved, id)
	}
	return nil
}

func requireReserved(
	id domain.ExtensionID,
) error {
	if id != GitID {
		return rejectf(keyID, reasonNotGit, GitID, id)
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

func (u *Unpacker) Wasm(
	id domain.ExtensionID,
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

func (u *Unpacker) Inspect(
	ctx context.Context,
	path string,
) (
	unpacked Unpacked,
	err error,
) {
	if err = ctx.Err(); err != nil {
		return Unpacked{}, err
	}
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
	return Unpacked{ID: id, Version: spec.Version, Digest: digest}, nil
}

const reasonOverLimit = "larger than %d bytes"

func (u *Unpacker) Receive(
	src string,
) (
	incoming string,
	err error,
) {
	if err = requireSize(src); err != nil {
		return "", err
	}
	dir := filepath.Join(u.home, IncomingDir)
	if err = os.MkdirAll(dir, DirMode); err != nil {
		return "", err
	}
	tmp, err := os.CreateTemp(dir, TempPattern)
	if err != nil {
		return "", err
	}
	if err = copyLimited(tmp, src); err != nil {
		return "", errors.Join(err, os.Remove(tmp.Name()))
	}
	incoming = filepath.Join(dir, filepath.Base(src))
	if err = os.Rename(tmp.Name(), incoming); err != nil {
		return "", errors.Join(err, os.Remove(tmp.Name()))
	}
	return incoming, SyncDir(dir)
}

func copyLimited(
	dst *os.File,
	src string,
) error {
	source, err := os.Open(filepath.Clean(src))
	if err != nil {
		return errors.Join(err, dst.Close())
	}
	written, err := io.Copy(dst, io.LimitReader(source, model.MaxPackageBytes+1))
	err = errors.Join(err, source.Close())
	if err == nil && written > model.MaxPackageBytes {
		err = rejectf(packageKey, reasonOverLimit, model.MaxPackageBytes)
	}
	if err == nil {
		err = dst.Sync()
	}
	return errors.Join(err, dst.Close())
}

func requireSize(
	path string,
) error {
	info, err := os.Stat(path)
	if err != nil {
		return err
	}
	if info.Size() > model.MaxPackageBytes {
		return rejectf(packageKey, reasonOverLimit, model.MaxPackageBytes)
	}
	return nil
}

func readPackage(
	path string,
) (
	raw []byte,
	digest string,
	err error,
) {
	if err = requireSize(path); err != nil {
		return nil, "", err
	}
	file, err := os.Open(filepath.Clean(path))
	if err != nil {
		return nil, "", err
	}
	raw, err = io.ReadAll(io.LimitReader(file, model.MaxPackageBytes+1))
	if err = errors.Join(err, file.Close()); err != nil {
		return nil, "", err
	}
	if len(raw) > model.MaxPackageBytes {
		return nil, "", rejectf(packageKey, reasonOverLimit, model.MaxPackageBytes)
	}
	sum := sha256.Sum256(raw)
	return raw, hex.EncodeToString(sum[:]), nil
}

func (u *Unpacker) Recover() error {
	entries, err := os.ReadDir(u.home)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	var failures []error
	for _, entry := range entries {
		if entry.IsDir() {
			failures = append(failures, sweep(filepath.Join(u.home, entry.Name())))
		}
	}
	return errors.Join(failures...)
}

func sweep(
	dir string,
) error {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return err
	}
	var failures []error
	for _, entry := range entries {
		if isLeftover(entry.Name()) {
			failures = append(failures, os.RemoveAll(filepath.Join(dir, entry.Name())))
		}
	}
	return errors.Join(failures...)
}

func isLeftover(
	name string,
) bool {
	return strings.HasPrefix(name, partialPrefix) || strings.HasPrefix(name, TempPrefix)
}

type bundleCompiler interface {
	Compile(ctx context.Context, wasm []byte) (runtime.Module, error)
}

type bundleSpecReader interface {
	Decode(manifest []byte) (UnpackSpec, error)
}

type UnpackSpec struct {
	ID      string
	Version string
	Wasm    string
	Files   map[string]string
}

type Unpacked struct {
	ID      domain.ExtensionID
	Version string
	Digest  string
}

const GitID = domain.ExtensionID("git")

func Seed(
	ctx context.Context,
	home string,
	installer bundledInstaller,
	enroller bundledEnroller,
	pkg []byte,
) error {
	if len(pkg) == 0 {
		return nil
	}
	unpacked, err := installStaged(ctx, home, installer, pkg)
	if err != nil {
		return fmt.Errorf("bundled: install: %w", err)
	}
	if err = enroller.Enroll(ctx, unpacked); err != nil {
		return fmt.Errorf("bundled: enroll %s: %w", unpacked.ID, err)
	}
	return nil
}

func installStaged(
	ctx context.Context,
	home string,
	installer bundledInstaller,
	pkg []byte,
) (
	unpacked Unpacked,
	err error,
) {
	path, err := stage(home, pkg)
	if err != nil {
		return Unpacked{}, err
	}
	unpacked, err = installer.Install(ctx, path)
	return unpacked, errors.Join(err, os.Remove(path))
}

func stage(
	home string,
	pkg []byte,
) (
	path string,
	err error,
) {
	dir := filepath.Join(home, IncomingDir)
	if err = os.MkdirAll(dir, DirMode); err != nil {
		return "", err
	}
	file, err := os.CreateTemp(dir, TempPattern)
	if err != nil {
		return "", err
	}
	if err = fillAndSync(file, pkg); err != nil {
		return "", errors.Join(err, os.Remove(file.Name()))
	}
	return file.Name(), nil
}

type bundledEnroller interface {
	Enroll(ctx context.Context, unpacked Unpacked) error
}

type bundledInstaller interface {
	Install(ctx context.Context, path string) (Unpacked, error)
}

const (
	manifestName     = "crowbar.extension.yaml"
	uiDir            = "ui"
	IncomingDir      = "incoming"
	pointerName      = ".current"
	partialPrefix    = ".unpack-"
	TempPrefix       = ".tmp-"
	TempPattern      = TempPrefix + "*"
	DirMode          = 0o700
	fileMode         = 0o600
	packageKey       = "package"
	unpackedMultiple = 4
	maxUnpackedBytes = unpackedMultiple * model.MaxPackageBytes
)
