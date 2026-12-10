package ocr

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

func (InventoryService) ReadInventoryJSON(filePath string) (string, error) {
	p := strings.TrimSpace(strings.Trim(filePath, `"`))
	if p == "" {
		return "", fmt.Errorf("请先填写本地库存 JSON 文件路径")
	}
	if !strings.EqualFold(filepath.Ext(p), ".json") {
		return "", fmt.Errorf("仅支持读取 .json 文件")
	}
	info, err := os.Stat(p)
	if err != nil {
		return "", fmt.Errorf("无法访问文件: %w", err)
	}
	if info.IsDir() {
		return "", fmt.Errorf("路径是文件夹，请指定具体的 .json 文件")
	}
	if info.Size() > 16*1024*1024 {
		return "", fmt.Errorf("JSON 文件过大（超过 16 MB）")
	}
	raw, err := os.ReadFile(p)
	if err != nil {
		return "", fmt.Errorf("读取文件失败: %w", err)
	}
	return string(raw), nil
}
