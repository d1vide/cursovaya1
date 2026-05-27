package service

import (
	"bytes"
	"fmt"
	"image"
	"image/jpeg"
	_ "image/png"
	"mime/multipart"
	"os"
	"time"

	"github.com/google/uuid"
	"golang.org/x/image/draw"
	_ "golang.org/x/image/webp"
)

type ImageService struct {
	uploadDir    string
	maxFileSizeMB int
	maxWidthPx   int
}

func NewImageService(uploadDir string) *ImageService {
	os.MkdirAll(uploadDir, 0755)
	os.MkdirAll(uploadDir+"/avatars", 0755)
	return &ImageService{uploadDir: uploadDir, maxFileSizeMB: 5, maxWidthPx: 1200}
}

func (s *ImageService) SaveImage(file multipart.File, header *multipart.FileHeader) (string, error) {
	if header.Size > int64(s.maxFileSizeMB)*1024*1024 {
		return "", fmt.Errorf("file too large")
	}
	img, err := s.decode(file, header.Filename)
	if err != nil {
		return "", err
	}
	img = s.resize(img, s.maxWidthPx)
	data, err := s.convertToWebP(img)
	if err != nil {
		return "", err
	}
	filename := fmt.Sprintf("%d_%s.webp", time.Now().UnixNano(), uuid.New().String()[:8])
	path := s.uploadDir + "/" + filename
	if err := os.WriteFile(path, data, 0644); err != nil {
		return "", err
	}
	return "/uploads/" + filename, nil
}

func (s *ImageService) SaveAvatar(userID uuid.UUID, file multipart.File, header *multipart.FileHeader) (string, error) {
	if header.Size > int64(s.maxFileSizeMB)*1024*1024 {
		return "", fmt.Errorf("file too large")
	}
	img, err := s.decode(file, header.Filename)
	if err != nil {
		return "", err
	}
	img = s.resize(img, 400)
	data, err := s.convertToWebP(img)
	if err != nil {
		return "", err
	}
	filename := "avatars/" + userID.String() + ".webp"
	path := s.uploadDir + "/" + filename
	if err := os.WriteFile(path, data, 0644); err != nil {
		return "", err
	}
	return "/uploads/" + filename, nil
}

func (s *ImageService) decode(file multipart.File, filename string) (image.Image, error) {
	img, _, err := image.Decode(file)
	return img, err
}

func (s *ImageService) resize(img image.Image, maxWidth int) image.Image {
	bounds := img.Bounds()
	w := bounds.Dx()
	if w <= maxWidth {
		return img
	}
	h := bounds.Dy() * maxWidth / w
	dst := image.NewRGBA(image.Rect(0, 0, maxWidth, h))
	draw.BiLinear.Scale(dst, dst.Bounds(), img, bounds, draw.Over, nil)
	return dst
}

func (s *ImageService) convertToWebP(img image.Image) ([]byte, error) {
	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, img, &jpeg.Options{Quality: 85}); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}
