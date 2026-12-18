package place_test

import (
	"testing"

	"github.com/char2cs/crowbar/tools/rabbyte/internal/layerrule/internal/place"
)

func assertClassify(
	t *testing.T,
	relative string,
	want place.Place,
) {
	t.Helper()
	if got := place.Classify(relative); got != want {
		t.Errorf("got %+v want %+v", got, want)
	}
}

func TestClassify(t *testing.T) {
	tests := []struct {
		relative string
		want     place.Place
	}{
		{relative: "internal", want: place.Place{Layer: place.LayerRoot}},
		{relative: "internal/domain/space", want: place.Place{Layer: place.LayerDomain, Path: "domain/space"}},
		{relative: "internal/core/paths", want: place.Place{Layer: place.LayerCore, Path: "core/paths"}},
		{relative: "internal/engine", want: place.Place{Layer: place.LayerEngine, Path: "engine"}},
		{relative: "internal/engine/agent/port", want: place.Place{Layer: place.LayerEngine, Path: "engine/agent/port"}},
		{relative: "internal/adapter/migration", want: place.Place{Layer: place.LayerAdapter, Path: "adapter/migration"}},
		{relative: "internal/app", want: place.Place{Layer: place.LayerApp, Path: "app"}},
		{relative: "internal/app/repository/space", want: place.Place{Layer: place.LayerRepository, Path: "app/repository/space"}},
		{relative: "internal/app/flow/slot", want: place.Place{Layer: place.LayerFlow, Path: "app/flow/slot"}},
		{relative: "internal/app/usecase/thread", want: place.Place{Layer: place.LayerUsecase, Path: "app/usecase/thread"}},
		{relative: "internal/app/access/file", want: place.Place{Layer: place.LayerAccess, Path: "app/access/file"}},
		{relative: "internal/app/model", want: place.Place{Layer: place.LayerModel, Path: "app/model"}},
		{relative: "internal/app/streams", want: place.Place{Layer: place.LayerApp, Path: "app/streams"}},
		{relative: "internal/api/stream", want: place.Place{Layer: place.LayerAPI, Path: "api/stream"}},
		{relative: "internal/perf", want: place.Place{Layer: place.LayerOther, Path: "perf"}},
		{relative: "cmd/crowbar", want: place.Place{Layer: place.LayerCommand, Path: "cmd/crowbar"}},
		{relative: "tests/extkit", want: place.Place{Layer: place.LayerOutside, Path: "tests/extkit"}},
		{relative: ".", want: place.Place{Layer: place.LayerOutside, Path: "."}},
	}
	for _, test := range tests {
		t.Run(test.relative, func(t *testing.T) {
			assertClassify(t, test.relative, test.want)
		})
	}
}
