package main

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

// 置顶按钮点击后必须立刻重绘成强调色，并把状态写进 window.json。
func TestTopBarPinRefreshesAndPersists(t *testing.T) {
	t.Setenv("LOCALAPPDATA", t.TempDir())
	app := newNativeApp(buildInfo{Version: "0.4.0", Display: "0.4.0"}, false)
	tt := ui.NewTester(func() { app.view() }, 1100, 700)
	tt.Frame()

	accentPixels := func() int {
		r, ok := tt.Find("窗口置顶")
		if !ok {
			t.Fatal("pin button not found")
		}
		img := tt.Image()
		count := 0
		for y := int(r.Y); y < int(r.Y+r.H); y++ {
			for x := int(r.X); x < int(r.X+r.W); x++ {
				c := img.RGBAAt(x, y)
				if c.R > 140 && int(c.R)-int(c.G) > 50 && int(c.R)-int(c.B) > 40 {
					count++
				}
			}
		}
		return count
	}

	if got := accentPixels(); got != 0 {
		t.Fatalf("pin starts highlighted (%d accent pixels), want 0", got)
	}
	if err := tt.Click("窗口置顶"); err != nil {
		t.Fatalf("click pin: %v", err)
	}
	tt.Frame()
	if !app.pinned {
		t.Fatal("pin state did not turn on")
	}
	if got := accentPixels(); got == 0 {
		t.Fatal("pin icon did not refresh to accent after click")
	}
	if !readAlwaysOnTop() {
		t.Fatal("pin state was not persisted to window.json")
	}

	if err := tt.Click("窗口置顶"); err != nil {
		t.Fatalf("click pin again: %v", err)
	}
	tt.Frame()
	if app.pinned {
		t.Fatal("pin state did not turn off")
	}
	if got := accentPixels(); got != 0 {
		t.Fatalf("pin icon stayed highlighted (%d accent pixels) after turning off", got)
	}
	if readAlwaysOnTop() {
		t.Fatal("pin off state was not persisted to window.json")
	}
}
