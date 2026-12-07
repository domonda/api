package domonda

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"

	"unger.software/go-fs"

	"github.com/domonda/go-types/uu"
)

// UploadDocument uploads a document file (PDF, PNG, JPEG, or TIFF) to create a new document in Domonda.
// The document will be processed synchronously (creating/fixing PDF, rendering page images).
// Invoice data extraction happens asynchronously by default.
//
// Arguments:
//   - ctx:              Context for the HTTP request (for cancellation and timeouts)
//   - apiKey:           API key (bearer token) for authentication
//   - documentCategory: UUID of the document category (query via GraphQL allDocumentCategories)
//   - documentFile:     Document file to upload (PDF, PNG, JPEG, or TIFF format)
//   - invoiceFile:      Optional JSON file with structured invoice data,
//     nil or fs.InvalidFile (the empty path) for none
//   - tags:             Optional tags to attach to the document
//
// The file arguments are fs.FileReader values of the package unger.software/go-fs
// (not of its predecessor github.com/ungerik/go-fs).
//
// Returns:
//   - documentID: UUID of the created document
//   - err:        Error if upload fails; a response status other than 200
//     returns a *StatusError (StatusCode 409 for duplicates)
//
// The function uses a multipart form POST request to https://domonda.app/api/public/upload
//
// Note: Basic document processing may take up to 5 seconds per page.
// For synchronous invoice extraction, use the REST API directly with waitForExtraction=true.
func UploadDocument(ctx context.Context, apiKey string, documentCategory uu.ID, documentFile, invoiceFile fs.FileReader, tags ...string) (documentID uu.ID, err error) {
	body := bytes.NewBuffer(nil)
	form := multipart.NewWriter(body)

	err = form.WriteField("documentCategory", documentCategory.String())
	if err != nil {
		return uu.IDNil, err
	}

	for _, tag := range tags {
		err = form.WriteField("tag", tag)
		if err != nil {
			return uu.IDNil, err
		}
	}

	documentWriter, err := form.CreateFormFile("document", documentFile.Name())
	if err != nil {
		return uu.IDNil, err
	}
	_, err = documentFile.WriteTo(documentWriter)
	if err != nil {
		return uu.IDNil, err
	}

	if invoiceFile != nil && invoiceFile != fs.InvalidFile {
		invoiceWriter, err := form.CreateFormFile("invoice", invoiceFile.Name())
		if err != nil {
			return uu.IDNil, err
		}
		_, err = invoiceFile.WriteTo(invoiceWriter)
		if err != nil {
			return uu.IDNil, err
		}
	}

	err = form.Close()
	if err != nil {
		return uu.IDNil, err
	}

	request, err := http.NewRequestWithContext(ctx, "POST", baseURLFromCtx(ctx)+"/upload", body)
	if err != nil {
		return uu.IDNil, err
	}
	request.Header.Add("Content-Type", form.FormDataContentType())
	request.Header.Add("Authorization", "Bearer "+apiKey)

	response, err := http.DefaultClient.Do(request)
	if err != nil {
		return uu.IDNil, err
	}
	defer response.Body.Close()

	responseBody, err := io.ReadAll(response.Body)
	if err != nil {
		return uu.IDNil, err
	}

	if response.StatusCode != http.StatusOK {
		return uu.IDNil, &StatusError{
			StatusCode: response.StatusCode,
			Status:     response.Status,
			Message:    string(bytes.TrimSpace(responseBody)),
		}
	}

	return uu.IDFromBytes(responseBody)
}

// StatusError is returned by UploadDocument when the server
// responds with a status code other than 200.
// Use errors.As to check for a StatusCode like 409 for a duplicate document.
type StatusError struct {
	// StatusCode is the HTTP response status code, like 409.
	StatusCode int
	// Status is the HTTP response status, like "409 Conflict".
	Status string
	// Message is the response body with the error message of the server.
	Message string
}

func (e *StatusError) Error() string {
	if e.Message == "" {
		return e.Status
	}
	return fmt.Sprintf("%s: %s", e.Status, e.Message)
}
