package app

import (
	"fmt"
	"slices"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

const petSlotColumns = 6

func (a *nativeApp) petCardsShowEmptySlots() bool {
	return a.releaseConfig.ShowEmptyPetSlots && a.petsState.collection.mode == 0 && a.petsState.box != ""
}

// petSlotLayout derives occupancy from the unfiltered records. A count
// mismatch or an invalid position leaves the unassigned slots uncertain.
func (a *nativeApp) petSlotLayout(box petBoxInfo) ([]*nativePet, int) {
	slots := make([]*nativePet, box.Limit)
	placed := 0
	for i := range a.pets.Pets {
		pet := &a.pets.Pets[i]
		if pet.BoxName != box.Name || pet.BoxSlot <= 0 || pet.BoxSlot > len(slots) {
			continue
		}
		index := pet.BoxSlot - 1
		if slots[index] == nil {
			slots[index] = pet
			placed++
		}
	}
	return slots, max(0, max(box.Count, box.ReportedCount)-placed)
}

func (a *nativeApp) petSlotsGrid(slots []*nativePet, unresolved int, matches []nativePet, available float32) {
	width := available/petSlotColumns - petCardGap
	matching := make(map[string]bool, len(matches))
	for _, pet := range matches {
		matching[pet.GUID] = true
	}

	ui.Column().Style(s.Width(s.Fill), s.Gap(8)).Label("pet-cards-with-empty-slots").Children(func() {
		if unresolved > 0 {
			ui.Textf("有 %d 个占用位置无法从存档确认", unresolved).Style(s.FontSize(12), s.TextColor(a.pal.muted))
		}
		a.petsState.collection.topInset = 12
		reveal := slices.IndexFunc(slots, func(pet *nativePet) bool {
			return pet != nil && a.petsState.revealGUID != "" && pet.GUID == a.petsState.revealGUID
		})
		list := a.petsState.collection.render(len(slots), petCardGap, petCardMinWidth, width, petCardHeight, available, petSlotColumns, func(index int) {
			pet := slots[index]
			if pet == nil {
				a.petVacantSlot(index+1, unresolved > 0, width, petCardHeight)
				return
			}
			a.petCard(pet, width, petCardHeight, index+1, matching[pet.GUID])
		}, nil)
		if reveal >= 0 {
			list.Keep(func() []int { return []int{reveal / petSlotColumns} })
		}
	})
}

func (a *nativeApp) petVacantSlot(number int, uncertain bool, width, height float32) {
	status := "空位"
	if uncertain {
		status = "未知"
	}
	ui.Box().Style(s.Width(width), s.Height(height), s.NoShrink(true), s.Position(s.Relative),
		s.Background(a.pal.canvas), s.BorderWidth(1), s.BorderColor(a.pal.line), s.Radius(14),
		s.Align(s.Center), s.Justify(s.Center)).
		Label(fmt.Sprintf("%02d 号位 · %s", number, status)).Children(func() {
		a.petSlotNumber(number, a.pal.muted)
		if uncertain {
			ui.Text(status).Style(s.FontSize(12), s.TextColor(a.pal.muted))
			return
		}
		ui.Box().Style(s.Width(25), s.Height(25)).Draw(func(p *ui.Painter, r ui.Rect) {
			p.StrokeDashed(r, a.pal.muted, 5, 1)
		})
	})
}

func (a *nativeApp) petSlotNumber(number int, color s.Color) {
	ui.Textf("%02d", number).Style(s.Position(s.Absolute), s.Top(5), s.Left(7),
		s.FontSize(12), s.FontWeight(s.Bold), s.TextColor(color), s.ZIndex(1))
}
