package attachment_test

import (
	"bytes"
	"errors"
	"mime/multipart"
	"net/http"
	"testing"

	"github.com/stretchr/testify/require"
)

const maxAttachmentBytes = 25 << 20

func multipartBody(
	t *testing.T,
	id string,
	fileName string,
	content []byte,
) (
	body *bytes.Buffer,
	contentType string,
) {
	t.Helper()
	body = &bytes.Buffer{}
	writer := multipart.NewWriter(body)
	if id != "" {
		require.NoError(t, writer.WriteField("id", id))
	}
	if content != nil {
		part, err := writer.CreateFormFile("file", fileName)
		require.NoError(t, err)
		_, err = part.Write(content)
		require.NoError(t, err)
	}
	require.NoError(t, writer.Close())
	return body, writer.FormDataContentType()
}

func TestUploadMultipart(t *testing.T) {
	tests := []struct {
		name       string
		id         string
		fileName   string
		content    []byte
		usecaseErr error
		wantStatus int
		wantName   string
		wantData   []byte
	}{
		{"stores and answers 201", "a1", "note.txt", []byte("hello"), nil, http.StatusCreated, "note.txt", []byte("hello")},
		{"requires an id", "", "note.txt", []byte("hello"), nil, http.StatusBadRequest, "", nil},
		{"requires a file field", "a1", "", nil, nil, http.StatusBadRequest, "", nil},
		{"oversized body is 413", "a1", "big.bin", make([]byte, maxAttachmentBytes+1), nil, http.StatusRequestEntityTooLarge, "", nil},
		{"exactly at the cap is accepted", "a1", "cap.bin", make([]byte, maxAttachmentBytes), nil, http.StatusCreated, "cap.bin", make([]byte, maxAttachmentBytes)},
		{"usecase failure is reported", "a1", "note.txt", []byte("hello"), errors.New("disk"), http.StatusInternalServerError, "note.txt", []byte("hello")},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			attachments := &fakeAttachments{err: tt.usecaseErr}
			engine := attachmentEngine(t, attachments, &fakeUploads{})
			body, contentType := multipartBody(t, tt.id, tt.fileName, tt.content)

			rec := serveAs(t, engine, http.MethodPost, "/"+threadID+"/attachments", contentType, body)

			require.Equal(t, tt.wantStatus, rec.Code, rec.Body.String())
			require.Equal(t, tt.wantName, attachments.uploaded.Name)
			require.Equal(t, tt.wantData, attachments.uploaded.Data)
		})
	}
}
