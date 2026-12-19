package fixture

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/app/model"
	"github.com/char2cs/crowbar/api/internal/domain/ledger"
)

type Feeds struct {
	Page  model.FeedRowsPageView
	Item  ledger.Row
	Asked [2]int64
	Seq   int64
	Err   error
}

func (f *Feeds) Subscribe(
	_ context.Context,
	_ string,
	_ int64,
	_ int64,
) (
	frames <-chan model.FeedFrameView,
	err error,
) {
	return nil, f.Err
}

func (f *Feeds) Rows(
	_ context.Context,
	_ string,
	before int64,
	bytes int64,
) (
	page model.FeedRowsPageView,
	err error,
) {
	f.Asked = [2]int64{before, bytes}
	return f.Page, f.Err
}

func (f *Feeds) Row(
	_ context.Context,
	_ string,
	seq int64,
) (
	row ledger.Row,
	err error,
) {
	f.Seq = seq
	return f.Item, f.Err
}

type Artifacts struct {
	Report  model.ThreadTelemetryView
	Found   bool
	Handoff string
	Blob    []byte
	Err     error
}

func (f *Artifacts) Telemetry(
	_ context.Context,
	_ string,
) (
	telemetry model.ThreadTelemetryView,
	found bool,
) {
	return f.Report, f.Found
}

func (f *Artifacts) Handoff(
	_ context.Context,
	_ string,
) (
	handoff string,
	err error,
) {
	return f.Handoff, f.Err
}

func (f *Artifacts) Blob(
	_ context.Context,
	_ string,
	_ string,
) (
	data []byte,
	err error,
) {
	return f.Blob, f.Err
}

type Slash struct {
	Catalog model.ProviderSlashCatalogView
	Asked   string
	Err     error
}

func (f *Slash) SlashCatalog(
	_ context.Context,
	threadID string,
) (
	catalog model.ProviderSlashCatalogView,
	err error,
) {
	f.Asked = threadID
	return f.Catalog, f.Err
}
