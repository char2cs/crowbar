package terminal_test

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestCreateRequestBody(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name        string
		body        string
		status      int
		wantOwner   string
		wantProfile string
	}{
		{name: "empty body uses the default profile", body: "", status: http.StatusCreated, wantOwner: "t1"},
		{name: "profile id is passed on", body: `{"profileId":"p1"}`, status: http.StatusCreated, wantOwner: "t1", wantProfile: "p1"},
		{name: "unknown fields are ignored", body: `{"profileId":"p1","extra":1}`, status: http.StatusCreated, wantOwner: "t1", wantProfile: "p1"},
		{name: "malformed body is refused before launching", body: `{"profileId":`, status: http.StatusBadRequest},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			fake := &fakeAccess{created: "s9"}
			rec := do(newRouter(fake), http.MethodPost, "/v1/threads/t1/terminals", tc.body)
			require.Equal(t, tc.status, rec.Code, rec.Body.String())
			require.Equal(t, tc.wantOwner, fake.owner)
			require.Equal(t, tc.wantProfile, fake.profileID)
		})
	}
}
