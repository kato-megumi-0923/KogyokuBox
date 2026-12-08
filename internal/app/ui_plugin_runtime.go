package app

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// 插件运行时信息：来自包内 runtime\status.json、logs 与采集桥配置，
// 用来在设置页把“现在到底跑没跑起来”讲清楚。

type petModRuntime struct {
	State   string `json:"state"`
	Message string `json:"message"`
}

type petRuntimeFile struct {
	Runtime string `json:"runtime"`
	PID     int    `json:"pid"`
	Mods    []struct {
		ID      string `json:"id"`
		State   string `json:"state"`
		Message string `json:"message"`
	} `json:"mods"`
}

type petPluginRuntime struct {
	Active    bool   // status.json 是否在（宿主写过）
	State     string // ready / failed / 空
	PID       int
	Mods      map[string]petModRuntime
	UpdatedAt time.Time
	LogName   string
	LogAt     time.Time
	GameLive  bool // status.json 十秒内更新过，视为游戏仍在跑
}

func readPetPluginRuntime(digest string) petPluginRuntime {
	info := petPluginRuntime{Mods: map[string]petModRuntime{}}
	dir, err := petPluginPackageDir(configRoot(), digest)
	if err != nil {
		return info
	}
	runtimeDir := filepath.Join(dir, "runtime")
	if raw, err := os.ReadFile(filepath.Join(runtimeDir, "status.json")); err == nil && len(raw) < 64<<10 {
		var file petRuntimeFile
		if json.Unmarshal(raw, &file) == nil {
			info.Active = true
			info.State = file.Runtime
			info.PID = file.PID
			for _, mod := range file.Mods {
				info.Mods[mod.ID] = petModRuntime{State: mod.State, Message: mod.Message}
			}
			if stat, err := os.Stat(filepath.Join(runtimeDir, "status.json")); err == nil {
				info.UpdatedAt = stat.ModTime()
				info.GameLive = time.Since(stat.ModTime()) < 10*time.Second
			}
		}
	}
	if entries, err := os.ReadDir(filepath.Join(runtimeDir, "logs")); err == nil {
		for _, entry := range entries {
			if entry.IsDir() {
				continue
			}
			if stat, err := entry.Info(); err == nil && stat.ModTime().After(info.LogAt) {
				info.LogName, info.LogAt = entry.Name(), stat.ModTime()
			}
		}
	}
	return info
}

// modStateLabel 把宿主上报的状态翻成中文；没有上报过时按开关状态兜底。
func modStateLabel(state string, enabled bool) string {
	switch state {
	case "active", "running":
		return "运行中"
	case "starting":
		return "启动中"
	case "disabled":
		return "已停用"
	case "failed":
		return "失败"
	case "blocked":
		return "依赖缺失"
	case "stop_failed":
		return "停止失败"
	case "retrying":
		return "重试中"
	}
	if enabled {
		return "等待游戏"
	}
	return "已停用"
}

// petModField 对应模组 config.ui.json 里的一个配置项。
type petModField struct {
	Key     string  `json:"key"`
	Type    string  `json:"type"`
	Label   string  `json:"label"`
	Desc    string  `json:"description"`
	Default any     `json:"default"`
	Min     float64 `json:"min"`
	Max     float64 `json:"max"`
	Step    float64 `json:"step"`
	Unit    string
}

type petModConfig struct {
	Title  string        `json:"title"`
	Desc   string        `json:"description"`
	Fields []petModField `json:"fields"`
	Values map[string]string
}

func readPetModConfig(digest, id string) (petModConfig, bool) {
	dir, err := petPluginPackageDir(configRoot(), digest)
	if err != nil {
		return petModConfig{}, false
	}
	modDir := filepath.Join(dir, "runtime", "mods", id)
	raw, err := os.ReadFile(filepath.Join(modDir, "config.ui.json"))
	if err != nil || len(raw) > 64<<10 {
		return petModConfig{}, false
	}
	var cfg petModConfig
	if json.Unmarshal(raw, &cfg) != nil || len(cfg.Fields) == 0 {
		return petModConfig{}, false
	}
	cfg.Values = readModOptions(filepath.Join(dir, "runtime", "config", id+".ini"))
	return cfg, true
}

