package ocr

import (
	"math"
	"sort"
	"strconv"
	"strings"
)

func detectBackpackGrid(im *rgbImg) []gridCell {
	w, h := im.W, im.H
	if w < 120 || h < 120 {
		return nil
	}

	// 1. Find dark number-bar horizontal bands
	rowDark := make([]float64, h)
	stepX := 2
	samplesX := float64((w + stepX - 1) / stepX)
	for y := 0; y < h; y++ {
		c := 0
		for x := 0; x < w; x += stepX {
			r, g, b := im.at(x, y)
			if r < 82 && g < 82 && b < 82 {
				c++
			}
		}
		rowDark[y] = float64(c) / samplesX
	}

	type band struct{ a, b int }
	var barBands []band
	inB := false
	start := 0
	minBarH := max(10, h/65)
	for y, f := range rowDark {
		if f > 0.30 && !inB {
			inB = true
			start = y
		} else if f <= 0.30 && inB {
			inB = false
			if y-start >= minBarH {
				barBands = append(barBands, band{start, y})
			}
		}
	}
	if inB && h-start >= minBarH {
		barBands = append(barBands, band{start, h})
	}

	// Filter bands that actually have a bright white card body above them
	var validBars []band
	for _, b := range barBands {
		bh := b.b - b.a
		if b.a < max(40, bh*3) {
			continue
		}
		// Check bright card pixels in [b.a - bh*2, b.a - 4]
		yTop := max(0, b.a-bh*2)
		yBot := max(yTop+1, b.a-4)
		brightCnt, tot := 0, 0
		for y := yTop; y < yBot; y += 2 {
			for x := 0; x < w; x += 4 {
				r, g, bl := im.at(x, y)
				tot++
				if int(r)+int(g)+int(bl) > 540 {
					brightCnt++
				}
			}
		}
		if tot > 0 && float64(brightCnt)/float64(tot) >= 0.16 {
			validBars = append(validBars, b)
		}
	}
	if len(validBars) == 0 {
		return nil
	}

	var rowPitch int
	if len(validBars) >= 2 {
		pitches := make([]int, 0, len(validBars)-1)
		for i := 0; i < len(validBars)-1; i++ {
			pitches = append(pitches, validBars[i+1].a-validBars[i].a)
		}
		sort.Ints(pitches)
		rowPitch = pitches[len(pitches)/2]
	} else {
		rowPitch = int(float64(validBars[0].b-validBars[0].a) * 5.6)
	}

	barHs := make([]int, len(validBars))
	for i, b := range validBars {
		barHs[i] = b.b - b.a
	}
	sort.Ints(barHs)
	barH := barHs[len(barHs)/2]
	cardBodyH := int(float64(rowPitch) * 0.76)

	// 2. Detect columns:
	// - For single-row strips (e.g. Seed Warehouse bottom bar or cropped 1-row close-up),
	//   segment directly from the dark number bar itself (immune to icons/diamonds inside the card).
	// - For multi-row backpack grids, use the bright card body strip above the diamond line.
	var rawCols []band
	minColW := int(float64(rowPitch) * 0.48)
	if len(validBars) == 1 {
		b := validBars[0]
		// Sample top/bottom margin rows of the dark bar (avoiding white digits in the vertical middle)
		var sampleY []int
		for y := b.a + 1; y <= min(b.b-1, b.a+3); y++ {
			sampleY = append(sampleY, y)
		}
		for y := max(b.a+1, b.b-4); y < b.b-1; y++ {
			sampleY = append(sampleY, y)
		}
		colDark := make([]float64, w)
		for x := 0; x < w; x++ {
			c := 0
			for _, y := range sampleY {
				r, g, bl := im.at(x, y)
				if r < 95 && g < 95 && bl < 95 {
					c++
				}
			}
			colDark[x] = float64(c) / float64(max(1, len(sampleY)))
		}
		inC := false
		cs := 0
		for x, f := range colDark {
			if f > 0.50 && !inC {
				inC = true
				cs = x
			} else if f <= 0.50 && inC {
				inC = false
				if x-cs >= minColW {
					rawCols = append(rawCols, band{cs, x})
				}
			}
		}
		if inC && w-cs >= minColW {
			rawCols = append(rawCols, band{cs, w})
		}
	} else {
		colLight := make([]float64, w)
		for _, b := range validBars {
			y0 := max(0, b.a-max(12, int(float64(barH)*0.65)))
			y1 := max(y0+1, b.a-2)
			spanY := float64(y1 - y0)
			for x := 0; x < w; x++ {
				c := 0
				for y := y0; y < y1; y++ {
					r, g, bl := im.at(x, y)
					if int(r)+int(g)+int(bl) > 540 {
						c++
					}
				}
				colLight[x] += float64(c) / spanY
			}
		}
		for x := range colLight {
			colLight[x] /= float64(len(validBars))
		}
		inC := false
		cs := 0
		for x, f := range colLight {
			if f > 0.35 && !inC {
				inC = true
				cs = x
			} else if f <= 0.35 && inC {
				inC = false
				if x-cs >= minColW {
					rawCols = append(rawCols, band{cs, x})
				}
			}
		}
		if inC && w-cs >= minColW {
			rawCols = append(rawCols, band{cs, w})
		}
	}
	if len(rawCols) == 0 {
		return nil
	}

	widths := make([]int, len(rawCols))
	for i, c := range rawCols {
		widths[i] = c.b - c.a
	}
	sort.Ints(widths)
	medW := widths[len(widths)/2]

	cols := make([]band, len(rawCols))
	for i, c := range rawCols {
		x1 := c.b
		if float64(c.b-c.a) < float64(medW)*0.85 {
			x1 = min(w, c.a+medW)
		}
		cols[i] = band{c.a, x1}
	}

	var cells []gridCell
	for rIdx, b := range validBars {
		effBodyH := cardBodyH
		if len(validBars) == 1 && medW > 0 {
			effBodyH = int(float64(medW) * 0.91)
		}
		cy0 := max(0, b.a-effBodyH)
		for cIdx, c := range cols {
			darkCnt, tot := 0, 0
			for y := b.a + 3; y < b.b-3; y += 2 {
				for x := c.a + 8; x < c.b-8; x += 2 {
					r, g, bl := im.at(x, y)
					tot++
					if r < 85 && g < 85 && bl < 85 {
						darkCnt++
					}
				}
			}
			if tot == 0 || float64(darkCnt)/float64(tot) < 0.50 {
				continue
			}
			cells = append(cells, gridCell{
				row: rIdx, col: cIdx,
				cx0: c.a, cy0: cy0, cx1: c.b,
				by0: b.a, by1: b.b,
			})
		}
	}
	return cells
}

