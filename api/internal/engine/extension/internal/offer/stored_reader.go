package offer

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/fault"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/unpack"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/version/release"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry"
)

const noStagedFmt = "staged update of %s"

type storedReader struct {
	catalog   release.Catalog
	installed registry.Registry
}

func (s *storedReader) Of(
	unpacked unpack.Result,
) (
	offered registry.Offer,
	ask registry.Ask,
	storage int,
	err error,
) {
	return registry.NewReader(s.catalog.Pinned(unpacked.Version)).Read(unpacked)
}

func (s *storedReader) Current(
	held *registry.Record,
) (
	offered registry.Offer,
	err error,
) {
	current := unpack.Result{ID: held.ID, Version: held.Current.Version.String(), Digest: held.Current.Digest}
	offered, _, _, err = s.Of(current)
	return offered, err
}

func (s *storedReader) Staged(
	ctx context.Context,
	id extension.ID,
) (
	held *registry.Record,
	unpacked unpack.Result,
	err error,
) {
	held, err = s.installed.Records.Find(ctx, id)
	if err != nil {
		return nil, unpacked, err
	}
	if held == nil || held.Staged == nil {
		return nil, unpacked, fault.NotFound{What: fmt.Sprintf(noStagedFmt, id)}
	}
	return held, unpack.Result{ID: id, Version: held.Staged.Version.String(), Digest: held.Staged.Digest}, nil
}
