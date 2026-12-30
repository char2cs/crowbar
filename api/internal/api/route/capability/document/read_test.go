package document_test

import (
	"net/http"
	"testing"

	"github.com/char2cs/crowbar/api/internal/app/model/documentview"
	"github.com/char2cs/crowbar/api/internal/app/model/fileview"
)

func TestReadRoute(t *testing.T) {
	t.Parallel()
	runCases(t, http.MethodGet, []routeCase{
		{
			name:   "workspace document",
			target: contentURL + "?workspace=t1&path=src%2Fa.ts",
			fake: fakeAccess{doc: documentview.Document{
				Ref:      documentview.Ref{Authority: documentview.AuthorityWorkspace, ThreadID: "t1", Path: "src/a.ts"},
				Content:  "hi",
				Encoding: "utf-8",
				Version:  "v1",
			}},
			status: http.StatusOK,
			want:   `{"success":true,"data":{"authority":"workspace","workspaceId":"t1","path":"src/a.ts","content":"hi","encoding":"utf-8","version":"v1"}}`,
			calls:  []string{"read workspace t1 src/a.ts"},
		},
		{
			name:   "space document",
			target: contentURL + "?space=s1&path=draft.md",
			fake: fakeAccess{doc: documentview.Document{
				Ref:     documentview.Ref{Authority: documentview.AuthorityWorkspace, SpaceID: "s1", Path: "draft.md"},
				Content: "d",
			}},
			status: http.StatusOK,
			want:   `{"success":true,"data":{"authority":"workspace","space":"s1","path":"draft.md","content":"d","version":""}}`,
			calls:  []string{"read workspace  draft.md space=s1"},
		},
		{
			name:   "row document",
			target: contentURL + "?folder=r1&path=draft.md",
			fake: fakeAccess{doc: documentview.Document{
				Ref:     documentview.Ref{Authority: documentview.AuthorityWorkspace, FolderID: "r1", Path: "draft.md"},
				Content: "d",
			}},
			status: http.StatusOK,
			want:   `{"success":true,"data":{"authority":"workspace","folder":"r1","path":"draft.md","content":"d","version":""}}`,
			calls:  []string{"read workspace  draft.md folder=r1"},
		},
		{
			name:   "host document omits workspace and empty encoding",
			target: contentURL + "?path=%2Ftmp%2Fx.md",
			fake: fakeAccess{doc: documentview.Document{
				Ref:     documentview.Ref{Authority: documentview.AuthorityHost, Path: "/tmp/x.md"},
				Content: "x",
			}},
			status: http.StatusOK,
			want:   `{"success":true,"data":{"authority":"host","path":"/tmp/x.md","content":"x","version":""}}`,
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
			fake:   fakeAccess{err: fileview.Refused{Extension: "lint", Reason: "locked"}},
			status: http.StatusForbidden,
			want:   refusedBody,
			calls:  []string{"read workspace t1 a"},
		},
	})
}
