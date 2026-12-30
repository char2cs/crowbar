package document_test

import (
	"fmt"
	"net/http"
	"testing"

	"github.com/char2cs/crowbar/api/internal/app/model/documentview"
	"github.com/char2cs/crowbar/api/internal/app/model/fileview"
	workbench "github.com/char2cs/crowbar/api/internal/engine/workbench/file"
)

func TestWriteRoute(t *testing.T) {
	t.Parallel()
	runCases(t, http.MethodPut, []routeCase{
		{
			name:   "workspace document",
			target: contentURL,
			body:   `{"workspaceId":"t1","path":"a.txt","content":"hi","encoding":"utf-8"}`,
			fake:   fakeAccess{ref: documentview.Ref{Authority: documentview.AuthorityWorkspace, ThreadID: "t1", Path: "a.txt"}},
			status: http.StatusOK,
			want:   `{"success":true,"data":{"authority":"workspace","workspaceId":"t1","path":"a.txt","version":""}}`,
			calls:  []string{"write workspace t1 a.txt hi utf-8"},
		},
		{
			name:   "space document",
			target: contentURL,
			body:   `{"space":"s1","path":"draft.md","content":"d"}`,
			fake:   fakeAccess{ref: documentview.Ref{Authority: documentview.AuthorityWorkspace, SpaceID: "s1", Path: "draft.md"}},
			status: http.StatusOK,
			want:   `{"success":true,"data":{"authority":"workspace","space":"s1","path":"draft.md","version":""}}`,
			calls:  []string{"write workspace  draft.md d  space=s1"},
		},
		{
			name:   "row document",
			target: contentURL,
			body:   `{"folder":"r1","path":"draft.md","content":"d"}`,
			fake:   fakeAccess{ref: documentview.Ref{Authority: documentview.AuthorityWorkspace, FolderID: "r1", Path: "draft.md"}},
			status: http.StatusOK,
			want:   `{"success":true,"data":{"authority":"workspace","folder":"r1","path":"draft.md","version":""}}`,
			calls:  []string{"write workspace  draft.md d  folder=r1"},
		},
		{
			name:   "host document",
			target: contentURL,
			body:   `{"path":"/tmp/x.md","content":"x"}`,
			fake:   fakeAccess{ref: documentview.Ref{Authority: documentview.AuthorityHost, Path: "/tmp/x.md"}},
			status: http.StatusOK,
			want:   `{"success":true,"data":{"authority":"host","path":"/tmp/x.md","version":""}}`,
			calls:  []string{"write   /tmp/x.md x "},
		},
		{
			name:   "conditional write answers the new version",
			target: contentURL,
			body:   `{"workspaceId":"t1","path":"a","content":"c","baseVersion":"v1"}`,
			fake:   fakeAccess{ref: documentview.Ref{Authority: documentview.AuthorityWorkspace, ThreadID: "t1", Path: "a"}, version: "v2"},
			status: http.StatusOK,
			want:   `{"success":true,"data":{"authority":"workspace","workspaceId":"t1","path":"a","version":"v2"}}`,
			calls:  []string{"write workspace t1 a c  base=v1"},
		},
		{
			name:   "a changed document is a conflict with its own code",
			target: contentURL,
			body:   `{"workspaceId":"t1","path":"a","baseVersion":"v1"}`,
			fake:   fakeAccess{err: fmt.Errorf("document access: write: %w", workbench.ErrDocumentChanged)},
			status: http.StatusConflict,
			want:   `{"success":false,"code":"document_changed","error":"the document changed on disk"}`,
			calls:  []string{"write workspace t1 a   base=v1"},
		},
		{
			name:   "missing path",
			target: contentURL,
			body:   `{"workspaceId":"t1"}`,
			status: http.StatusBadRequest,
			want:   `{"success":false,"code":"invalid_argument","error":"path is required"}`,
		},
		{
			name:   "malformed body",
			target: contentURL,
			body:   `{`,
			status: http.StatusBadRequest,
		},
		{
			name:   "refusal names the extension",
			target: contentURL,
			body:   `{"workspaceId":"t1","path":"a"}`,
			fake:   fakeAccess{err: fileview.Refused{Extension: "lint", Reason: "locked"}},
			status: http.StatusForbidden,
			want:   refusedBody,
			calls:  []string{"write workspace t1 a  "},
		},
	})
}
