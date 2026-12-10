package ocr

import ()

func isParchment(r, g, b uint8) bool {
	return r > 220 && g > 215 && b > 195 && int(r)-int(b) >= 8
}

// detectSeedWarehouseSlots detects the 2x6 circular seed slots in the "种子仓库" parchment panel.
func detectSeedWarehouseSlots(im *rgbImg) []gridCell {
	w, h := im.W, im.H
	if w < 500 || h < 300 {
		return nil
	}
	// Check if upper 65% of image has a wide warm-parchment panel
	py0, py1 := h, -1
	yLimit := int(float64(h) * 0.68)
	for y := int(float64(h) * 0.04); y < yLimit; y += 2 {
		c := 0
		for x := 0; x < w; x += 4 {
			if isParchment(im.at(x, y)) {
				c++
			}
		}
		if float64(c)/float64(w/4) > 0.35 {
			if y < py0 {
				py0 = y
			}
			if y > py1 {
				py1 = y
			}
		}
	}
	ph := py1 - py0
	if ph < h/4 {
		return nil
	}
	px0, px1 := w, -1
	for x := 0; x < w; x += 2 {
		c := 0
		for y := py0; y <= py1; y += 4 {
			if isParchment(im.at(x, y)) {
				c++
			}
		}
		if float64(c)/float64(max(1, ph/4)) > 0.35 {
			if x < px0 {
				px0 = x
			}
			if x > px1 {
				px1 = x
			}
		}
	}
	pw := px1 - px0
	if pw < w/2 || float64(pw)/float64(ph) < 1.6 || float64(pw)/float64(ph) > 3.2 {
		return nil
	}

	// 2x6 circular slots inside the parchment panel
	colFracs := []float64{0.152, 0.291, 0.430, 0.569, 0.708, 0.847}
	rowPillFracs := []float64{0.580, 0.935}
	slotW := int(float64(pw) * 0.112)
	iconH := int(float64(ph) * 0.225)
	pillH := max(13, int(float64(ph)*0.056))

	var cells []gridCell
	for rIdx, ry := range rowPillFracs {
		pillTop := py0 + int(float64(ph)*ry) - pillH/2
		pillBot := pillTop + pillH
		cardTop := max(py0, pillTop-iconH)
		for cIdx, cx := range colFracs {
			centerX := px0 + int(float64(pw)*cx)
			x0 := max(0, centerX-slotW/2)
			x1 := min(w, centerX+slotW/2)
			// Check if pill has darker warm-brown background (filled slot vs faint empty "待添加")
			pillDark, tot := 0, 0
			for y := pillTop + 2; y < pillBot-2; y++ {
				for x := x0 + slotW/4; x < x1-slotW/4; x += 2 {
					r, g, b := im.at(x, y)
					tot++
					if r < 185 && g < 178 && b < 165 {
						pillDark++
					}
				}
			}
			if tot == 0 || float64(pillDark)/float64(tot) < 0.35 {
				continue
			}
			cells = append(cells, gridCell{
				row: 100 + rIdx, col: cIdx,
				cx0: x0, cy0: cardTop, cx1: x1,
				by0: pillTop, by1: pillBot,
			})
		}
	}
	return cells
}
