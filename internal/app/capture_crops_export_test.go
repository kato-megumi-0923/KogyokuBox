package app

import (
	"encoding/json"
	"math"
	"os"
	"sort"
	"testing"
)

type captureCropExportSpec struct {
	Key   string  `json:"key"`
	MapID string  `json:"mapId"`
	Size  float64 `json:"size"`
	X     float64 `json:"x"`
	Y     float64 `json:"y"`
	W     float64 `json:"w"`
	H     float64 `json:"h"`
}

// collectCaptureCropSpecs 复用客户端同一套点位合并、聚类和取景框算法。
func collectCaptureCropSpecs(t *testing.T) []captureCropExportSpec {
	t.Helper()

	points, err := loadNativeCapturePoints()
	if err != nil {
		t.Fatalf("load capture-points.json: %v", err)
	}
	app := &nativeApp{capturePoints: points}

	flis, err := loadNativeFlisData()
	if err != nil {
		t.Fatalf("load bwiki-flis.json: %v", err)
	}
	seen := map[string]bool{}
	for id := range app.capturePoints {
		seen[id] = true
	}
	for id := range flis.Captures {
		seen[id] = true
	}
	for id := range seen {
		app.capturePoints[id] = mergeFlisCaptureGroups(app.capturePoints[id], flis.Captures[id], flisCaptureMapID)
	}

	byKey := map[string]captureCropExportSpec{}
	for _, groups := range app.capturePoints {
		for _, group := range groups {
			refs := capturePointRefs(group.Points)
			if len(refs) == 0 {
				continue
			}
			for _, cluster := range captureClusters(refs) {
				crop := app.captureCropFor(group.MapID, cluster)
				if crop == nil {
					continue
				}
				key := captureCropKey(crop)
				spec := captureCropExportSpec{
					Key:   key,
					MapID: crop.mapID,
					Size:  crop.size,
					X:     crop.x,
					Y:     crop.y,
					W:     crop.w,
					H:     crop.h,
				}
				if previous, ok := byKey[key]; ok {
					if previous.MapID != spec.MapID ||
						math.Abs(previous.Size-spec.Size) > 0.01 ||
						math.Abs(previous.X-spec.X) > 0.5 ||
						math.Abs(previous.Y-spec.Y) > 0.5 ||
						math.Abs(previous.W-spec.W) > 0.5 ||
						math.Abs(previous.H-spec.H) > 0.5 {
						t.Fatalf("crop key collision: %s 对应了不同取景框", key)
					}
					continue
				}
				byKey[key] = spec
			}
		}
	}

	keys := make([]string, 0, len(byKey))
	for key := range byKey {
		keys = append(keys, key)
	}
	sort.Strings(keys)

	specs := make([]captureCropExportSpec, 0, len(keys))
	for _, key := range keys {
		specs = append(specs, byKey[key])
	}
	return specs
}

// TestExportCaptureCropSpecs 仅在设置 KOGYOKU_EXPORT_CROPS=<输出路径> 时运行。
func TestExportCaptureCropSpecs(t *testing.T) {
	outPath := os.Getenv("KOGYOKU_EXPORT_CROPS")
	if outPath == "" {
		t.Skip("set KOGYOKU_EXPORT_CROPS to export capture crop specs")
	}

	specs := collectCaptureCropSpecs(t)
	raw, err := json.MarshalIndent(specs, "", "  ")
	if err != nil {
		t.Fatalf("marshal specs: %v", err)
	}
	if err := os.WriteFile(outPath, raw, 0o644); err != nil {
		t.Fatalf("write %s: %v", outPath, err)
	}
	t.Logf("exported %d unique capture crops to %s", len(specs), outPath)
}
