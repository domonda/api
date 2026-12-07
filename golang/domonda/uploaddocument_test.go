package domonda

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"unger.software/go-fs"

	"github.com/domonda/go-types/uu"
)

// uploadServer starts a test server for the upload endpoint
// that passes each parsed multipart request to handle.
func uploadServer(t *testing.T, handle func(w http.ResponseWriter, r *http.Request)) context.Context {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !assert.Equal(t, "/upload", r.URL.Path) {
			http.NotFound(w, r)
			return
		}
		if !assert.NoError(t, r.ParseMultipartForm(1<<20)) {
			http.Error(w, "bad form", http.StatusBadRequest)
			return
		}
		handle(w, r)
	}))
	t.Cleanup(server.Close)
	return WithBaseURL(t.Context(), server.URL)
}

func TestUploadDocument(t *testing.T) {
	category := uu.IDMust("c2b6e1c3-6b0a-4c4f-9d7e-0a7c5b5e2f11")
	createdID := uu.IDMust("0f4a7b2e-3d61-4f7a-8a9c-5e2d1b6c7a80")
	document := fs.NewMemFile("doc.pdf", []byte("%PDF-1.4"))

	t.Run("success", func(t *testing.T) {
		ctx := uploadServer(t, func(w http.ResponseWriter, r *http.Request) {
			assert.Equal(t, "Bearer key", r.Header.Get("Authorization"))
			assert.Equal(t, category.String(), r.FormValue("documentCategory"))
			assert.Equal(t, []string{"a", "b"}, r.MultipartForm.Value["tag"])
			assert.Len(t, r.MultipartForm.File["document"], 1)
			assert.Len(t, r.MultipartForm.File["invoice"], 1)
			io.WriteString(w, createdID.String())
		})
		invoice := fs.NewMemFile("invoice.json", []byte(`{}`))

		id, err := UploadDocument(ctx, "key", category, document, invoice, "a", "b")
		require.NoError(t, err)
		assert.Equal(t, createdID, id)
	})

	// fs.InvalidFile is the empty path that callers
	// use for "no invoice", just like a nil FileReader.
	for name, invoice := range map[string]fs.FileReader{
		"nil invoice":         nil,
		"InvalidFile invoice": fs.InvalidFile,
	} {
		t.Run(name, func(t *testing.T) {
			ctx := uploadServer(t, func(w http.ResponseWriter, r *http.Request) {
				assert.Empty(t, r.MultipartForm.File["invoice"])
				io.WriteString(w, createdID.String())
			})

			id, err := UploadDocument(ctx, "key", category, document, invoice)
			require.NoError(t, err)
			assert.Equal(t, createdID, id)
		})
	}

	t.Run("duplicate returns StatusError with server message", func(t *testing.T) {
		ctx := uploadServer(t, func(w http.ResponseWriter, r *http.Request) {
			http.Error(w, "document already exists", http.StatusConflict)
		})

		_, err := UploadDocument(ctx, "key", category, document, nil)
		var statusErr *StatusError
		require.True(t, errors.As(err, &statusErr), "error %v is not a *StatusError", err)
		assert.Equal(t, http.StatusConflict, statusErr.StatusCode)
		assert.Equal(t, "document already exists", statusErr.Message)
		assert.EqualError(t, err, "409 Conflict: document already exists")
	})
}

func TestStatusError_Error(t *testing.T) {
	err := &StatusError{StatusCode: http.StatusInternalServerError, Status: "500 Internal Server Error"}
	assert.EqualError(t, err, "500 Internal Server Error")
}