func sampleBilinearRGB(im *rgbImg, x0, y0, x1, y1, dstSize int) ([]float64, []float64) {
	// Box-area downsampling: averages all source pixels inside each target bin.
	// Eliminates high-DPI aliasing on 2K/4K uncompressed PNG screenshots.
	n := dstSize * dstSize * 3
	raw := make([]float64, n)
	srcW := float64(max(1, x1-x0))
	srcH := float64(max(1, y1-y0))

	idx := 0
	sum := 0.0
	for dy := 0; dy < dstSize; dy++ {
		sy0 := y0 + int(math.Floor(float64(dy)*srcH/float64(dstSize)))
		sy1 := y0 + int(math.Ceil(float64(dy+1)*srcH/float64(dstSize)))
		if sy1 <= sy0 {
			sy1 = sy0 + 1
		}
		for dx := 0; dx < dstSize; dx++ {
			sx0 := x0 + int(math.Floor(float64(dx)*srcW/float64(dstSize)))
			sx1 := x0 + int(math.Ceil(float64(dx+1)*srcW/float64(dstSize)))
			if sx1 <= sx0 {
				sx1 = sx0 + 1
			}
			var rSum, gSum, bSum, cnt float64
			for sy := sy0; sy < sy1; sy++ {
				for sx := sx0; sx < sx1; sx++ {
					r, g, b := im.at(sx, sy)
					rSum += float64(r)
					gSum += float64(g)
					bSum += float64(b)
					cnt++
				}
			}
			inv := 1.0 / (cnt * 255.0)
			rf := rSum * inv
			gf := gSum * inv
			bf := bSum * inv

			raw[idx] = rf
			raw[idx+1] = gf
			raw[idx+2] = bf
			sum += rf + gf + bf
			idx += 3
		}
	}

	mean := sum / float64(n)
	ncc := make([]float64, n)
	normSq := 0.0
	for i, v := range raw {
		z := v - mean
		ncc[i] = z
		normSq += z * z
	}
	norm := math.Sqrt(normSq)
	if norm == 0 {
		norm = 1
	}
	for i := range ncc {
		ncc[i] /= norm
	}
	return ncc, raw
}

