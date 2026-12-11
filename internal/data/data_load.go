package data

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"

	"kogyokubox/assets"
)

func loadNativeJSON(path string, out any) error {
	raw, err := assets.ReadFile(path)
	if err != nil {
		return err
	}
	return json.Unmarshal(raw, out)
}

func loadNativeInventory(path string) (*nativeInventory, error) {
	path = strings.TrimSpace(strings.Trim(path, `"`))
	if path == "" {
		return nil, fmt.Errorf("未连接库存数据文件")
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("读取库存文件失败: %w", err)
	}
	return parseNativeInventoryRaw(raw)
}

// parseNativeInventoryRaw 解析库存 JSON；既接受 {"inventory":{...}} 外层包装，
// 也接受插件直接返回的库存对象。
func parseNativeInventoryRaw(raw []byte) (*nativeInventory, error) {
	var wrapper struct {
		Inventory json.RawMessage `json:"inventory"`
	}
	if err := json.Unmarshal(raw, &wrapper); err != nil {
		return nil, fmt.Errorf("库存 JSON 无效: %w", err)
	}
	body := raw
	if len(wrapper.Inventory) > 0 && string(wrapper.Inventory) != "null" {
		body = wrapper.Inventory
	}
	var inv nativeInventory
	if err := json.Unmarshal(body, &inv); err != nil {
		return nil, fmt.Errorf("库存 JSON 结构无效: %w", err)
	}
	if inv.ItemDetails == nil {
		inv.ItemDetails = map[string]nativeItemDetail{}
	}
	localizeInventoryToCN(&inv)
	return &inv, nil
}

func loadNativeCrafting() (*nativeCrafting, error) {
	var out nativeCrafting
	if err := loadNativeJSON("data/crafting.json", &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func loadNativeCatalog() (*nativeCatalog, error) {
	var out nativeCatalog
	if err := loadNativeJSON("data/catalog.json", &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func parseNativePetsRaw(raw []byte) (*nativePetExport, error) {
	var wrapper struct {
		PetsExport json.RawMessage `json:"pets_export"`
	}
	if err := json.Unmarshal(raw, &wrapper); err != nil {
		return nil, fmt.Errorf("奇波 JSON 无效: %w", err)
	}
	body := raw
	if len(wrapper.PetsExport) > 0 && string(wrapper.PetsExport) != "null" {
		body = wrapper.PetsExport
	}
	var out nativePetExport
	if err := json.Unmarshal(body, &out); err != nil {
		return nil, fmt.Errorf("奇波 JSON 结构无效: %w", err)
	}
	localizePetExportToCN(&out)
	return &out, nil
}

func loadNativePets(path string) (*nativePetExport, error) {
	path = strings.TrimSpace(strings.Trim(path, `"`))
	if path == "" {
		return nil, fmt.Errorf("未连接奇波数据文件")
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("读取奇波文件失败: %w", err)
	}
	out, err := parseNativePetsRaw(raw)
	if err != nil {
		return nil, err
	}
	return out, nil
}

func loadNativeHomestead() (*nativeHomestead, error) {
	var out nativeHomestead
	if err := loadNativeJSON("data/homestead_data.json", &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func loadNativeRecommendations() (*nativeRecommendations, error) {
	var out nativeRecommendations
	if err := loadNativeJSON("data/recommendations.json", &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func loadNativeEvolutions() (*nativeEvolutions, error) {
	var out nativeEvolutions
	if err := loadNativeJSON("data/evolutions.json", &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func loadNativeCapturePoints() (map[string]nativeCaptureGroups, error) {
	out := map[string]nativeCaptureGroups{}
	if err := loadNativeJSON("data/capture-points.json", &out); err != nil {
		return nil, err
	}
	return out, nil
}

func loadNativeMapLandmarks() (map[string]nativeMapLandmarkSet, error) {
	out := map[string]nativeMapLandmarkSet{}
	if err := loadNativeJSON("data/map-landmarks.json", &out); err != nil {
		return nil, err
	}
	return out, nil
}

func loadNativeFlisData() (*nativeFlisData, error) {
	var out nativeFlisData
	if err := loadNativeJSON("data/bwiki-flis.json", &out); err != nil {
		return nil, err
	}
	return &out, nil
}

const flisCaptureMapID = "tc-101000"

// mergeFlisCaptureGroups 用弗利斯数据替换同 ID 下旧的弗利斯分组，保留其他地图分组。
func mergeFlisCaptureGroups(base, extra nativeCaptureGroups, flisMapID string) nativeCaptureGroups {
	merged := make(nativeCaptureGroups, 0, len(base)+len(extra))
	for _, group := range base {
		if group.MapID != flisMapID {
			merged = append(merged, group)
		}
	}
	return append(merged, extra...)
}

func landmarkBaseName(name string) string {
	name = strings.TrimSuffix(name, "·星脉节点")
	name = strings.TrimSuffix(name, "·简易节点")
	return name
}

func mergeFlisLandmarks(wikiLandmarks, gameLandmarks []nativeMapLandmark) []nativeMapLandmark {
	nav := make([]nativeMapLandmark, 0, len(gameLandmarks))
	ids := map[string]bool{}
	named := map[string]bool{}
	for _, p := range gameLandmarks {
		if p.Landmark == "teleport" || p.Icon != "" {
			nav = append(nav, p)
			ids[p.ID] = true
			if p.Type != "传送点" {
				named[p.Landmark+"/"+landmarkBaseName(p.Type)] = true
			}
		}
	}
	for _, p := range wikiLandmarks {
		if ids[p.ID] || named[p.Landmark+"/"+landmarkBaseName(p.Type)] {
			continue
		}
		nav = append(nav, p)
	}
	return nav
}

func loadNativeHomesteadGuides() (*nativeHomesteadGuides, error) {
	var out nativeHomesteadGuides
	if err := loadNativeJSON("data/homestead-guides.json", &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func loadNativeOutputRates() (*nativeOutputRates, error) {
	var out nativeOutputRates
	if err := loadNativeJSON("data/labor-output-rates.json", &out); err != nil {
		return nil, err
	}
	return &out, nil
}
