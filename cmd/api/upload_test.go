package main

import (
	"bytes"
	"context"
	"image"
	"image/color"
	"image/jpeg"
	"io"
	"log/slog"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/sofoniyas718z/Module-4/internal/menu"
	"github.com/sofoniyas718z/Module-4/internal/storage"
)

func newUploadTestApp(t *testing.T) *application {
	t.Helper()

	dishStore := menu.NewMemoryStore()

	return &application{
		logger:         slog.New(slog.NewTextHandler(io.Discard, nil)),
		dishes:         dishStore,
		dishImages:     dishStore,
		files:          storage.NewLocal(t.TempDir()),
		maxUploadBytes: 5 << 20,
	}
}

func createUploadJPEG(t *testing.T) []byte {
	t.Helper()

	img := image.NewRGBA(image.Rect(0, 0, 100, 100))
	img.Set(0, 0, color.White)

	var buf bytes.Buffer

	if err := jpeg.Encode(&buf, img, nil); err != nil {
		t.Fatal(err)
	}

	return buf.Bytes()
}

func createUploadRequest(t *testing.T, content []byte, filename string) *http.Request {
	t.Helper()

	var body bytes.Buffer
	writer := multipart.NewWriter(&body)

	part, err := writer.CreateFormFile("image", filename)
	if err != nil {
		t.Fatal(err)
	}

	if _, err := part.Write(content); err != nil {
		t.Fatal(err)
	}

	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}

	req := httptest.NewRequest(http.MethodPost, "/v1/dishes/d1/image", &body)
	req.SetPathValue("id", "d1")
	req.Header.Set("Content-Type", writer.FormDataContentType())

	ctx := context.WithValue(req.Context(), userIDKey, "user-3")

	return req.WithContext(ctx)
}

func TestUploadDishImage(t *testing.T) {
	tests := []struct {
		name           string
		content        []byte
		filename       string
		userID         string
		expectedStatus int
	}{
		{
			name:           "valid JPEG",
			content:        createUploadJPEG(t),
			filename:       "dish.jpg",
			userID:         "user-3",
			expectedStatus: http.StatusOK,
		},
		{
			name:           "text disguised as image",
			content:        []byte("this is not an image"),
			filename:       "dish.jpg",
			userID:         "user-3",
			expectedStatus: http.StatusUnprocessableEntity,
		},
		{
			name:           "file exceeds maximum size",
			content:        bytes.Repeat([]byte("a"), (5<<20)+1),
			filename:       "large.jpg",
			userID:         "user-3",
			expectedStatus: http.StatusRequestEntityTooLarge,
		},
		{
			name:           "different restaurant",
			content:        createUploadJPEG(t),
			filename:       "dish.jpg",
			userID:         "user-4",
			expectedStatus: http.StatusNotFound,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			app := newUploadTestApp(t)
			req := createUploadRequest(t, tt.content, tt.filename)

			ctx := context.WithValue(req.Context(), userIDKey, tt.userID)
			req = req.WithContext(ctx)

			rr := httptest.NewRecorder()

			app.uploadDishImage(rr, req)

			if rr.Code != tt.expectedStatus {
				t.Fatalf("expected status %d, got %d: %s",
					tt.expectedStatus, rr.Code, rr.Body.String())
			}
		})
	}
}
func TestShowDishImage(t *testing.T) {
	app := newUploadTestApp(t)
	content := createUploadJPEG(t)

	uploadReq := createUploadRequest(t, content, "dish.jpg")
	uploadRR := httptest.NewRecorder()

	app.uploadDishImage(uploadRR, uploadReq)

	if uploadRR.Code != http.StatusOK {
		t.Fatalf("upload failed: expected 200, got %d: %s",
			uploadRR.Code, uploadRR.Body.String())
	}

	req := httptest.NewRequest(http.MethodGet, "/v1/dishes/d1/image", nil)
	req.SetPathValue("id", "d1")

	rr := httptest.NewRecorder()

	app.showDishImage(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", rr.Code)
	}

	if got := rr.Header().Get("Content-Type"); got != "image/jpeg" {
		t.Errorf("expected image/jpeg, got %s", got)
	}

	if got := rr.Header().Get("X-Content-Type-Options"); got != "nosniff" {
		t.Errorf("expected nosniff, got %s", got)
	}

	if !bytes.Equal(rr.Body.Bytes(), content) {
		t.Error("returned image does not match uploaded image")
	}
}

func TestShowDishImageNotFound(t *testing.T) {
	app := newUploadTestApp(t)

	req := httptest.NewRequest(http.MethodGet, "/v1/dishes/d1/image", nil)
	req.SetPathValue("id", "d1")

	rr := httptest.NewRecorder()

	app.showDishImage(rr, req)

	if rr.Code != http.StatusNotFound {
		t.Fatalf("expected status 404, got %d", rr.Code)
	}
}
