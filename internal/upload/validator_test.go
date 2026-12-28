package upload

import (
	"bytes"
	"image"
	"image/color"
	"image/jpeg"
	"testing"
)

func createJPEG(t *testing.T, width, height int) *bytes.Reader {
	t.Helper()

	img := image.NewRGBA(image.Rect(0, 0, width, height))
	img.Set(0, 0, color.White)

	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, img, nil); err != nil {
		t.Fatal(err)
	}

	return bytes.NewReader(buf.Bytes())
}

func TestValidateAcceptsJPEG(t *testing.T) {
	file := createJPEG(t, 100, 100)

	key, contentType, v, err := Validate(file)

	if err != nil {
		t.Fatal(err)
	}

	if !v.Valid() {
		t.Fatalf("expected valid image, got %v", v.Errors)
	}

	if contentType != "image/jpeg" {
		t.Fatalf("expected image/jpeg, got %s", contentType)
	}

	if len(key) == 0 {
		t.Fatal("expected generated filename")
	}
}

func TestValidateRejectsTextFile(t *testing.T) {
	file := bytes.NewReader([]byte("This is not an image"))

	_, _, v, err := Validate(file)

	if err != nil {
		t.Fatal(err)
	}

	if v.Valid() {
		t.Fatal("expected text file to be rejected")
	}
}

func TestValidateRejectsInvalidJPEG(t *testing.T) {
	file := bytes.NewReader([]byte{
		0xff, 0xd8, 0xff, 0x00, 0x01,
	})

	_, _, v, err := Validate(file)

	if err != nil {
		t.Fatal(err)
	}

	if v.Valid() {
		t.Fatal("expected invalid JPEG to be rejected")
	}
}

func TestValidateRejectsLargeImage(t *testing.T) {
	file := createJPEG(t, 4001, 100)

	_, _, v, err := Validate(file)

	if err != nil {
		t.Fatal(err)
	}

	if v.Valid() {
		t.Fatal("expected oversized image to be rejected")
	}
}
