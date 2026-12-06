package main

import (
	"container/list"

	"github.com/egoist/mygo/ui"
)

type thumbKey struct {
	Path string
	Size int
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
