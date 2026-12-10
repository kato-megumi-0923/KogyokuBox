package ocr

import (
	"bytes"
	"encoding/base64"
	"fmt"
	"image"
	"math"
	"strings"
)

func (InventoryService) RecognizeImage(dataURL string) (RecognizeResult, error) {
	pack, err := loadOCRTemplates()
	if err != nil {
		return RecognizeResult{}, fmt.Errorf("无法加载图标模板: %w", err)
	}

	b64 := dataURL
	if idx := strings.Index(b64, ","); idx >= 0 {
		b64 = b64[idx+1:]
	}
	rawBytes, err := base64.StdEncoding.DecodeString(b64)
	if err != nil {
		return RecognizeResult{}, fmt.Errorf("图片解码失败: %w", err)
	}

	img, _, err := image.Decode(bytes.NewReader(rawBytes))
	if err != nil {
		return RecognizeResult{}, fmt.Errorf("不支持的图片格式: %w", err)
	}

	rgb := toRGBImg(img)
	cells := detectBackpackGrid(rgb)
	warehouseCells := detectSeedWarehouseSlots(rgb)
	allCells := append(append([]gridCell{}, cells...), warehouseCells...)

	type rawMatch struct {
		cell  gridCell
		tpl   *iconTemplate
		score float64
		grade int
		qty   int
	}
	var matches []rawMatch
	for _, cell := range allCells {
		isWarehouse := cell.row >= 100
		tpl, ncc, l1 := matchCellIcon(rgb, cell, pack)
		minNCC := 0.72
		maxL1 := 0.145
		if isWarehouse {
			minNCC = 0.55
			maxL1 = 0.19
		} else if tpl != nil && len(tpl.Items) > 0 && strings.Contains(tpl.Items[0].Name, "种子") {
			// Seed bags in backpack or Seed Warehouse bottom bar (may be tightly cropped or high-res)
			minNCC = 0.48
			maxL1 = 0.17
		} else if tpl != nil && l1 <= 0.095 {
			// Pale / low-contrast icons (e.g. 新鲜的兽肉, 新鲜的禽肉, 新鲜的蛋) have very small RGB L1 error
			minNCC = 0.58
		}
		if tpl == nil || ncc < minNCC || l1 > maxL1 {
			continue
		}
		// In Seed Warehouse upper slots, only accept seed items
		if isWarehouse && (len(tpl.Items) == 0 || !strings.Contains(tpl.Items[0].Name, "种子")) {
			continue
		}
		qty := recognizeCellNumber(rgb, cell, pack)
		if qty <= 0 {
			continue
		}
		grade := countCellDiamonds(rgb, cell)
		// Multi-grade crops/semi-finished items always display 1-5 quality diamonds;
		// for seeds on small single-row bars, default to grade 1 if diamond strip is too small to resolve.
		if len(tpl.Items) > 1 && grade == 0 {
			if strings.Contains(tpl.Items[0].Name, "种子") && len(cells) <= 9 {
				grade = 1
			} else {
				continue
			}
		}
		// Golden surprise crops ("耀目的...") have stricter threshold so yellow gems won't false-match
		if len(tpl.Items) == 1 && strings.HasPrefix(tpl.Items[0].Name, "耀目的") && (ncc < 0.80 || l1 > 0.115) {
			continue
		}
		matches = append(matches, rawMatch{
			cell:  cell,
			tpl:   tpl,
			score: ncc,
			grade: grade,
			qty:   qty,
		})
	}

	// Enforce monotonic grade order for consecutive identical multi-grade icons in backpack grid
	// First fix any single-card spike sandwiched between two valid neighbors (e.g. 1, 5, 3 -> 1, 2, 3)
	for i := 1; i+1 < len(matches); i++ {
		prev := &matches[i-1]
		cur := &matches[i]
		next := &matches[i+1]
		if cur.tpl.URL == prev.tpl.URL && cur.tpl.URL == next.tpl.URL && len(cur.tpl.Items) > 1 {
			if prev.grade < next.grade && (cur.grade <= prev.grade || cur.grade >= next.grade) {
				cur.grade = prev.grade + 1
			}
		}
	}
	for i := 1; i < len(matches); i++ {
		prev := &matches[i-1]
		cur := &matches[i]
		if cur.cell.row < 100 && prev.cell.row < 100 && cur.tpl.URL == prev.tpl.URL && len(cur.tpl.Items) > 1 {
			if cur.grade <= prev.grade && prev.grade < 5 {
				cur.grade = prev.grade + 1
			}
		}
	}

	// Merge items: if the exact same seed appears in BOTH Seed Warehouse upper panel and bottom backpack bar, sum them!
	out := make([]RecognizedItem, 0, len(matches))
	seenIdx := map[string]int{}
	for _, m := range matches {
		pick := m.tpl.Items[0]
		if len(m.tpl.Items) > 1 && m.grade > 0 {
			for _, ref := range m.tpl.Items {
				if ref.Grade == m.grade {
					pick = ref
					break
				}
			}
		}
		if prevIdx, exists := seenIdx[pick.ID]; exists && len(warehouseCells) > 0 {
			out[prevIdx].Qty += m.qty
			continue
		}
		seenIdx[pick.ID] = len(out)
		out = append(out, RecognizedItem{
			ItemID:     pick.ID,
			Name:       pick.Name,
			Grade:      pick.Grade,
			Qty:        m.qty,
			Confidence: math.Round(m.score*1000) / 1000,
			Image:      m.tpl.URL,
			Row:        m.cell.row,
			Col:        m.cell.col,
		})
	}

	return RecognizeResult{
		CellsDetected: len(allCells),
		Items:         out,
	}, nil
}
