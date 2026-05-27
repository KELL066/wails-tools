package handler

import (
	"context"
	"encoding/base64"
	"fmt"
	"os"
	"strings"
	"wails/logic"

	"github.com/wailsapp/wails/v2/pkg/runtime"
)

type Picture struct {
	ctx context.Context
}

func NewPicture() *Picture {
	return &Picture{}
}

// OnStartup stores the Wails runtime context, called from main.go.
func (a *Picture) OnStartup(ctx context.Context) {
	a.ctx = ctx
}

// ConvertToJPG converts a base64-encoded image to JPEG format.
func (a *Picture) ConvertToJPG(base64Image string, quality int) (string, error) {
	return logic.ConvertToJPG(base64Image, quality)
}

// ConvertToPNG converts a base64-encoded image to PNG format.
func (a *Picture) ConvertToPNG(base64Image string) (string, error) {
	return logic.ConvertToPNG(base64Image)
}

// ConvertToGIF converts a base64-encoded image to GIF format.
func (a *Picture) ConvertToGIF(base64Image string) (string, error) {
	return logic.ConvertToGIF(base64Image)
}

// ConvertToICO converts a base64-encoded image to ICO format.
func (a *Picture) ConvertToICO(base64Image string, size int) (string, error) {
	return logic.ConvertToICO(base64Image, size)
}

// ConvertToBMP converts a base64-encoded image to BMP format.
func (a *Picture) ConvertToBMP(base64Image string) (string, error) {
	return logic.ConvertToBMP(base64Image)
}

// ConvertToSVG converts a base64-encoded image to SVG format.
func (a *Picture) ConvertToSVG(base64Image string) (string, error) {
	return logic.ConvertToSVG(base64Image)
}

// ConvertToWebP converts a base64-encoded image to WebP format.
func (a *Picture) ConvertToWebP(base64Image string, quality int) (string, error) {
	return logic.ConvertToWebP(base64Image, quality)
}

// CropImage crops a base64-encoded image to the specified rectangle.
func (a *Picture) CropImage(base64Image string, x int, y int, width int, height int) (string, error) {
	return logic.CropImage(base64Image, x, y, width, height)
}

// ImageToBase64 extracts the raw base64 string from a data URL.
func (a *Picture) ImageToBase64(base64Image string) (string, error) {
	return logic.ImageToBase64(base64Image)
}

// Base64ToImage validates a base64 string and returns a standardized data URL.
func (a *Picture) Base64ToImage(base64String string) (string, error) {
	return logic.Base64ToImage(base64String)
}

// CompressToSize compresses an image to approximately the target size in KB.
func (a *Picture) CompressToSize(base64Image string, targetKB int) (string, error) {
	return logic.CompressToSize(base64Image, targetKB)
}

// 导出图片到本地文件
func (a *Picture) ExportImage(base64Image string, filename string) error {
	filePath, err := runtime.SaveFileDialog(a.ctx, runtime.SaveDialogOptions{
		Title:           "保存图片",
		DefaultFilename: filename,
	})
	if err != nil {
		return fmt.Errorf("保存对话框失败: %w", err)
	}
	if filePath == "" {
		return nil // user cancelled
	}

	data := base64Image
	if idx := strings.Index(base64Image, "base64,"); idx != -1 {
		data = base64Image[idx+7:]
	}

	imgBytes, err := base64.StdEncoding.DecodeString(data)
	if err != nil {
		return fmt.Errorf("base64解码失败: %w", err)
	}

	if err := os.WriteFile(filePath, imgBytes, 0644); err != nil {
		return fmt.Errorf("写入文件失败: %w", err)
	}

	return nil
}