func matchCellIcon(im *rgbImg, cell gridCell, pack *ocrTemplatePack) (*iconTemplate, float64, float64) {
	cw := cell.cx1 - cell.cx0
	ch := cell.by0 - cell.cy0
	isWarehouse := cell.row >= 100
	var x0, y0, x1, y1 int
	if isWarehouse {
		// Circular Seed Warehouse slot: crop around centered seed bag icon
		x0 = cell.cx0 + int(float64(cw)*0.12)
		x1 = cell.cx1 - int(float64(cw)*0.12)
		y0 = cell.cy0 + int(float64(ch)*0.04)
		y1 = cell.by0 - int(float64(ch)*0.14)
	} else {
		x0 = cell.cx0 + int(float64(cw)*0.06)
		y0 = cell.cy0 + int(float64(ch)*0.03)
		x1 = cell.cx1 - int(float64(cw)*0.06)
		y1 = cell.by0 - int(float64(ch)*0.10)
	}

	ncc, raw := sampleBilinearRGB(im, x0, y0, x1, y1, pack.IconSize)
	var best *iconTemplate
	bestNCC := -1.0
	bestL1 := 1.0

	for i := range pack.Icons {
		tpl := &pack.Icons[i]
		if len(tpl.V) != len(ncc) {
			continue
		}
		if isWarehouse && (len(tpl.Items) == 0 || !strings.Contains(tpl.Items[0].Name, "种子")) {
			continue
		}
		dot := 0.0
		for j, a := range ncc {
			dot += a * tpl.V[j]
		}
		if dot > bestNCC {
			l1 := 0.0
			for j, a := range raw {
				l1 += math.Abs(a - tpl.R[j])
			}
			l1 /= float64(len(raw))
			bestNCC = dot
			bestL1 = l1
			best = tpl
		}
	}
	return best, bestNCC, bestL1
}

func countCellDiamonds(im *rgbImg, cell gridCell) int {
	cw := cell.cx1 - cell.cx0
	ch := cell.by0 - cell.cy0
	// Resolution-independent vertical band strictly above the card's bottom separator bar (~4.5% of card height)
	y0 := max(cell.cy0, cell.by0-max(12, int(float64(ch)*0.155)))
	y1 := max(y0+2, cell.by0-max(4, int(float64(ch)*0.048)))
	x0 := cell.cx0 + int(float64(cw)*0.16)
	x1 := cell.cx1 - int(float64(cw)*0.16)
	spanW := max(1, x1-x0)

	// Filter out any horizontal border row where >72% of inner columns trigger
	validY := make([]int, 0, y1-y0)
	for y := y0; y < y1; y++ {
		rowHits := 0
		for x := x0; x < x1; x++ {
			r, _, b := im.at(x, y)
			if int(b)-int(r) >= 26 && r < 195 {
				rowHits++
			}
		}
		if float64(rowHits)/float64(spanW) <= 0.72 {
			validY = append(validY, y)
		}
	}
	if len(validY) == 0 {
		return 0
	}

	firstX, lastX, hitCols := -1, -1, 0
	for x := x0; x < x1; x++ {
		cnt := 0
		for _, y := range validY {
			r, _, b := im.at(x, y)
			if int(b)-int(r) >= 26 && r < 195 {
				cnt++
			}
		}
		if cnt >= 2 {
			if firstX < 0 {
				firstX = x
			}
			lastX = x
			hitCols++
		}
	}
	if hitCols < max(3, cw/30) || firstX < 0 {
		return 0
	}
	// Span ratio relative to card width is scale-invariant (works identically at 720p/1080p/2K/4K)
	// and immune to hollow white diamond centers splitting a single diamond into 2 peaks at high DPI.
	ratio := float64(lastX-firstX+1) / float64(max(1, cw))
	switch {
	case ratio < 0.035:
		return 0
	case ratio < 0.130:
		return 1
	case ratio < 0.215:
		return 2
	case ratio < 0.298:
		return 3
	case ratio < 0.388:
		return 4
	default:
		return 5
	}
}

