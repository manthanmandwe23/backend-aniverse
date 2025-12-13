package utils

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/cloudinary/cloudinary-go/v2"
	"github.com/cloudinary/cloudinary-go/v2/api/uploader"
)

var Cloud *cloudinary.Cloudinary

func InitCloudinary() error {
	cloudName := os.Getenv("CLOUDINARY_CLOUD_NAME11")
	apiKey := os.Getenv("CLOUDINARY_API_KEY")
	apiSecret := os.Getenv("CLOUDINARY_API_SECRET")

	if cloudName == "" || apiKey == "" || apiSecret == "" {
		return fmt.Errorf("missing cloudinary credentials")
	}

	cld, err := cloudinary.NewFromParams(cloudName, apiKey, apiSecret)
	if err != nil {
		return err
	}

	Cloud = cld
	return nil
}

func UploadToCloudinary(filePath string) (string, error) {
	ctx := context.Background()

	uploadResult, err := Cloud.Upload.Upload(ctx, filePath, uploader.UploadParams{
		Folder: "anime-community",
	})
	if err != nil {
		return "", err
	}

	return uploadResult.SecureURL, nil
}

func PublicID(url string) string {
	// Example:
	// https://res.cloudinary.com/<cloud>/image/upload/v123/anime-community/sliders/abc123.png

	parts := strings.Split(url, "/upload/")
	if len(parts) < 2 {
		return ""
	}

	path := parts[1] // v123/anime-community/sliders/abc123.png

	// Remove version (v123/)
	if strings.HasPrefix(path, "v") {
		pathParts := strings.SplitN(path, "/", 2)
		if len(pathParts) == 2 {
			path = pathParts[1] // anime-community/sliders/abc123.png
		}
	}

	// Remove file extension (.png, .jpg, etc.)
	path = strings.TrimSuffix(path, filepath.Ext(path))

	return path
}
