package auth_test

import (
	"net/http"
	"testing"

	"github.com/char2cs/crowbar/api/internal/app/usecase/pairing"
	domainclient "github.com/char2cs/crowbar/api/internal/domain/client"
)

func revokedStore() *memoryClients {
	store := pairedStore()
	store.revoke(pairedID)
	return store
}

func otherClientsStore() *memoryClients {
	return &memoryClients{clients: []domainclient.Client{
		{ID: "c0", Name: "tablet", TokenHash: pairing.HashToken("tablet-token")},
		{ID: pairedID, Name: pairedName, TokenHash: pairing.HashToken(token)},
	}}
}

func TestLookup_MatchesOnlyAnActiveClient(t *testing.T) {
	t.Parallel()
	tests := []authCase{
		{name: "revoked client", overTLS: true, authorization: "Bearer " + token, store: revokedStore(), wantStatus: http.StatusUnauthorized, wantMessage: notPaired},
		{name: "no clients", overTLS: true, authorization: "Bearer " + token, store: &memoryClients{}, wantStatus: http.StatusUnauthorized, wantMessage: notPaired},
		{name: "picks the matching client among several", overTLS: true, authorization: "Bearer " + token, store: otherClientsStore(), wantStatus: http.StatusNoContent, wantPaired: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, tt.run)
	}
}
