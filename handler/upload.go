package handler

import (
	"bytes"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"io"
	"mime"
	"net/http"
	"os"
	"path/filepath"
)

const (
	MaxImageSize = 20 << 20

	UploadsDir = "uploads"

	uploadsURLPrefix = "/uploads/"
)

var allowedMIMETypes = map[string]string{
	"image/jpeg": ".jpg",
	"image/png":  ".png",
	"image/gif":  ".gif",
}

var ErrImageTooLarge = fmt.Errorf("Image too large (max 20MB)")

var ErrUnsupportedImageType = fmt.Errorf("Unsupported image type (allowed: JPEG, PNG, GIF)")

func generateUUID() (string, error) {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}

func SaveUploadedImage(r io.Reader) (urlPath string, err error) {
	if r == nil {
		return "", nil
	}

	peeked := make([]byte, 512)
	n, err := io.ReadFull(r, peeked)
	if err != nil && err != io.ErrUnexpectedEOF {
		return "", fmt.Errorf("failed to read image header: %w", err)
	}
	peeked = peeked[:n]

	if n == 0 {
		return "", nil
	}

	rawMIME := http.DetectContentType(peeked)
	mimeType, _, _ := mime.ParseMediaType(rawMIME)

	ext, ok := allowedMIMETypes[mimeType]
	if !ok {
		return "", ErrUnsupportedImageType
	}

	fullReader := io.MultiReader(bytes.NewReader(peeked), r)
	limited := io.LimitReader(fullReader, MaxImageSize+1)
	data, err := io.ReadAll(limited)
	if err != nil {
		return "", fmt.Errorf("failed to read image data: %w", err)
	}
	if int64(len(data)) > MaxImageSize {
		return "", ErrImageTooLarge
	}

	if err = os.MkdirAll(UploadsDir, 0o755); err != nil {
		return "", fmt.Errorf("failed to create uploads directory: %w", err)
	}

	uid, err := generateUUID()
	if err != nil {
		return "", fmt.Errorf("failed to generate unique filename: %w", err)
	}
	filename := uid + ext
	diskPath := filepath.Join(UploadsDir, filename)

	if err = os.WriteFile(diskPath, data, 0o644); err != nil {
		return "", fmt.Errorf("failed to save image to disk: %w", err)
	}

	return uploadsURLPrefix + filename, nil
}