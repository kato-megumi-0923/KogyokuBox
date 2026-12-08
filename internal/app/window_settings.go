package app

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"path/filepath"

	"github.com/egoist/mygo"
)

// WindowSettings 只放窗口本身的开关。页面偏好继续走 localStorage，
// 窗口状态放这里——启动时 NewWindow 就要用到，等页面加载完再设会先被别人压住。
type WindowSettings struct{}

type windowStateConfig struct {
	AlwaysOnTop bool `json:"alwaysOnTop"`
}

func windowStateFile() (string, error) {
	return appDataFile("window.json")
}

// readAlwaysOnTop 在创建窗口之前读一次，让首帧就是钉住的状态。
func readAlwaysOnTop() bool {
	raw, err := readAppData("window.json")
	if err != nil {
		return false
	}
	var config windowStateConfig
	if json.Unmarshal(raw, &config) != nil {
		return false
	}
	return config.AlwaysOnTop
}

func writeAlwaysOnTop(on bool) error {
	file, err := windowStateFile()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(file), 0700); err != nil {
		return err
	}
	payload, err := json.Marshal(windowStateConfig{AlwaysOnTop: on})
	if err != nil {
		return err
	}
	tmp := file + ".tmp"
	if err := os.WriteFile(tmp, payload, 0600); err != nil {
		return err
	}
	return os.Rename(tmp, file)
}

// SetPinned 切换窗口置顶并记住选择，返回窗口的实际状态。
// 落盘失败只记日志：窗口已经切过去了，此时返回 error 会让前端把按钮复位，
// 反而造成「已经置顶但显示未置顶」的谎报。
func (WindowSettings) SetPinned(ctx context.Context, on bool) (bool, error) {
	window := mygo.CallerWindow(ctx)
	if window == nil {
		return false, fmt.Errorf("无法找到当前窗口")
	}
	window.SetAlwaysOnTop(on)
	pinned := window.IsAlwaysOnTop()
	if err := writeAlwaysOnTop(pinned); err != nil {
		log.Printf("无法保存置顶状态：%v", err)
	}
	return pinned, nil
}
