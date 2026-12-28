package upload

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"image"
	_ "image/jpeg"
	_ "image/png"
	"io"
	"net/http"

	_ "golang.org/x/image/webp"

	"github.com/sofoniyas718z/Module-4/internal/validator"
)

var allowed = map[string]string{
	"image/jpeg": ".jpg",
	"image/png":  ".png",
	"image/webp": ".webp",
}

func Validate(file io.ReadSeeker) (string, string, *validator.Validator, error) {
	v := &validator.Validator{}

	buf := make([]byte, 512)
	n, err := file.Read(buf)
	if err != nil && !errors.Is(err, io.EOF) {
		return "", "", v, err
	}

	actualType := http.DetectContentType(buf[:n])

	if _, err := file.Seek(0, io.SeekStart); err != nil {
		return "", "", v, err
	}

	ext, ok := allowed[actualType]
	if !ok {
		v.AddError("image", "must be a JPEG, PNG or WebP")
		return "", "", v, nil
	}

	config, format, err := image.DecodeConfig(file)
	if err != nil {
		v.AddError("image", "must be a valid image")
		return "", actualType, v, nil
	}

	if _, err := file.Seek(0, io.SeekStart); err != nil {
		return "", "", v, err
	}

	expectedFormat := map[string]string{
		"image/jpeg": "jpeg",
		"image/png":  "png",
		"image/webp": "webp",
	}

	if format != expectedFormat[actualType] {
		v.AddError("image", "image content does not match its detected type")
		return "", actualType, v, nil
	}

	if config.Width > 4000 || config.Height > 4000 {
		v.AddError("image", "dimensions must not exceed 4000 by 4000 pixels")
		return "", actualType, v, nil
	}

	randomBytes := make([]byte, 16)
	if _, err := rand.Read(randomBytes); err != nil {
		return "", "", v, err
	}

	key := hex.EncodeToString(randomBytes) + ext

	return key, actualType, v, nil
}
