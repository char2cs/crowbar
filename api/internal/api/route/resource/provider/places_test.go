package provider_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/api/route/resource/provider"
	"github.com/char2cs/crowbar/api/internal/app/model/providerview"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

type placeSlash struct {
	asked []string
}

func (f *placeSlash) SlashCatalog(
	context.Context,
	string,
) (
	view providerview.SlashCatalogView,
	err error,
) {
	return view, nil
}

func (f *placeSlash) SpaceCatalog(
	_ context.Context,
	spaceID string,
	providerID string,
) (
	view providerview.SlashCatalogView,
	err error,
) {
	return f.answer("space", spaceID, providerID)
}

func (f *placeSlash) CheckoutCatalog(
	_ context.Context,
	threadID string,
	providerID string,
) (
	view providerview.SlashCatalogView,
	err error,
) {
	return f.answer("thread", threadID, providerID)
}

func (f *placeSlash) answer(
	kind string,
	id string,
	providerID string,
) (
	view providerview.SlashCatalogView,
	err error,
) {
	if providerID == "" {
		return view, problem.New(problem.InvalidArgument, "provider id is required")
	}
	f.asked = append(f.asked, kind+" "+id+" "+providerID)
	return providerview.SlashCatalogView{ProviderID: providerID, Completeness: "declared"}, nil
}

func TestRegisterPlacesAnswersForASpaceAndForAThreadsCheckout(t *testing.T) {
	gin.SetMode(gin.TestMode)
	tests := []struct {
		name   string
		path   string
		status int
		asked  []string
	}{
		{"a space", "/spaces/s1/slash-catalog?provider=p", http.StatusOK, []string{"space s1 p"}},
		{"a thread", "/threads/t1/slash-catalog?provider=p", http.StatusOK, []string{"thread t1 p"}},
		{"no provider", "/spaces/s1/slash-catalog", http.StatusBadRequest, nil},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			commands := &placeSlash{}
			engine := gin.New()
			provider.RegisterPlaces(engine.Group("/spaces/:id"), engine.Group("/threads/:id"), commands)
			recorder := httptest.NewRecorder()

			engine.ServeHTTP(recorder, httptest.NewRequestWithContext(t.Context(), http.MethodGet, tc.path, nil))

			assert.Equal(t, tc.status, recorder.Code)
			assert.Equal(t, tc.asked, commands.asked)
		})
	}
}
