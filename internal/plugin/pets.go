package plugin

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"

	"github.com/egoist/mygo"

	"kogyokubox/internal/config"
)

const petFileLimit = 48 << 20

// PetLibrary reads a user-selected local JSON file and remembers its path.
type PetLibrary struct{}

type petSourceConfig struct {
	Path string `json:"path"`
}

// PetSourceStat describes the remembered export without reading it.
type PetSourceStat struct {
	Path     string `json:"path"`
	Exists   bool   `json:"exists"`
	Modified int64  `json:"modified"`
	Size     int64  `json:"size"`
}

// PetSnapshot is the export as written, plus the file metadata the page
// needs to decide whether to refresh. Data keeps every field of the file.
type PetSnapshot struct {
	Path     string          `json:"path"`
	Modified int64           `json:"modified"`
	Size     int64           `json:"size"`
	Total    int             `json:"total"`
	Unique   int             `json:"unique"`
	Data     json.RawMessage `json:"data"`
	// Keep large hero IDs exact across the JavaScript bridge, in pet order.
	HeroIDs []string `json:"heroIds"`
}

func petSourceFile() (string, error) {
	return config.AppDataFile("pets-source.json")
}

// petCacheFile 保存最近一次成功读取的快照，文件丢失时用它兜底。
// 放 Go 侧而不是 localStorage：1MB+ 的仓库对象写浏览器存储会卡顿，还会挤占配额。
var petCacheMu sync.Mutex

type petCachePayload struct {
	Path     string          `json:"path"`
	Modified int64           `json:"modified"`
	Size     int64           `json:"size"`
	Data     json.RawMessage `json:"data"`
}

func petCacheFile() (string, error) {
	return config.AppDataFile("pets-cache.json")
}

func SavePetCacheAsync(path string, modified, size int64, raw []byte) {
	copied := make([]byte, len(raw))
	copy(copied, raw)
	go func() {
		file, err := petCacheFile()
		if err != nil {
			return
		}
		payload, err := json.Marshal(petCachePayload{
			Path:     path,
			Modified: modified,
			Size:     size,
			Data:     json.RawMessage(copied),
		})
		if err != nil {
			return
		}
		petCacheMu.Lock()
		defer petCacheMu.Unlock()
		if err := os.MkdirAll(filepath.Dir(file), 0700); err != nil {
			return
		}
		tmp := file + ".tmp"
		if err := os.WriteFile(tmp, payload, 0600); err != nil {
			return
		}
		_ = os.Rename(tmp, file)
	}()
}

func parsePetSnapshot(path string, modified, size int64, raw []byte) (PetSnapshot, error) {
	// 新版模组只导出一个 data.json，奇波部分在 pets_export 里；
	// 旧版单独的 pets.json 仍然是平铺结构，这里两种都认。
	var wrapper struct {
		Format     string          `json:"format"`
		PetsExport json.RawMessage `json:"pets_export"`
	}
	if err := json.Unmarshal(raw, &wrapper); err != nil {
		return PetSnapshot{}, fmt.Errorf("不是有效的 JSON：%w", err)
	}
	if len(wrapper.PetsExport) > 0 && string(wrapper.PetsExport) != "null" {
		return parsePetSnapshot(path, modified, size, wrapper.PetsExport)
	}
	var payload struct {
		Schema    int `json:"schema"`
		TotalPets int `json:"total_pets"`
		Unique    int `json:"unique_species"`
		Pets      []struct {
			HeroID json.RawMessage `json:"hero_id"`
		} `json:"pets"`
	}
	if err := json.Unmarshal(raw, &payload); err != nil {
		return PetSnapshot{}, fmt.Errorf("不是有效的 JSON：%w", err)
	}
	if len(payload.Pets) == 0 {
		return PetSnapshot{}, fmt.Errorf("文件里没有奇波记录，请选择包含奇波数据的 JSON 文件")
	}
	total := payload.TotalPets
	if total <= 0 {
		total = len(payload.Pets)
	}
	heroIDs := make([]string, len(payload.Pets))
	for i, pet := range payload.Pets {
		id := strings.Trim(string(pet.HeroID), "\"")
		if _, err := strconv.ParseUint(id, 10, 64); err == nil {
			heroIDs[i] = id
		}
	}
	return PetSnapshot{
		Path:     path,
		Modified: modified,
		Size:     size,
		Total:    total,
		Unique:   payload.Unique,
		Data:     json.RawMessage(raw),
		HeroIDs:  heroIDs,
	}, nil
}

func ReadPetConfig() (string, error) {
	raw, err := config.ReadAppData("pets-source.json")
	if os.IsNotExist(err) {
		return "", nil
	}
	if err != nil {
		return "", err
	}
	var config petSourceConfig
	if json.Unmarshal(raw, &config) != nil {
		return "", nil
	}
	return strings.TrimSpace(config.Path), nil
}

func WritePetConfig(path string) error {
	file, err := petSourceFile()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(file), 0700); err != nil {
		return err
	}
	payload, err := json.Marshal(petSourceConfig{Path: path})
	if err != nil {
		return err
	}
	return os.WriteFile(file, payload, 0600)
}

func statPetFile(path string) (PetSourceStat, error) {
	stat := PetSourceStat{Path: path}
	if path == "" {
		return stat, nil
	}
	info, err := os.Stat(path)
	if os.IsNotExist(err) {
		return stat, nil
	}
	if err != nil {
		return stat, err
	}
	stat.Exists = true
	stat.Modified = info.ModTime().UnixMilli()
	stat.Size = info.Size()
	return stat, nil
}

