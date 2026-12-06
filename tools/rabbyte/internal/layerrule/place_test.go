package layerrule_test

import (
	"testing"

	"github.com/char2cs/crowbar/tools/rabbyte/internal/layerrule"
)

func assertClassify(
	t *testing.T,
	relative string,
	want layerrule.Place,
) {
	t.Helper()
	if got := layerrule.Classify(relative); got != want {
		t.Errorf("got %+v want %+v", got, want)
	}
}

func TestClassify(t *testing.T) {
	tests := []struct {
		relative string
		want     layerrule.Place
	}{
		{relative: "internal", want: layerrule.Place{Layer: layerrule.LayerRoot}},
		{relative: "internal/domain/space", want: layerrule.Place{Layer: layerrule.LayerDomain, Path: "domain/space"}},
		{relative: "internal/core/paths", want: layerrule.Place{Layer: layerrule.LayerCore, Path: "core/paths"}},
		{relative: "internal/engine", want: layerrule.Place{Layer: layerrule.LayerEngine, Path: "engine"}},
		{relative: "internal/engine/agent/port", want: layerrule.Place{Layer: layerrule.LayerEngine, Path: "engine/agent/port"}},
		{relative: "internal/adapter/migration", want: layerrule.Place{Layer: layerrule.LayerAdapter, Path: "adapter/migration"}},
		{relative: "internal/app", want: layerrule.Place{Layer: layerrule.LayerApp, Path: "app"}},
		{relative: "internal/app/repository/space", want: layerrule.Place{Layer: layerrule.LayerRepository, Path: "app/repository/space"}},
		{relative: "internal/app/flow/slot", want: layerrule.Place{Layer: layerrule.LayerFlow, Path: "app/flow/slot"}},
		{relative: "internal/app/usecase/thread", want: layerrule.Place{Layer: layerrule.LayerUsecase, Path: "app/usecase/thread"}},
		{relative: "internal/app/access/file", want: layerrule.Place{Layer: layerrule.LayerAccess, Path: "app/access/file"}},
		{relative: "internal/app/model", want: layerrule.Place{Layer: layerrule.LayerModel, Path: "app/model"}},
		{relative: "internal/app/streams", want: layerrule.Place{Layer: layerrule.LayerApp, Path: "app/streams"}},
		{relative: "internal/api/stream", want: layerrule.Place{Layer: layerrule.LayerAPI, Path: "api/stream"}},
		{relative: "internal/perf", want: layerrule.Place{Layer: layerrule.LayerOther, Path: "perf"}},
		{relative: "cmd/crowbar", want: layerrule.Place{Layer: layerrule.LayerCommand, Path: "cmd/crowbar"}},
		{relative: "tests/extkit", want: layerrule.Place{Layer: layerrule.LayerOutside, Path: "tests/extkit"}},
		{relative: ".", want: layerrule.Place{Layer: layerrule.LayerOutside, Path: "."}},
	}
	for _, test := range tests {
		t.Run(test.relative, func(t *testing.T) {
			assertClassify(t, test.relative, test.want)
		})
	}
}
