package space_test

import (
	"errors"
	"net/http"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestPutIconAnswers(t *testing.T) {
	tests := []struct {
		name       string
		path       string
		prepare    func(p *pictures)
		wantStatus int
		wantStored bool
		wantImage  bool
	}{
		{name: "stores the image and flags the space", path: "/spaces/s1/icon", prepare: func(*pictures) {}, wantStatus: http.StatusNoContent, wantStored: true, wantImage: true},
		{name: "unreadable upload", path: "/spaces/s1/icon", prepare: func(p *pictures) { p.uploadOK = false }, wantStatus: http.StatusBadRequest},
		{name: "invalid image", path: "/spaces/s1/icon", prepare: func(p *pictures) { p.validOK = false }, wantStatus: http.StatusBadRequest},
		{name: "store failure", path: "/spaces/s1/icon", prepare: func(p *pictures) { p.storeErr = errors.New("disk full") }, wantStatus: http.StatusInternalServerError},
		{name: "unknown space", path: "/spaces/nope/icon", prepare: func(*pictures) {}, wantStatus: http.StatusNotFound},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := newFixture(t, seeded("s1")...)
			tt.prepare(f.pictures)

			rec := f.serve(t, http.MethodPut, tt.path, "")

			require.Equal(t, tt.wantStatus, rec.Code)
			require.Equal(t, tt.wantStored, len(f.pictures.stored) == 1)
			require.Equal(t, tt.wantImage, f.world.spaces[0].Icon.HasImage)
			require.Equal(t, tt.wantStored, hasStored(f.pictures, crowbarHome+"/projects/s1/icon"))
		})
	}
}

func hasStored(
	p *pictures,
	path string,
) bool {
	_, ok := p.stored[path]
	return ok
}
