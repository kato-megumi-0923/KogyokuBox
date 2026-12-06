package main

import (
	"bytes"
	"container/list"
	"image"
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"

	"github.com/egoist/mygo/ui"
)

type thumbKey struct {
	Path  string
	Size  int
	Pixel bool
}

type thumbEntry struct {
	key     thumbKey
	bitmap  *ui.Bitmap
	bytes   int64
	element *list.Element
}

// thumbCache is a small decoded-image cache shared by every native page.
// Keys include the requested size so a 58px card never pins a 512px detail
// image, and the LRU budget keeps long scrolling from growing without bound.
type thumbCache struct {
	maxBytes int64
	used     int64
	entries  map[thumbKey]*thumbEntry
	lru      *list.List
	failed   map[thumbKey]bool
}

func newThumbCache(maxBytes int64) *thumbCache {
	return &thumbCache{
		maxBytes: maxBytes,
		entries:  map[thumbKey]*thumbEntry{},
		lru:      list.New(),
		failed:   map[thumbKey]bool{},
	}
}

func (t *thumbCache) bitmap(path string, size int) *ui.Bitmap {
	if path == "" {
		return nil
	}
	if size < 32 {
		size = 32
	}
	if size > 768 {
		size = 768
	}
	key := thumbKey{Path: path, Size: size}
	if entry, ok := t.entries[key]; ok {
		t.lru.MoveToFront(entry.element)
		return entry.bitmap
	}
	if t.failed[key] {
		return nil
	}
	raw, err := frontend.ReadFile(path)
	if err != nil {
		t.failed[key] = true
		return nil
	}
	bitmap, err := ui.DecodeBitmapScaled(raw, size)
	if err != nil {
		t.failed[key] = true
		return nil
	}
	return t.store(key, bitmap, size)
}

// pixelBitmap keeps pixel art crisp: it decodes the sprite once and samples
// its nearest pixel for every destination pixel, instead of letting the
// scaler average the source grid into a blurry thumbnail.
func (t *thumbCache) pixelBitmap(path string, size int) *ui.Bitmap {
	if path == "" {
		return nil
	}
	if size < 32 {
		size = 32
	}
	if size > 768 {
		size = 768
	}
	key := thumbKey{Path: path, Size: size, Pixel: true}
	if entry, ok := t.entries[key]; ok {
		t.lru.MoveToFront(entry.element)
		return entry.bitmap
	}
	if t.failed[key] {
		return nil
	}
	raw, err := frontend.ReadFile(path)
	if err != nil {
		t.failed[key] = true
		return nil
	}
	src, _, err := image.Decode(bytes.NewReader(raw))
	if err != nil {
		t.failed[key] = true
		return nil
	}
	b := src.Bounds()
	sw, sh := b.Dx(), b.Dy()
	dw, dh := size, size
	if sw >= sh {
		dh = size * sh / sw
	} else {
		dw = size * sw / sh
	}
	if dw < 1 {
		dw = 1
	}
	if dh < 1 {
		dh = 1
	}
	dst := image.NewNRGBA(image.Rect(0, 0, dw, dh))
	for y := 0; y < dh; y++ {
		sy := b.Min.Y + y*sh/dh
		for x := 0; x < dw; x++ {
			sx := b.Min.X + x*sw/dw
			dst.Set(x, y, src.At(sx, sy))
		}
	}
	return t.store(key, ui.NewBitmap(dst).Pixelated(), size)
}

func (t *thumbCache) store(key thumbKey, bitmap *ui.Bitmap, size int) *ui.Bitmap {
	bytes := int64(size) * int64(size) * 4
	entry := &thumbEntry{key: key, bitmap: bitmap, bytes: bytes}
	entry.element = t.lru.PushFront(key)
	t.entries[key] = entry
	t.used += bytes
	t.evict()
	return bitmap
}

func (t *thumbCache) evict() {
	for t.used > t.maxBytes && t.lru.Len() > 1 {
		back := t.lru.Back()
		key := back.Value.(thumbKey)
		entry := t.entries[key]
		if entry == nil {
			t.lru.Remove(back)
			continue
		}
		delete(t.entries, key)
		t.lru.Remove(back)
		t.used -= entry.bytes
	}
}
