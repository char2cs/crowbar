package document_test

import (
	"net/http"
	"testing"

	access "github.com/char2cs/crowbar/api/internal/app/access/document"
)

func TestReadRoute(t *testing.T) {
	t.Parallel()
	runCases(t, http.MethodGet, []routeCase{
		{
			name:   "workspace document",
			target: contentURL + "?workspace=t1&path=src%2Fa.ts",
			fake: fakeAccess{doc: access.Document{
				Ref:      access.Ref{Authority: access.AuthorityWorkspace, ThreadID: "t1", Path: "src/a.ts"},
				Content:  "hi",
				Encoding: "utf-8",
			}},
			status: http.StatusOK,
			want:   `{"success":true,"data":{"authority":"workspace","workspaceId":"t1","path":"src/a.ts","content":"hi","encoding":"utf-8"}}`,
			calls:  []string{"read workspace t1 src/a.ts"},
		},
		{
			name:   "host document omits workspace and empty encoding",
			target: contentURL + "?path=%2Ftmp%2Fx.md",
			fake: fakeAccess{doc: access.Document{
				Ref:     access.Ref{Authority: access.AuthorityHost, Path: "/tmp/x.md"},
				Content: "x",
			}},
			status: http.StatusOK,
			want:   `{"success":true,"data":{"authority":"host","path":"/tmp/x.md","content":"x"}}`,
			calls:  []string{"read   /tmp/x.md"},
		},
		{
			name:   "missing path",
			target: contentURL + "?workspace=t1",
			status: http.StatusBadRequest,
			want:   `{"success":false,"code":"invalid_argument","error":"path is required"}`,
		},
		{
			name:   "refusal names the extension",
			target: contentURL + "?workspace=t1&path=a",
			fake:   fakeAccess{err: access.Refused{Extension: "lint", Reason: "locked"}},
			status: http.StatusForbidden,
			want:   refusedBody,
			calls:  []string{"read workspace t1 a"},
		},
	})
}
