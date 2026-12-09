package app

import (
	"fmt"
	"slices"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func (a *nativeApp) petCardsShowEmptySlots() bool {
	return a.releaseConfig.ShowEmptyPetSlots && a.petsState.box != ""
}

// petSlotModeActive 表示这一次渲染真的走号位网格。号位网格只能把不命中的
// 卡片淡化，看起来像「筛不动」，所以只要有筛选条件就退回普通列表，只显示
// 命中卡片；清空条件再回到号位。搜索仍留在号位里淡化，保住位置对照。
func (a *nativeApp) petSlotModeActive() bool {
	if !a.petCardsShowEmptySlots() {
		return false
	}
	if a.petsState.release != "" || len(a.petsState.assignments) > 0 {
		return false
	}
	return a.petsState.filter.activeCount() == 0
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
	cols, width := petGridLayout(available)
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
		list := a.petsState.collection.render(len(slots), petCardGap, petCardMinWidth, width, petCardHeight, available, cols, func(index int) {
			pet := slots[index]
			if pet == nil {
				a.petVacantSlot(index+1, unresolved > 0, width, petCardHeight)
				return
			}
			a.petCard(pet, width, petCardHeight, index+1, matching[pet.GUID])
		})
		if reveal >= 0 {
			list.Keep(func() []int { return []int{reveal / cols} })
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