// readModOptions 读取 [options] 段；宿主用 GetPrivateProfileString 读的就是这里。
func readModOptions(path string) map[string]string {
	values := map[string]string{}
	raw, err := os.ReadFile(path)
	if err != nil {
		return values
	}
	for _, line := range strings.Split(string(raw), "\n") {
		line = strings.TrimSpace(strings.TrimPrefix(line, "\ufeff"))
		if line == "" || strings.HasPrefix(line, "[") || strings.HasPrefix(line, ";") || strings.HasPrefix(line, "#") {
			continue
		}
		key, value, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		values[strings.TrimSpace(key)] = strings.TrimSpace(value)
	}
	return values
}

// writeModOption 改写某个键；模组每个采样周期都会读一次配置，所以改完即生效。
func writeModOption(digest, id, key, value string) error {
	dir, err := petPluginPackageDir(configRoot(), digest)
	if err != nil {
		return err
	}
	optionsDir := filepath.Join(dir, "runtime", "config")
	if err := os.MkdirAll(optionsDir, 0700); err != nil {
		return err
	}
	path := filepath.Join(optionsDir, id+".ini")
	values := readModOptions(path)
	values[key] = value
	var b strings.Builder
	b.WriteString("[options]\r\n")
	keys := make([]string, 0, len(values))
	for k := range values {
		keys = append(keys, k)
	}
	sortStrings(keys)
	for _, k := range keys {
		b.WriteString(k + "=" + values[k] + "\r\n")
	}
	return os.WriteFile(path, []byte(b.String()), 0600)
}

func sortStrings(list []string) {
	for i := 1; i < len(list); i++ {
		for j := i; j > 0 && list[j] < list[j-1]; j-- {
			list[j], list[j-1] = list[j-1], list[j]
		}
	}
}

// pluginRuntimeInfo 缓存运行时状态一秒，避免每帧读 status.json。
func (a *nativeApp) pluginRuntimeInfo(digest string) petPluginRuntime {
	if a.pluginRuntimeDigest == digest && time.Since(a.pluginRuntimeAt) < time.Second {
		return a.pluginRuntime
	}
	a.pluginRuntime = readPetPluginRuntime(digest)
	a.pluginRuntimeDigest = digest
	a.pluginRuntimeAt = time.Now()
	return a.pluginRuntime
}

func (a *nativeApp) pluginModRows(digest string) {
	mods := a.loadPetPluginMods(digest)
	info := a.pluginRuntimeInfo(digest)
	if len(mods) == 0 {
		a.settingsRow(false, func() {
			ui.Text("这个包里没有可单独启停的模组").Style(s.FontSize(12.5), s.TextColor(a.pal.muted))
		})
		return
	}
	for _, mod := range mods {
		item := mod
		rt := info.Mods[item.ID]
		a.settingsRow(false, func() {
			ui.Text(item.Name).Style(s.FontSize(13), s.TextColor(a.pal.ink), s.Padding(4, 0))
			if item.Version != "" {
				ui.Text(item.Version).Style(s.FontSize(11.5), s.TextColor(a.pal.muted))
			}
			badge, color := modStateLabel(rt.State, item.Enabled), a.pal.muted
			if rt.State == "failed" || rt.State == "stop_failed" {
				color = s.Hex("#c0492f")
			}
			ui.Text(badge).Style(s.FontSize(11.5), s.TextColor(color))
			ui.Box().Style(s.Grow(1))
			a.optSwitchAction(item.Enabled, func(on bool) {
				a.setPetPluginModEnabled(digest, item.ID, on)
			})
		})
		if item.Desc != "" {
			a.settingsRow(false, func() {
				ui.Text(item.Desc).Style(s.FontSize(11.5), s.TextColor(a.pal.muted), s.Width(s.Fill), s.Padding(4, 14))
			})
		}
		cfg, ok := readPetModConfig(digest, item.ID)
		if !ok {
			continue
		}
		a.settingsRow(false, func() {
			ui.Text("配置").Style(s.FontSize(12), s.TextColor(a.pal.muted), s.Padding(4, 14))
		})
		for _, field := range cfg.Fields {
			a.pluginConfigRow(digest, item.ID, field, cfg.Values)
		}
	}
}

