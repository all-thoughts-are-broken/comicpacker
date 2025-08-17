package utils

import "strings"

// IsImageFile 检查文件扩展名是否为图片
func IsImageFile(ext string) bool {
	ext = strings.ToLower(ext)
	switch ext {
	case ".jpg", ".jpeg":
		return true
	default:
		return false
	}
}
