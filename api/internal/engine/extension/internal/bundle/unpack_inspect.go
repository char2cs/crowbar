package bundle

import "context"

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
