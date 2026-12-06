package main

import (
	"fmt"
	"sort"
	"strings"

	"github.com/egoist/mygo/ui"
)

func (a *nativeApp) filteredPets() []nativePet {
	if a.pets == nil {
		return nil
	}
	query := strings.TrimSpace(a.petsState.query)
	out := make([]nativePet, 0, len(a.pets.Pets))
	for _, pet := range a.pets.Pets {
		if query != "" && !strings.Contains(pet.Name, query) {
			continue
		}
		out = append(out, pet)
	}
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].Grade != out[j].Grade {
			return out[i].Grade > out[j].Grade
		}
		return out[i].Name < out[j].Name
	})
	return out
}

func (a *nativeApp) petsPage(c *ui.Context) {
	ui.Column(c).Fill().Padding(14, 36, 22, 36).Gap(14).Children(func() {
		a.petsHeader(c)
		a.petsSummary(c)
		ui.Row(c).FillWidth().AlignItems(ui.Center).Children(func() {
			ui.Tabs(c, &a.petsState.tab, "仓库", "星结补漏").Width(190)
			ui.Box(c).Grow(1)
			ui.SearchField(c, &a.petsState.query).Width(260).Placeholder("搜索名称、编号")
		})
		if a.pets == nil {
			a.notice(c, "奇波数据没有载入。"+a.errorSuffix(a.petsErr))
			return
		}
		switch a.petsState.tab {
		case 1:
			a.starPage(c)
		default:
			pets := a.filteredPets()
			if len(pets) == 0 {
				a.emptyState(c, "没有匹配的奇波。")
				return
			}
			ui.GridView(c, &a.petsState.grid, len(pets), 246, 124, func(i int) {
				a.petCard(c, &pets[i])
			}).Gap(12).Grow(1)
		}
	})
}

func (a *nativeApp) petsHeader(c *ui.Context) {
	ui.Column(c).Gap(2).Children(func() {
		ui.Text(c, "我的奇波").FontSize(30).Bold().LineHeight(1.15)
		sub := "读自本地导出的奇波数据"
		if a.pets != nil {
			sub = fmt.Sprintf("共 %d 只 · %d 个物种 · %d 个小屋", a.pets.TotalPets, a.pets.UniqueSpecies, a.pets.BoxCount)
		}
		ui.Text(c, sub).FontSize(13).TextColor(a.pal.muted)
	})
}

func (a *nativeApp) petsSummary(c *ui.Context) {
	if a.pets == nil {
		return
	}
	locked := 0
	for _, pet := range a.pets.Pets {
		if pet.IsLock {
			locked++
		}
	}
	ui.Row(c).FillWidth().Gap(10).Children(func() {
		a.statCard(c, "个体", fmt.Sprint(a.pets.TotalPets), "只")
		a.statCard(c, "物种", fmt.Sprint(a.pets.UniqueSpecies), "种")
		a.statCard(c, "小屋", fmt.Sprint(a.pets.BoxCount), "间")
		a.statCard(c, "图鉴", fmt.Sprint(a.pets.PetCatalogCount), "只")
		a.statCard(c, "锁定", fmt.Sprint(locked), "只")
	})
}

func (a *nativeApp) petCard(c *ui.Context, pet *nativePet) {
	selected := a.petsState.selected == pet.GUID
	border := a.pal.line
	if selected {
		border = a.pal.accent
	}
	b := ui.ButtonBase(c).FillWidth().Height(116).Radius(14).Background(a.pal.paper).
		Border(1, border).Padding(0).AlignItems(ui.Stretch).Justify(ui.Start).Children(func() {
		ui.Row(c).Padding(11).Gap(11).AlignItems(ui.Start).Children(func() {
			a.image(c, a.petArt(pet.PetID), 58, 58, nativeInitial(pet.Name))
			ui.Column(c).Grow(1).MinWidth(0).Gap(3).Children(func() {
				ui.Row(c).FillWidth().Children(func() {
					ui.Text(c, pet.Name).FontSize(14).Bold().Ellipsis(pet.Name)
					ui.Box(c).Grow(1)
					ui.Text(c, "Lv."+fmt.Sprint(pet.Lv)).FontSize(11).TextColor(a.pal.muted).Margin(6, 0, 0, 0)
				})
				ui.Text(c, fmt.Sprintf("总评 %s · %s", nativeFloat(pet.Grade), gradeRankText(pet.GradeRank))).
					FontSize(11).TextColor(a.pal.muted)
				ui.Text(c, fmt.Sprintf("%s · 好感 %d", fallback(pet.BoxName, "未分小屋"), pet.FavorLV)).
					FontSize(10).TextColor(a.pal.muted).Ellipsis(pet.BoxName)
				if pet.IsLock {
					a.tag(c, "已锁定", true)
				}
			})
		})
	})
	if b.Hovered() && !selected {
		b.BorderColor(a.pal.muted)
	}
	if b.Clicked() {
		a.petsState.selected = pet.GUID
	}
}

func (a *nativeApp) starPage(c *ui.Context) {
	rows := []nativePetCatalog{}
	for _, entry := range a.pets.PetCatalog {
		if !entry.StarSoulDone {
			rows = append(rows, entry)
		}
	}
	if len(rows) == 0 {
		a.emptyState(c, "星结补漏没有待补条目。")
		return
	}
	ui.Column(c).Grow(1).Gap(6).Children(func() {
		ui.Text(c, fmt.Sprintf("待补 %d 个图鉴条目", len(rows))).FontSize(13).Bold()
		ui.List(c, &a.petsState.list, len(rows), func(i int) {
			entry := rows[i]
			item := a.catalogItemByID(fmt.Sprint(entry.PetID))
			name := "奇波 " + fmt.Sprint(entry.PetID)
			if item != nil {
				name = item.Name
			}
			ui.Row(c).FillWidth().Height(48).Padding(8, 10).Gap(10).AlignItems(ui.Center).Children(func() {
				a.image(c, func() string {
					if item != nil {
						return nativeCatalogArtPath(*item)
					}
					return ""
				}(), 32, 32, nativeInitial(name))
				ui.Text(c, name).FontSize(13).Bold().Grow(1)
				ui.Text(c, fmt.Sprintf("剩余 %d", entry.StarSoulRemaining)).FontSize(11).TextColor(a.pal.muted)
				ui.Text(c, fmt.Sprintf("已获得 %d", entry.ObtainCount)).FontSize(11).TextColor(a.pal.muted)
			})
		}).Grow(1)
	})
}

func (a *nativeApp) petArt(petID int) string {
	if item := a.catalogItemByID(fmt.Sprint(petID)); item != nil {
		return nativeCatalogArtPath(*item)
	}
	return ""
}

func (a *nativeApp) catalogItemByID(id string) *nativeCatalogItem {
	if a.catalog == nil {
		return nil
	}
	for i := range a.catalog.Items {
		if a.catalog.Items[i].ID == id {
			return &a.catalog.Items[i]
		}
	}
	return nil
}

func gradeRankText(rank int) string {
	if rank <= 0 {
		return "未评级"
	}
	return fmt.Sprintf("评级 %d", rank)
}
