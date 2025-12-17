package utils

import (
	"fmt"
	"slices"

	"github.com/google/uuid"
)

func IsValidImageExt(ext string) bool {
	validExts := []string{".jpg", ".jpeg", ".png", ".gif", ".webp"}
	return slices.Contains(validExts, ext)
}

func GenerateImageName(ext string) string {
	return fmt.Sprintf("%s%s", uuid.New().String(), ext)
}