func recognizeCellNumber(im *rgbImg, cell gridCell, pack *ocrTemplatePack) int {
	cw := cell.cx1 - cell.cx0
	bx0 := cell.cx0 + 6
	bx1 := cell.cx1 - 6
	if cell.row >= 100 {
		// Seed Warehouse pill is centered and ~40% of slot width
		bx0 = cell.cx0 + int(float64(cw)*0.30)
		bx1 = cell.cx1 - int(float64(cw)*0.30)
	}
	by0 := cell.by0 + 2
	by1 := cell.by1 - 2
	bw := bx1 - bx0
	bh := by1 - by0
	if bw < 8 || bh < 6 {
		return 0
	}

	// Grayscale luminance matrix
	gray := make([]int, bw*bh)
	maxV := 0
	for y := 0; y < bh; y++ {
		for x := 0; x < bw; x++ {
			r, g, b := im.at(bx0+x, by0+y)
			lum := (int(r)*299 + int(g)*587 + int(b)*114) / 1000
			gray[y*bw+x] = lum
			if lum > maxV {
				maxV = lum
			}
		}
	}
	if maxV < 130 {
		return 0
	}
	thr := max(145, int(float64(maxV)*0.66))
	if cell.row >= 100 {
		// Seed Warehouse number pills have warm gray-brown background (~150 lum), white text (~245 lum)
		thr = max(185, int(float64(maxV)*0.78))
	}

	colSum := make([]int, bw)
	for x := 0; x < bw; x++ {
		c := 0
		for y := 0; y < bh; y++ {
			if gray[y*bw+x] >= thr {
				c++
			}
		}
		colSum[x] = c
	}

	type seg struct{ a, b int }
	var rawSegs []seg
	inS := false
	s := 0
	for x, c := range colSum {
		if c >= 1 && !inS {
			inS = true
			s = x
		} else if c == 0 && inS {
			inS = false
			if x-s >= 2 {
				rawSegs = append(rawSegs, seg{s, x})
			}
		}
	}
	if inS && bw-s >= 2 {
		rawSegs = append(rawSegs, seg{s, bw})
	}

	// Split merged wide digit blobs at minimum valley
	var segs []seg
	for _, sg := range rawSegs {
		yMin, yMax := bh, -1
		for y := 0; y < bh; y++ {
			for x := sg.a; x < sg.b; x++ {
				if gray[y*bw+x] >= thr {
					if y < yMin {
						yMin = y
					}
					if y > yMax {
						yMax = y
					}
				}
			}
		}
		if yMax < yMin {
			continue
		}
		dh := yMax - yMin + 1
		maxW := max(10, int(float64(dh)*1.15))
		stack := []seg{sg}
		for len(stack) > 0 {
			cur := stack[0]
			stack = stack[1:]
			if cur.b-cur.a <= maxW {
				segs = append(segs, cur)
				continue
			}
			lo := cur.a + (cur.b-cur.a)/4
			hi := cur.b - (cur.b-cur.a)/4
			if hi <= lo {
				segs = append(segs, cur)
				continue
			}
			bestX := lo
			for x := lo + 1; x < hi; x++ {
				if colSum[x] < colSum[bestX] {
					bestX = x
				}
			}
			stack = append([]seg{{cur.a, bestX}, {bestX, cur.b}}, stack...)
		}
	}

	dw, dhT := pack.DigitSize[0], pack.DigitSize[1]
	var sb strings.Builder
	for _, sg := range segs {
		if sg.b-sg.a < 2 {
			continue
		}
		yMin, yMax := bh, -1
		for y := 0; y < bh; y++ {
			for x := sg.a; x < sg.b; x++ {
				if gray[y*bw+x] >= thr {
					if y < yMin {
						yMin = y
					}
					if y > yMax {
						yMax = y
					}
				}
			}
		}
		if yMax-yMin+1 < 5 {
			continue
		}
		gw := sg.b - sg.a
		gh := yMax - yMin + 1
		ar := float64(gw) / float64(max(1, gh))

		// Sample onto dw x dhT binary vector
		vec := make([]float64, dw*dhT)
		naSq := 0.0
		binThr := float64(thr) * 0.80
		for dy := 0; dy < dhT; dy++ {
			sy := float64(yMin) + (float64(dy)+0.5)*float64(gh)/float64(dhT)
			iy := min(bh-1, max(0, int(sy)))
			for dx := 0; dx < dw; dx++ {
				sx := float64(sg.a) + (float64(dx)+0.5)*float64(gw)/float64(dw)
				ix := min(bw-1, max(0, int(sx)))
				if float64(gray[iy*bw+ix]) >= binThr {
					vec[dy*dw+dx] = 1.0
					naSq += 1.0
				}
			}
		}
		na := math.Sqrt(naSq)
		if na == 0 {
			continue
		}

		bestDigit := "0"
		bestSim := -1e9
		for d, tpl := range pack.Digits {
			if len(tpl.V) != len(vec) {
				continue
			}
			dot, nbSq := 0.0, 0.0
			for i, v := range vec {
				tv := tpl.V[i]
				dot += v * tv
				nbSq += tv * tv
			}
			nb := math.Sqrt(nbSq)
			if nb == 0 {
				continue
			}
			sim := dot/(na*nb) - math.Abs(ar-tpl.AR)*0.25
			if sim > bestSim {
				bestSim = sim
				bestDigit = d
			}
		}
		sb.WriteString(bestDigit)
	}

	val, err := strconv.Atoi(sb.String())
	if err != nil {
		return 0
	}
	return val
}