// Current reports the remembered export path and whether it still exists.
func (PetLibrary) Current() (PetSourceStat, error) {
	path, err := ReadPetConfig()
	if err != nil {
		return PetSourceStat{}, err
	}
	return statPetFile(path)
}

// Choose asks for the export file and remembers the answer. It returns ""
// when the dialog is dismissed.
func (PetLibrary) Choose(ctx context.Context) (string, error) {
	current, err := ReadPetConfig()
	if err != nil {
		return "", err
	}
	paths, err := mygo.Dialog.Open(mygo.OpenDialogOptions{
		Parent:      mygo.CallerWindow(ctx),
		Title:       "选择奇波数据",
		ButtonLabel: "读取",
		Message:     "选择要导入的奇波 JSON 文件",
		DefaultPath: current,
		Filters:     []mygo.FileFilter{{Name: "奇波数据", Extensions: []string{"json"}}},
	})
	if err != nil {
		return "", err
	}
	if len(paths) == 0 {
		return "", nil
	}
	chosen := paths[0]
	if err := WritePetConfig(chosen); err != nil {
		return chosen, fmt.Errorf("已选择，但无法保存路径：%w", err)
	}
	// 新模组只导出一个 data.json：奇波、背包、田地都在这份文件里，
	// 选中后顺手把家园/仓库的库存路径指到同一个文件，避免再选第二次。
	_ = rememberDataPath(chosen)
	return chosen, nil
}

// rememberDataPath 把统一数据文件的路径同时写进设置里的库存路径。
func rememberDataPath(path string) error {
	settings, err := (config.SettingsService{}).Load()
	if err != nil {
		return err
	}
	if settings.InventoryJSON == path {
		return nil
	}
	settings.InventoryJSON = path
	return (config.SettingsService{}).Save(settings)
}

// UsePath 由仓库页直接指定数据文件，同时更新奇波数据源与库存路径。
func (PetLibrary) UsePath(path string) (string, error) {
	chosen := strings.TrimSpace(strings.Trim(path, `"`))
	if chosen == "" {
		return "", fmt.Errorf("路径不能为空")
	}
	if !strings.EqualFold(filepath.Ext(chosen), ".json") {
		return "", fmt.Errorf("仅支持 .json 文件")
	}
	info, err := os.Stat(chosen)
	if err != nil {
		return "", fmt.Errorf("无法访问文件: %w", err)
	}
	if info.IsDir() {
		return "", fmt.Errorf("路径是文件夹")
	}
	if err := WritePetConfig(chosen); err != nil {
		return "", fmt.Errorf("无法保存路径：%w", err)
	}
	if err := rememberDataPath(chosen); err != nil {
		return "", fmt.Errorf("已保存，但无法同步库存路径：%w", err)
	}
	return chosen, nil
}

// Load reads the export and returns it unchanged. An empty path means the
// remembered one.
func (PetLibrary) Load(path string) (PetSnapshot, error) {
	if strings.TrimSpace(path) == "" {
		saved, err := ReadPetConfig()
		if err != nil {
			return PetSnapshot{}, err
		}
		path = saved
	}
	if path == "" {
		return PetSnapshot{}, fmt.Errorf("还没有选择奇波数据文件")
	}
	info, err := os.Stat(path)
	if os.IsNotExist(err) {
		return PetSnapshot{}, fmt.Errorf("找不到文件：%s", path)
	}
	if err != nil {
		return PetSnapshot{}, err
	}
	if info.Size() > petFileLimit {
		return PetSnapshot{}, fmt.Errorf("文件过大，可能不是奇波数据：%s", filepath.Base(path))
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		return PetSnapshot{}, err
	}
	modified := info.ModTime().UnixMilli()
	size := info.Size()
	snapshot, err := parsePetSnapshot(path, modified, size, raw)
	if err != nil {
		return PetSnapshot{}, err
	}
	SavePetCacheAsync(path, modified, size, raw)
	return snapshot, nil
}

// LoadCache returns the last valid snapshot stored in LOCALAPPDATA, or an
// empty snapshot when nothing usable has been cached yet.
func (PetLibrary) LoadCache() (PetSnapshot, error) {
	petCacheMu.Lock()
	raw, err := config.ReadAppData("pets-cache.json")
	petCacheMu.Unlock()
	if err != nil {
		return PetSnapshot{}, nil
	}
	var cached petCachePayload
	if err := json.Unmarshal(raw, &cached); err != nil || len(cached.Data) == 0 {
		return PetSnapshot{}, nil
	}
	snapshot, err := parsePetSnapshot(cached.Path, cached.Modified, cached.Size, cached.Data)
	if err != nil {
		return PetSnapshot{}, nil
	}
	return snapshot, nil
}

// Forget drops the remembered path from both the current app data directory
// and the legacy KiboBox / KiboSelector directories. ReadPetConfig falls back
// to those old directories, so removing only the new file would resurrect them.
func (PetLibrary) Forget() error {
	files := make([]string, 0, 3)
	if file, err := petSourceFile(); err == nil {
		files = append(files, file)
	}
	if local := os.Getenv("LOCALAPPDATA"); local != "" {
		for _, dir := range []string{"KiboBox", "KiboSelector"} {
			files = append(files, filepath.Join(local, dir, "pets-source.json"))
		}
	}
	var firstErr error
	for _, file := range files {
		if err := os.Remove(file); err != nil && !os.IsNotExist(err) && firstErr == nil {
			firstErr = err
		}
	}
	return firstErr
}
