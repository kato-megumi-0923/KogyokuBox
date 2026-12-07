package main

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

// 小屋左右箭头必须真的切屋并重建，不能只改状态。
func TestPetHouseArrowsSwitchBox(t *testing.T) {
	app := newNativeApp(buildInfo{Version: "0.4.0", Display: "0.4.0"}, false)
	app.loadLocalData()
	boxes := app.petBoxes()
	if len(boxes) < 2 {
		t.Skip("need at least two boxes")
	}
	tt := ui.NewTester(app.view, 1260, 900)

	app.petsState.box = boxes[0]
	app.petsState.boxReady = true
	tt.Frame()

	if err := tt.Click("›"); err != nil {
		t.Fatalf("click next: %v", err)
	}
	tt.Frame()
	if app.petsState.box != boxes[1] {
		t.Fatalf("next box=%q, want %q", app.petsState.box, boxes[1])
	}

	if err := tt.Click("‹"); err != nil {
		t.Fatalf("click prev: %v", err)
	}
	tt.Frame()
	if app.petsState.box != boxes[0] {
		t.Fatalf("prev box=%q, want %q", app.petsState.box, boxes[0])
	}

	// 全部小屋状态下，右箭头进入第一间，左箭头进入最后一间。
	app.petsState.box = ""
	app.invalidate()
	tt.Frame()
	if err := tt.Click("›"); err != nil {
		t.Fatalf("click next from all: %v", err)
	}
	tt.Frame()
	if app.petsState.box != boxes[0] {
		t.Fatalf("all -> next box=%q, want %q", app.petsState.box, boxes[0])
	}

	app.petsState.box = ""
	app.invalidate()
	tt.Frame()
	if err := tt.Click("‹"); err != nil {
		t.Fatalf("click prev from all: %v", err)
	}
	tt.Frame()
	if app.petsState.box != boxes[len(boxes)-1] {
		t.Fatalf("all -> prev box=%q, want %q", app.petsState.box, boxes[len(boxes)-1])
	}
}
