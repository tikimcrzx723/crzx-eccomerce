package services

import (
	"fmt"
	"mime/multipart"
	"path/filepath"
	"strings"

	"github.com/tikimcrzx723/crzx-eccomerce/internal/interfaces"
	"github.com/tikimcrzx723/crzx-eccomerce/internal/utils"
)

type UploadService struct {
	provider interfaces.UploadProvider
}

// NewUploadService creates the upload service type
func NewUploadService(provider interfaces.UploadProvider) *UploadService {
	return &UploadService{provider: provider}
}

func (s *UploadService) UploadProductImage(productID uint, file *multipart.FileHeader) (string, error) {
	ext := strings.ToLower(filepath.Ext(file.Filename))
	if !utils.IsValidImageExt(ext) {
		return "", fmt.Errorf("invalid file type: %s", ext)
	}

	path := fmt.Sprintf("products/%d", productID)
	return s.provider.UploadFile(file, path)
}
