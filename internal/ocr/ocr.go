package ocr

import (
	"encoding/json"
	"image"
	_ "image/jpeg"
	_ "image/png"
	"sync"

	"kogyokubox/assets"

	_ "golang.org/x/image/webp"
)

type digitTemplate struct {
	AR float64   `json:"ar"`
	V  []float64 `json:"v"`
}

type iconItemRef struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Grade int    `json:"grade"`
}

type iconTemplate struct {
	URL   string        `json:"url"`
	Items []iconItemRef `json:"items"`
	V     []float64     `json:"v"`
	R     []float64     `json:"r"`
}

type ocrTemplatePack struct {
	IconSize  int                      `json:"iconSize"`
	DigitSize [2]int                   `json:"digitSize"`
	Digits    map[string]digitTemplate `json:"digits"`
	Icons     []iconTemplate           `json:"icons"`
}

type RecognizedItem struct {
	ItemID     string  `json:"itemId"`
	Name       string  `json:"name"`
	Grade      int     `json:"grade"`
	Qty        int     `json:"qty"`
	Confidence float64 `json:"confidence"`
	Image      string  `json:"image"`
	Row        int     `json:"row"`
	Col        int     `json:"col"`
}

type RecognizeResult struct {
	CellsDetected int              `json:"cellsDetected"`
	Items         []RecognizedItem `json:"items"`
}

type InventoryService struct{}

var (
	ocrOnce sync.Once
	ocrPack *ocrTemplatePack
	ocrErr  error
)

func loadOCRTemplates() (*ocrTemplatePack, error) {
	ocrOnce.Do(func() {
		raw, err := assets.ReadFile("data/ocr_templates.json")
		if err != nil {
			ocrErr = err
			return
		}
		var pack ocrTemplatePack
		if err := json.Unmarshal(raw, &pack); err != nil {
			ocrErr = err
			return
		}
		ocrPack = &pack
	})
	return ocrPack, ocrErr
}

type rgbImg struct {
	W, H int
	Pix  []uint8 // RGB packed, len = W*H*3
}

func toRGBImg(src image.Image) *rgbImg {
	b := src.Bounds()
	w, h := b.Dx(), b.Dy()
	pix := make([]uint8, w*h*3)
	idx := 0
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			r, g, bl, _ := src.At(x, y).RGBA()
			pix[idx] = uint8(r >> 8)
			pix[idx+1] = uint8(g >> 8)
			pix[idx+2] = uint8(bl >> 8)
			idx += 3
		}
	}
	return &rgbImg{W: w, H: h, Pix: pix}
}

func (im *rgbImg) at(x, y int) (uint8, uint8, uint8) {
	if x < 0 {
		x = 0
	} else if x >= im.W {
		x = im.W - 1
	}
	if y < 0 {
		y = 0
	} else if y >= im.H {
		y = im.H - 1
	}
	i := (y*im.W + x) * 3
	return im.Pix[i], im.Pix[i+1], im.Pix[i+2]
}

type gridCell struct {
	row, col      int
	cx0, cy0, cx1 int
	by0, by1      int
}
