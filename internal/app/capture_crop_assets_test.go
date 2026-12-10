package app

import (
	"sort"
	"strings"
	"testing"

	"kogyokubox/assets"
)

func TestCaptureCropAssets(t *testing.T) {
	specs := collectCaptureCropSpecs(t)
	expected := make(map[string]bool, len(specs))
	missing := make([]string, 0)
	for _, spec := range specs {
		filename := spec.Key + ".webp"
		expected[filename] = true
		if !assets.Exists("data/capture-crops/" + filename) {
			missing = append(missing, spec.Key)
		}
	}

	entries, err := assets.ReadDir("data/capture-crops")
	if err != nil {
		t.Fatalf("read data/capture-crops: %v", err)
	}
	orphans := make([]string, 0)
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".webp") {
			continue
		}
		if !expected[entry.Name()] {
			orphans = append(orphans, entry.Name())
		}
	}

	sort.Strings(missing)
	sort.Strings(orphans)
	if len(missing) > 0 || len(orphans) > 0 {
		t.Fatalf("capture crop 资产不一致：缺失 %d 个 %s；孤儿 %d 个 %s",
			len(missing), previewCaptureKeys(missing),
			len(orphans), previewCaptureKeys(orphans))
	}
}

func previewCaptureKeys(keys []string) string {
	const limit = 10
	if len(keys) > limit {
		return strings.Join(keys[:limit], ", ") + " ..."
	}
	return strings.Join(keys, ", ")
}
