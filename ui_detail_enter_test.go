package main

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

func TestPanelEnterAnimation(t *testing.T) {
	app := newNativeApp(buildInfo{Version: "0.4.21", Display: "0.4.21"}, false)
	app.loadLocalData()
	tt := ui.NewTester(app.view, 1260, 900)
	tt.Frame()
	if app.panelIn == nil {
		t.Fatal("panel animation was not initialized")
	}
	if got := app.panelIn.Get(); got != 1 {
		t.Fatalf("panel starts at %v, want 1", got)
	}
	app.playPanelEnter()
	if got := app.panelIn.Get(); got != 0 {
		t.Fatalf("panel entrance starts at %v, want 0", got)
	}
	tt.Advance(100 * time.Millisecond)
	if got := app.panelIn.Get(); got <= 0 || got >= 1 {
		t.Fatalf("panel entrance is not in flight halfway, value=%v", got)
	}
	tt.Advance(200 * time.Millisecond)
	if got := app.panelIn.Get(); got != 1 {
		t.Fatalf("panel entrance did not settle, value=%v", got)
	}
}
