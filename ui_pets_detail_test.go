package main

import (
	"fmt"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestPetElementTintMatchesMain(t *testing.T) {
	app := newNativeApp(buildInfo{Version: "0.4.0", Display: "0.4.0"}, false)
	light := map[string]string{
		"木": "#e1ebd5", "火": "#f2e1d4", "水": "#dfeaf1", "风": "#dcebe5",
		"冰": "#deedf0", "雷": "#eae1f3", "地": "#eee5d1", "光": "#f2ead1",
		"暗": "#e6e3ee", "无": "#e9ece7", "": "#e3ebe0",
	}
	for element, want := range light {
		if got := hexOf(t, app.petElementTint(element)); got != want {
			t.Errorf("%q tint = %s, want %s", element, got, want)
		}
	}

	app.dark = true
	dark := map[string]string{
		"木": "#263b34", "火": "#432d2c", "水": "#253745", "风": "#263b34",
		"冰": "#253745", "雷": "#382d48", "地": "#413728", "光": "#413728",
		"暗": "#382d48", "无": "#2e3230", "": "#2e2e36",
	}
	for element, want := range dark {
		if got := hexOf(t, app.petElementTint(element)); got != want {
			t.Errorf("dark %q tint = %s, want %s", element, got, want)
		}
	}
}

// 属性标签在详情头的 Column 里不能横向拉伸，只能占自己的方块。
func TestPetElementBadgeKeepsSquare(t *testing.T) {
	app := newNativeApp(buildInfo{Version: "0.4.0", Display: "0.4.0"}, false)
	tt := ui.NewTester(func() {
		ui.Column().Style(s.Width(200)).Children(func() {
			app.petElementBadge("光")
		})
	}, 200, 80)
	tt.Frame()
	r, ok := tt.Find("pet-element-badge")
	if !ok {
		t.Fatal("no element badge")
	}
	if r.W > 30 || r.H > 26 || r.W < 18 || r.H < 18 {
		t.Fatalf("element badge is %.1fx%.1f, want a 22x22 square", r.W, r.H)
	}
}

func hexOf(t *testing.T, c s.Color) string {
	t.Helper()
	return fmt.Sprintf("#%02x%02x%02x", c.R, c.G, c.B)
}