// pluginConfigRow 把 config.ui.json 的项渲染成可改的控件，写入 [options] 段。
func (a *nativeApp) pluginConfigRow(digest, modID string, field petModField, values map[string]string) {
	raw := values[field.Key]
	a.settingsRow(false, func() {
		ui.Text(field.Label).Style(s.FontSize(12.5), s.TextColor(a.pal.ink), s.Padding(4, 14))
		ui.Box().Style(s.Grow(1))
		switch field.Type {
		case "integer":
			presets := petModFieldPresets(field.Key)
			if len(presets) == 0 {
				value := raw
				if value == "" {
					value = strconv.FormatFloat(field.DefaultNumber(), 'f', -1, 64)
				}
				ui.Text(value).Style(s.FontSize(12), s.TextColor(a.pal.muted))
				return
			}
			current := petModFieldValue(raw, field.DefaultNumber())
			labels := make([]string, len(presets))
			selected := 0
			for i, preset := range presets {
				labels[i] = petModFieldPresetLabel(field.Key, preset)
				if float64(preset) == current {
					selected = i
				}
			}
			a.optSegmentedAction(labels, selected, func(index int) {
				if index < 0 || index >= len(presets) {
					return
				}
				if err := writeModOption(digest, modID, field.Key, strconv.Itoa(presets[index])); err != nil {
					a.petPluginMessage = "写入模组配置失败：" + err.Error()
				}
				a.invalidate()
			})
		case "checkbox":
			on := raw == "1" || raw == "true"
			a.optSwitchAction(on, func(value bool) {
				text := "0"
				if value {
					text = "1"
				}
				if err := writeModOption(digest, modID, field.Key, text); err != nil {
					a.petPluginMessage = "写入模组配置失败：" + err.Error()
				}
				a.invalidate()
			})
		}
	})
	if field.Type == "checkbox" && field.Key == "always_on" {
		a.settingsRow(false, func() {
			ui.Text("只决定进图时的初始状态，游戏里用 F9 切换；改动后重载模组生效").Style(s.FontSize(11.5), s.TextColor(a.pal.muted), s.Width(s.Fill), s.Padding(4, 14))
		})
	}
}

// DefaultNumber 兼容 default 是数字或布尔（checkbox）两种写法。
func (f petModField) DefaultNumber() float64 {
	switch value := f.Default.(type) {
	case float64:
		return value
	case bool:
		if value {
			return 1
		}
	}
	return f.Min
}

func petModFieldValue(raw string, fallback float64) float64 {
	if value, err := strconv.ParseFloat(strings.TrimSpace(raw), 64); err == nil {
		return value
	}
	return fallback
}

func petModFieldPresets(key string) []int {
	switch key {
	case "range_m":
		return []int{1000, 3000, 5000, 10000}
	case "pulse_sec":
		return []int{3, 5, 10}
	}
	return nil
}

func petModFieldPresetLabel(key string, value int) string {
	if key == "range_m" {
		if value%1000 == 0 {
			return strconv.Itoa(value/1000) + "k"
		}
		return strconv.Itoa(value) + "m"
	}
	return strconv.Itoa(value) + "s"
}

func shortPluginPath(digest string) string {
	if _, err := petPluginPackageDir(configRoot(), digest); err != nil {
		return "—"
	}
	build := digest
	if len(build) > 8 {
		build = build[:8]
	}
	return `…\plugins\pets\` + build + "…"
}

func (a *nativeApp) openPetPluginLogs(digest string) {
	dir, err := petPluginPackageDir(configRoot(), digest)
	if err != nil {
		a.petPluginMessage = "无法定位插件目录：" + err.Error()
		a.invalidate()
		return
	}
	logs := filepath.Join(dir, "runtime", "logs")
	if err := exec.Command("explorer.exe", logs).Start(); err != nil {
		a.petPluginMessage = "打开日志目录失败：" + err.Error()
		a.invalidate()
	}
}
