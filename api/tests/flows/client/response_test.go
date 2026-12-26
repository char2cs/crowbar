package client_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/client"
)

func TestResponse_Data(t *testing.T) {
	tests := []struct {
		name    string
		body    string
		want    string
		wantErr bool
	}{
		{name: "envelope", body: `{"data":{"id":"a"}}`, want: "a"},
		{name: "not json", body: `<html>`, wantErr: true},
		{name: "data of the wrong shape", body: `{"data":[1]}`, wantErr: true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var dest struct {
				ID string `json:"id"`
			}
			err := client.Response{Status: 200, Body: []byte(tc.body)}.Data(&dest)
			require.Equal(t, tc.wantErr, err != nil)
			require.Equal(t, tc.want, dest.ID)
		})
	}
}
