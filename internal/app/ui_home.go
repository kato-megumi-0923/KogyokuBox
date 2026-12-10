package app

import (
	"fmt"
	"math"
	"sort"
	"strconv"
	"strings"
	"time"

	"kogyokubox/internal/ocr"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// 资料站暂无图标的料理（如蜂蜜松饼、金麦奶早餐）：画 main 同款盘子占位。
var iconDishEmpty = ui.MustParseSVG([]byte(`<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.5" stroke-linecap="round"><circle cx="12" cy="12" r="7.6"/><circle cx="12" cy="12" r="2.9"/></svg>`))

func cookMultText(mult float64) string {
	return cookTrimFloat(mult, 2)
}

func boolPtr(v bool) *bool {
	return &v
}

func (a *nativeApp) homePage() {
	detailMaxHeight := a.detailPanelMaxHeight()
	tabSig := ui.NewSignal(a.homeState.tab)
	ui.ScrollView().TrackScroll(a.scrollState("page:home")).Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
		ui.Column().Style(s.Width(s.Fill), s.Padding(0, 40, 48, 40), s.Gap(16)).Children(func() {
			a.homeHeader()
			ui.Dynamic(func() {
				_ = tabSig.Get()
				a.homeTabs(tabSig)
			})
			if a.homestead == nil {
				a.notice("烹饪数据没有载入。" + a.errorSuffix(a.homesteadErr))
				return
			}
			a.syncHomePlots()
			if !a.homeState.booted {
				a.homeState.booted = true
				if a.homeState.selected == "" {
					if rows := a.filteredCookingFoods(); len(rows) > 0 {
						a.homeState.selected = rows[0].Food.ID
						a.homeState.crafts = 10
					}
				}
			}
			a.innerSwap(tabSig, false, 0, func(tab int) {
				a.homeState.tab = tab
				switch tab {
				case 1:
					a.homeCrops()
				case 2:
					a.homeTrees()
				case 3:
					a.homePlan()
				default:
					a.homeIncome(detailMaxHeight)
				}
			})
		})
	})
	if a.homeState.productionOpen.Get() {
		a.productionDialog()
	}
}

func (a *nativeApp) homeHeader() {
	ui.Row().Style(s.Width(s.Fill), s.Align(s.End), s.Gap(24), s.Padding(8, 0, 0, 0)).Children(func() {
		ui.Column().Style(s.Grow(1), s.Gap(1)).Children(func() {
			sub := "本地数据 · 加载中…"
			if a.homestead != nil {
				sub = fmt.Sprintf("本地数据 · %d 料理 / %d 种子",
					a.homestead.Counts.Foods, a.homestead.Counts.Seeds)
			}
			ui.Text(sub).Style(s.FontSize(12), s.TextColor(a.pal.muted))
		})
		ui.Text("田地与科技只影响收益和作物；行情与特价在「推荐」页；库存统一在顶部「仓库」页看。").
			Style(s.Width(520), s.FontSize(12), s.TextColor(a.pal.muted), s.TextAlign(s.End), s.LineHeight(1.6))
	})
}

func (a *nativeApp) homeTabs(tabSig *ui.Signal[int]) {
	a.homeSegmentedPick(&a.homeState.tab, []string{"收益", "作物与种子", "果树", "推荐"}, func(index, old int) {
		if index > old {
			a.innerDirection = -1
		} else if index < old {
			a.innerDirection = 1
		}
		if index != 0 {
			a.homeState.selected = ""
		}
		a.homeState.tab = index
		a.scrollState("page:home").ScrollTo(0, 0)
		tabSig.Set(index)
	})
}

func (a *nativeApp) syncHomePlots() {
	normal := a.homeState.normal
	fertile := a.homeState.fertile
	if normal < 0 {
		normal = 0
	}
	if normal > 200 {
		normal = 200
	}
	if fertile < 0 {
		fertile = 0
	}
	if fertile > 200 {
		fertile = 200
	}
	if normal != a.homeState.normal || fertile != a.homeState.fertile {
		a.homeState.normal, a.homeState.fertile = normal, fertile
	}
	planHours := math.Round(a.homeState.planHours)
	if planHours < 1 {
		planHours = 1
	}
	if planHours > 48 {
		planHours = 48
	}
	if planHours != a.homeState.planHours {
		a.homeState.planHours = planHours
	}
	changed := false
	if int(normal) != a.settings.NormalPlots || int(fertile) != a.settings.FertilePlots {
		a.plotsFromSave = false
		a.settings.NormalPlots = int(normal)
		a.settings.FertilePlots = int(fertile)
		a.settings.PlotsSet = true
		changed = true
	}
	savedHours := a.settings.PlanHours
	if savedHours < 1 || savedHours > 48 {
		savedHours = 8
	}
	if int(planHours) != savedHours {
		a.settings.PlanHours = int(planHours)
		changed = true
	}
	if changed {
		a.saveCookSettings()
	}
}

func (a *nativeApp) saveCookSettings() {
	_ = (SettingsService{}).Save(a.settings)
	a.invalidateCook()
}

func cookTierValue(label string) int {
	label = strings.TrimSpace(label)
	if label == "" || label == "全部" {
		return 0
	}
	for _, r := range label {
		if r >= '1' && r <= '5' {
			return int(r - '0')
		}
	}
	return 0
}

func (a *nativeApp) filteredCookingFoods() []*cookFoodRow {
	rows := a.cookFoodRows()
	out := make([]*cookFoodRow, 0, len(rows))
	tier := cookTierValue(a.homeState.tier)
	query := strings.ToLower(strings.TrimSpace(a.homeState.query))
	for _, row := range rows {
		if row.CoinsPerPlotHour <= 0 {
			continue
		}
		if tier > 0 && row.Food.TierLevel != tier {
			continue
		}
		switch a.homeState.foodFilter {
		case 1:
			if !row.IsPureFarm {
				continue
			}
		case 2:
			if row.IsPureFarm {
				continue
			}
		case 3:
			if row.InventoryCraftable <= 0 {
				continue
			}
		}
		if query != "" {
			var hay []string
			hay = append(hay, row.Food.Name)
			for _, crop := range row.Crops {
				hay = append(hay, crop.Name)
			}
			for _, aux := range row.Aux {
				hay = append(hay, aux.Name)
			}
			hay = append(hay, row.Food.MarketTags...)
			if !strings.Contains(strings.ToLower(strings.Join(hay, " ")), query) {
				continue
			}
		}
		out = append(out, row)
	}
	key := a.homeState.sortKey
	desc := a.homeState.sortDesc
	value := func(row *cookFoodRow) float64 {
		switch key {
		case "effectivePrice":
			return row.EffectivePrice
		case "totalPlotHours":
			return row.TotalPlotHours
		case "cookSec":
			return row.CookSec
		case "inventoryCraftable":
			return row.InventoryCraftable
		case "valueMultiplier":
			return row.ValueMultiplier
		default:
			return row.CoinsPerPlotHour
		}
	}
	sort.SliceStable(out, func(i, j int) bool {
		if desc {
			return value(out[i]) > value(out[j])
		}
		return value(out[i]) < value(out[j])
	})
	return out
}

func (a *nativeApp) homeIncome(detailMaxHeight float32) {
	c := ui.Current()
	rows := a.filteredCookingFoods()
	var selected *cookFoodRow
	for _, row := range rows {
		if row.Food.ID == a.homeState.selected {
			selected = row
			break
		}
	}
	if a.homeState.selected != "" && selected == nil {
		a.homeState.selected = ""
	}
	width := c.Size().Get().Width
	detailWidth := width * 0.34
	if detailWidth < 320 {
		detailWidth = 320
	}
	if detailWidth > 420 {
		detailWidth = 420
	}
	stacked := width <= 900
	leftWidth := width - 80 - detailWidth - 14
	if selected == nil || stacked {
		leftWidth = width - 80
	}
	ui.Column().Style(s.Width(s.Fill), s.Gap(14)).Children(func() {
		a.homeParams()
		a.homeMetrics(rows, width-80, width)
		a.homeIncomeToolbar(detailWidth)
		if stacked {
			ui.Column().Style(s.Width(s.Fill), s.Gap(14)).Children(func() {
				a.foodTable(rows, leftWidth)
				if selected != nil {
					a.dishPanel(selected, leftWidth, detailMaxHeight, true)
				}
			})
		} else {
			ui.Row().Style(s.Width(s.Fill), s.Gap(14), s.Align(s.Start)).Children(func() {
				ui.Box().Style(s.Grow(1), s.MinWidth(0)).Children(func() {
					a.foodTable(rows, leftWidth)
				})
				if selected != nil {
					a.dishPanel(selected, detailWidth, detailMaxHeight, false)
				}
			})
		}
		ui.Text("售价按当前行情计算；全田估算取榜首料理满负荷，未扣种子成本，也未计加工瓶颈。").
			Style(s.FontSize(12), s.TextColor(a.pal.muted))
	})
}

func (a *nativeApp) homeParams() {
	ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(14), s.Padding(12, 16), s.Background(a.pal.paper), s.BorderWidth(1), s.BorderColor(a.pal.line), s.Radius(14), s.Wrap(true)).Children(func() {
		ui.Row().Style(s.Align(s.Center), s.Gap(6)).Children(func() {
			ui.Text("常规田").Style(s.FontSize(13), s.TextColor(a.pal.muted), s.NoWrap(true))
			a.numberField("normal", &a.homeState.normal, 0, 200, 52, 13, 30, 8, 4)
		})
		ui.Row().Style(s.Align(s.Center), s.Gap(6)).Children(func() {
			ui.Text("良田").Style(s.FontSize(13), s.TextColor(a.pal.muted), s.NoWrap(true))
			a.numberField("fertile", &a.homeState.fertile, 0, 200, 52, 13, 30, 8, 4)
		})
		b := motionButton().Style(s.Padding(7, 14), s.Radius(9), s.BorderWidth(1), s.BorderColor(a.pal.line), s.Background(a.pal.paper), s.Hover(s.BorderColor(a.pal.accent))).Children(func() {
			ui.Text("奇波与科技").Style(s.FontSize(13), s.TextColor(a.pal.ink))
		})
		b.OnClick(func() {
			a.openProduction()
		})
		ui.Text(a.productionSummary()).Style(s.FontSize(12), s.TextColor(a.pal.muted), s.Grow(1), s.TextAlign(s.End), s.NoWrap(true), s.Ellipsis(a.productionSummary()))
	})
}

func (a *nativeApp) numberField(key string, value *float64, lo, hi float64, width, fontSize, height, padX, padY float32) {
	if a.numText == nil {
		a.numText = map[string]string{}
		a.numLast = map[string]float64{}
	}
	text, seen := a.numText[key]
	last := a.numLast[key]
	if !seen || math.Abs(last-*value) > 1e-9 {
		text = strconv.FormatFloat(*value, 'f', -1, 64)
		a.numText[key] = text
		a.numLast[key] = *value
	}
	textSig := ui.NewSignal(text)
	input := ui.TextInput(textSig).Style(s.Width(width), s.MinWidth(width), s.NoShrink(true), s.Height(height), s.Padding(padY, padX), s.FontSize(fontSize), s.TextColor(a.pal.ink), s.Background(a.pal.canvas), s.BorderWidth(1), s.BorderColor(a.pal.line), s.Radius(7))
	input.OnChange(func() {
		current := textSig.Get()
		if raw := strings.TrimSpace(current); raw != "" {
			if v, err := strconv.ParseFloat(raw, 64); err == nil {
				if v < lo {
					v = lo
				}
				if v > hi {
					v = hi
				}
				*value = v
				a.numLast[key] = v
				a.numText[key] = current
				a.invalidate()
			}
		}
	})
	if !input.Focused() {
		a.numText[key] = strconv.FormatFloat(*value, 'f', -1, 64)
		a.numLast[key] = *value
	}
}

func (a *nativeApp) productionSummary() string {
	var bits []string
	if a.settings.FarmSpeedPct > 0 {
		bits = append(bits, fmt.Sprintf("作物成熟提速 %.0f%%", a.settings.FarmSpeedPct))
	}
	if a.settings.PlantPioneerPct > 0 {
		bits = append(bits, fmt.Sprintf("种植先锋 %.0f%%", a.settings.PlantPioneerPct))
	}
	if a.settings.WaterPioneerPct > 0 {
		bits = append(bits, fmt.Sprintf("浇水先锋 %.0f%%", a.settings.WaterPioneerPct))
	}
	if a.settings.WaterSpeedPct > 0 {
		bits = append(bits, fmt.Sprintf("浇水提速 %.0f%%", a.settings.WaterSpeedPct))
	}
	if a.settings.SeedSavePct > 0 {
		bits = append(bits, fmt.Sprintf("省种 %.0f%%", a.settings.SeedSavePct))
	}
	if a.settings.CraftSpeedPct > 0 {
		bits = append(bits, fmt.Sprintf("加工提速 %.0f%%", a.settings.CraftSpeedPct))
	}
	if a.settings.TechTool1 {
		bits = append(bits, "农具Ⅰ")
	}
	if a.settings.TechTool2 {
		bits = append(bits, "农具Ⅱ")
	}
	if a.settings.TechCookTool1 {
		bits = append(bits, "加工工具Ⅰ")
	}
	if a.settings.TechCookTool2 {
		bits = append(bits, "加工工具Ⅱ")
	}
	if a.settings.TechCookMaster {
		bits = append(bits, "料理达人")
	}
	if a.settings.TechSoilLevel > 0 {
		level := "Ⅰ"
		if a.settings.TechSoilLevel == 2 {
			level = "Ⅱ"
		}
		bits = append(bits, "土壤 "+level)
	}
	if len(bits) == 0 {
		return "奇波与科技：未加成"
	}
	return "奇波与科技：" + strings.Join(bits, " · ")
}

func (a *nativeApp) homeMetrics(rows []*cookFoodRow, contentWidth, windowWidth float32) {
	bestRate := 0.0
	bestName := ""
	for _, row := range rows {
		if row.CoinsPerPlotHour > bestRate {
			bestRate = row.CoinsPerPlotHour
			bestName = row.Food.Name
		}
	}
	total := a.settings.NormalPlots + a.settings.FertilePlots
	boosted := map[string]float64{}
	for tag, value := range a.settings.MarketBoosts {
		if value > 1 {
			boosted[tag] = value
		}
	}
	hint := "没有行情加成"
	if len(boosted) > 0 {
		var tags []string
		for tag, value := range boosted {
			tags = append(tags, fmt.Sprintf("%s ×%s", tag, cookMultText(value)))
		}
		sort.Strings(tags)
		hint = strings.Join(tags, " · ")
	}
	mode := "今日实价"
	switch a.homeState.marketMode {
	case 1:
		mode = "明日预估"
	case 2:
		mode = "手动倍率"
	}
	source := ""
	if a.plotsFromSave {
		source = " · 读自存档"
	}
	bestRateText := "—"
	allRateText := "—"
	if bestRate > 0 {
		bestRateText = fmt.Sprintf("%.1f 币/田·时", bestRate)
		allRateText = fmt.Sprintf("%s 币/时", a.fmtCount(math.Round(bestRate*float64(total))))
	}
	plotNote := fmt.Sprintf("按 %d 块田（常规 %d + 良田 %d）%s", total, a.settings.NormalPlots, a.settings.FertilePlots, source)
	renderPlanHoursCard := func(w float32) {
		ui.Box().Style(s.Width(w), s.NoShrink(true), s.Height(s.Fill)).Children(func() {
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(14, 16), s.Gap(6), s.Background(a.pal.paper), s.BorderWidth(1), s.BorderColor(a.pal.line), s.Radius(14)).Children(func() {
				ui.Text("计划时长").Style(s.FontSize(12), s.TextColor(a.pal.muted), s.NoWrap(true))
				ui.Row().Style(s.Align(s.Center), s.Gap(6)).Children(func() {
					ui.Box().Style(s.Width(70), s.NoShrink(true)).Children(func() {
						a.numberField("metricHours", &a.homeState.planHours, 1, 48, 62, 16, 26, 6, 2)
					})
					ui.Text("小时").Style(s.FontSize(12), s.TextColor(a.pal.muted))
				})
				ui.Text("用于推荐排田").Style(s.FontSize(12), s.TextColor(a.pal.muted), s.NoWrap(true))
			})
		})
	}
	if windowWidth <= 1180 {
		halfWidth := (contentWidth - 12) / 2
		if halfWidth < 160 {
			halfWidth = 160
		}
		ui.Column().Style(s.Width(s.Fill), s.Margin(1, 0, 8, 0), s.Gap(12)).Children(func() {
			ui.Row().Style(s.Width(s.Fill), s.Height(99), s.Gap(12), s.Align(s.Stretch)).Children(func() {
				a.homeMetric("榜首单田收益", bestRateText, bestName, halfWidth)
				a.homeMetric("全田满负荷估算", allRateText, plotNote, halfWidth)
			})
			ui.Row().Style(s.Width(s.Fill), s.Height(99), s.Gap(12), s.Align(s.Stretch)).Children(func() {
				a.homeMetric("行情模式", mode, hint, halfWidth)
				renderPlanHoursCard(halfWidth)
			})
		})
		return
	}
	metricWidth := (contentWidth - 36) / 4
	if metricWidth < 160 {
		metricWidth = 160
	}
	ui.Row().Style(s.Width(s.Fill), s.Height(99), s.Margin(1, 0, 8, 0), s.Gap(12), s.Align(s.Stretch)).Children(func() {
		a.homeMetric("榜首单田收益", bestRateText, bestName, metricWidth)
		a.homeMetric("全田满负荷估算", allRateText, plotNote, metricWidth)
		a.homeMetric("行情模式", mode, hint, metricWidth)
		renderPlanHoursCard(metricWidth)
	})
}

func (a *nativeApp) homeMetric(label, value, sub string, width float32) {
	ui.Box().Style(s.Width(width), s.NoShrink(true), s.Height(s.Fill)).Children(func() {
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(14, 16), s.Gap(6), s.Background(a.pal.paper), s.BorderWidth(1), s.BorderColor(a.pal.line), s.Radius(14)).Children(func() {
			ui.Text(label).Style(s.FontSize(12), s.TextColor(a.pal.muted), s.NoWrap(true))
			ui.Text(value).Style(s.FontSize(21), s.FontWeight(s.Bold), s.NoWrap(true), s.Ellipsis(value))
			ui.Text(fallback(sub, " ")).Style(s.FontSize(12), s.TextColor(a.pal.muted), s.NoWrap(true), s.Ellipsis(sub), s.MaxWidth(280))
		})
	})
}

func (a *nativeApp) homeIncomeToolbar(rightWidth float32) {
	ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(12)).Children(func() {
		ui.Row().Style(s.Gap(6)).Children(func() {
			for i, label := range []string{"全部料理", "纯种植", "含辅助料", "库存可做"} {
				index := i
				a.cookChip(label, a.homeState.foodFilter == index, func() {
					a.homeState.foodFilter = index
					a.invalidate()
				})
			}
		})
		ui.Box().Style(s.Grow(1))
		ui.Row().Style(s.Width(rightWidth), s.Align(s.Center), s.Gap(8)).Children(func() {
			ui.Text("品阶").Style(s.FontSize(13), s.TextColor(a.pal.muted), s.NoWrap(true))
			a.incomeTierSelect()
			querySig := ui.NewSignal(a.homeState.query)
			a.searchField("搜索料理名、原料或行情标签", querySig, s.Grow(1), s.MinWidth(0), s.Height(38))
			ui.Effect(func() {
				if v := querySig.Get(); v != a.homeState.query {
					a.homeState.query = v
					a.invalidateSearch("搜索料理名、原料或行情标签")
				}
			})

		})
	})
}

// incomeTierSelect 是收益页的品阶下拉：沿用我的奇波工具条的下拉尺寸与菜单。
func (a *nativeApp) incomeTierSelect() {
	options := []string{"全部", "普通 · 1星", "优质 · 2星", "卓越 · 3星", "完美 · 4星", "臻品 · 5星"}
	a.petSelectMenu(a.homeState.tier, options, petSelectConfig{
		Width:  petSelectButtonWidth(a.homeState.tier, 13, 11, 62, 0),
		Height: 38,
		Active: a.homeState.tier != "" && a.homeState.tier != "全部",
	}, func(v string) {
		a.homeState.tier = v
		a.invalidate()
	})
}

func (a *nativeApp) cookChip(label string, selected bool, action func()) {
	background := a.pal.paper
	border := a.pal.line
	color := a.pal.muted
	chipAttrs := []s.Attr{s.Padding(5, 11), s.Radius(999), s.BorderWidth(1), s.Position(s.Relative)}
	if selected {
		background = s.RGBA(0, 0, 0, 0)
		border = s.RGBA(0, 0, 0, 0)
		color = a.pal.accent
	} else {
		chipAttrs = append(chipAttrs, s.Hover(s.Background(a.pal.hover), s.BorderColor(mixColor(a.pal.muted, a.pal.line, 0.45))))
	}
	chipAttrs = append(chipAttrs, s.Background(background), s.BorderColor(border))
	b := motionButton().Style(chipAttrs...).Children(func() {
		if selected {
			a.selectionPill("cook-grade", 999, a.pal.accentSoft, selectionPillMotion, s.BorderWidth(1), s.BorderColor(a.pal.accent))
		}
		labelAttrs := []s.Attr{s.Position(s.Relative), s.ZIndex(1), s.FontSize(12.5), s.TextColor(color), s.NoWrap(true)}
		if selected {
			labelAttrs = append(labelAttrs, s.FontWeight(s.Bold))
		}
		ui.Text(label).Style(labelAttrs...)
	})
	b.OnClick(func() {
		action()
	})
}

func borderBottom(last bool) float32 {
	if last {
		return 0
	}
	return 1
}

// foodTable 是收益榜：七列，表头可点排序。
func (a *nativeApp) foodTable(rows []*cookFoodRow, width float32) {
	nameWidth := width * 0.36
	if nameWidth < 230 {
		nameWidth = 230
	}
	priceWidth := width * 0.09
	plotWidth := width * 0.10
	rateWidth := width * 0.10
	cookWidth := width * 0.11
	stockWidth := width * 0.12
	liftWidth := width - nameWidth - priceWidth - plotWidth - rateWidth - cookWidth - stockWidth
	if liftWidth < 60 {
		liftWidth = 60
	}
	ui.Column().Style(s.Width(s.Fill), s.Background(a.pal.paper), s.BorderWidth(1), s.BorderColor(a.pal.line), s.Radius(14), s.Overflow(s.Clip)).Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Height(38), s.Position(s.Sticky), s.Top(0), s.ZIndex(1), s.Align(s.Center), s.Background(a.pal.paper), s.BorderColor(a.pal.line), s.BorderWidth(0, 0, 1, 0)).Children(func() {
			a.sortHeader("料理", nameWidth, false, "")
			a.sortHeader("售价", priceWidth, true, "effectivePrice")
			a.sortHeader("田·时 / 份", plotWidth, true, "totalPlotHours")
			a.sortHeader("币 / 田·时", rateWidth, true, "coinsPerPlotHour")
			a.sortHeader("烹饪耗时", cookWidth, true, "cookSec")
			a.sortHeader("库存可做", stockWidth, true, "inventoryCraftable")
			a.sortHeader("加工增值", liftWidth, true, "valueMultiplier")
		})
		if len(rows) == 0 {
			ui.Text("没有匹配的料理，换个关键词或筛选条件。").Style(s.FontSize(12.5), s.TextColor(a.pal.muted), s.Width(s.Fill), s.TextAlign(s.Center), s.Padding(12, 14))
			return
		}
		ui.Column().Style(s.Width(s.Fill)).Children(func() {
			for i, row := range rows {
				a.foodRow(row, nameWidth, priceWidth, plotWidth, rateWidth, cookWidth, stockWidth, liftWidth, i == len(rows)-1)
			}
		})
	})
}

func (a *nativeApp) sortHeader(label string, width float32, right bool, key string) {
	text := label
	if key != "" && a.homeState.sortKey == key {
		if a.homeState.sortDesc {
			text = strings.TrimSuffix(strings.TrimSuffix(label, " ↑"), " ↓") + " ↓"
		} else {
			text = strings.TrimSuffix(strings.TrimSuffix(label, " ↑"), " ↓") + " ↑"
		}
	}
	align := s.Start
	if right {
		align = s.End
	}
	if key == "" {
		ui.Row().Style(s.Width(width), s.Padding(10, 14), s.Align(s.Center), s.Justify(align)).Children(func() {
			ui.Text(text).Style(s.FontSize(12), s.FontWeight(s.Bold), s.TextColor(a.pal.muted), s.NoWrap(true))
		})
		return
	}
	b := ui.ButtonBase().Style(s.Width(width), s.Padding(10, 14), s.Align(s.Center), s.Justify(align), s.Cursor(s.CursorPointer)).Children(func() {
		ui.Text(text).Style(s.FontSize(12), s.FontWeight(s.Bold), s.TextColor(a.pal.muted), s.NoWrap(true), s.Hover(s.TextColor(a.pal.accent)))
	})
	b.OnClick(func() {
		if a.homeState.sortKey == key {
			a.homeState.sortDesc = !a.homeState.sortDesc
		} else {
			a.homeState.sortKey = key
			a.homeState.sortDesc = true
		}
		a.invalidate()
	})
}

func (a *nativeApp) foodRow(row *cookFoodRow, nameWidth, priceWidth, plotWidth, rateWidth, cookWidth, stockWidth, liftWidth float32, last bool) {
	selected := a.homeState.selected == row.Food.ID
	background := a.pal.paper
	if selected {
		background = mixColor(a.pal.accentSoft, a.pal.paper, 0.7)
	}
	b := ui.ButtonBase().Style(s.Width(s.Fill), s.Padding(0), s.Background(background), s.BorderColor(a.pal.line), s.Align(s.Stretch), s.Justify(s.Start), s.BorderWidth(0, 0, borderBottom(last), 0), s.Hover(s.Background(mixColor(a.pal.accentSoft, a.pal.paper, 0.55)))).Children(func() {
		ui.Box().Style(s.Width(nameWidth), s.Padding(11, 14), s.Overflow(s.Clip)).Children(func() {
			ui.Row().Style(s.Gap(10), s.Align(s.Center)).Children(func() {
				a.dishThumb(row.Food.Image, row.Food.Name, 38, 10)
				ui.Column().Style(s.MinWidth(0), s.Gap(3)).Children(func() {
					nameColor := a.pal.ink
					if selected {
						nameColor = a.pal.accent
					}
					ui.Text(row.Food.Name).Style(s.FontSize(13), s.FontWeight(s.Bold), s.TextColor(nameColor), s.Ellipsis(row.Food.Name))
					ui.Row().Style(s.Gap(6)).Children(func() {
						ui.Text(cookTierLabel(row.Food.TierLevel)).Style(s.FontSize(11), s.TextColor(a.pal.muted), s.Padding(1, 7), s.Radius(999), s.Background(a.pal.canvas))
						if row.MarketMult > 1 {
							tag := "行情"
							if row.MatchedTag != "" {
								tag = row.MatchedTag
							}
							ui.Textf("%s 行情 ×%s", tag, cookMultText(row.MarketMult)).Style(s.FontSize(11), s.TextColor(a.pal.warn), s.Padding(1, 7), s.Radius(999), s.Background(a.pal.warnSoft))
						}
					})
				})
			})
		})
		ui.Box().Style(s.Width(priceWidth), s.Padding(11, 14), s.Align(s.End)).Children(func() {
			ui.Column().Style(s.Width(s.Fill), s.Gap(2)).Children(func() {
				ui.Text(a.fmtCount(row.EffectivePrice)).Style(s.FontSize(13), s.FontWeight(s.Bold), s.TextAlign(s.End))
				if row.MarketMult > 1 {
					ui.Text("原 "+a.fmtCount(row.Food.SellPrice)).Style(s.FontSize(11), s.TextColor(a.pal.muted), s.TextAlign(s.End), s.NoWrap(true))
				}
			})
		})
		ui.Box().Style(s.Width(plotWidth), s.Padding(11, 14), s.Align(s.End)).Children(func() {
			ui.Text(cookPlotHoursText(row.TotalPlotHours)).Style(s.FontSize(13), s.TextAlign(s.End), s.NoWrap(true))
		})
		ui.Box().Style(s.Width(rateWidth), s.Padding(11, 14), s.Align(s.End)).Children(func() {
			attrs := []s.Attr{s.FontSize(13), s.FontWeight(s.Bold), s.TextAlign(s.End), s.NoWrap(true)}
			if row.CoinsPerPlotHour > 0 {
				attrs = append(attrs, s.TextColor(a.pal.accent))
			}
			ui.Textf("%.1f", row.CoinsPerPlotHour).Style(attrs...)
		})
		ui.Box().Style(s.Width(cookWidth), s.Padding(11, 14), s.Align(s.End)).Children(func() {
			ui.Text(cookDurationText(row.CookSec)).Style(s.FontSize(13), s.TextAlign(s.End), s.NoWrap(true))
		})
		ui.Box().Style(s.Width(stockWidth), s.Padding(11, 14), s.Align(s.End)).Children(func() {
			ui.Column().Style(s.Width(s.Fill), s.Gap(2)).Children(func() {
				if row.InventoryCraftable > 0 {
					ui.Textf("%s 份", a.fmtCount(row.InventoryCraftable)).Style(s.FontSize(13), s.TextAlign(s.End))
					ui.Text(a.fmtCount(row.InventoryValue)+" 币").Style(s.FontSize(11), s.TextColor(a.pal.muted), s.TextAlign(s.End))
				} else {
					ui.Text("—").Style(s.FontSize(13), s.TextColor(a.pal.muted), s.TextAlign(s.End))
				}
			})
		})
		ui.Box().Style(s.Width(liftWidth), s.Padding(11, 14), s.Align(s.End)).Children(func() {
			value := "—"
			if row.ValueMultiplier > 0 {
				value = fmt.Sprintf("%.2f×", row.ValueMultiplier)
			}
			ui.Text(value).Style(s.FontSize(13), s.TextAlign(s.End), s.NoWrap(true))
		})
	})
	b.OnClick(func() {
		changed := a.homeState.selected != row.Food.ID
		a.homeState.selected = row.Food.ID
		a.homeState.crafts = 10
		a.homeState.deduct = true
		if changed {
			a.playPanelEnter()
		}
		a.invalidate()
	})
	if a.homeState.revealDishID == row.Food.ID {
		a.homeState.revealDishID = ""
		b.ScrollIntoView(ui.ScrollIntoViewOptions{Align: s.Center, Animation: &ui.Smooth})
	}
}

func cookPlotHoursText(hours float64) string {
	if math.IsNaN(hours) || math.IsInf(hours, 0) || hours <= 0 {
		return "—"
	}
	if hours < 1 {
		return fmt.Sprintf("%s 田·分", cookTrimFloat(hours*60, 1))
	}
	return fmt.Sprintf("%s 田·时", cookTrimFloat(hours, 2))
}

func cookDurationText(seconds float64) string {
	if math.IsNaN(seconds) || math.IsInf(seconds, 0) || seconds <= 0 {
		return "—"
	}
	if seconds < 60 {
		return fmt.Sprintf("%.0f秒", seconds)
	}
	minutes := seconds / 60
	if minutes < 60 {
		return fmt.Sprintf("%s分", cookTrimFloat(minutes, 1))
	}
	return fmt.Sprintf("%s时", cookTrimFloat(minutes/60, 2))
}

func cookTrimFloat(value float64, digits int) string {
	formatted := fmt.Sprintf("%.*f", digits, value)
	formatted = strings.TrimRight(formatted, "0")
	formatted = strings.TrimRight(formatted, ".")
	if formatted == "" || formatted == "-" {
		return "0"
	}
	return formatted
}

// dishPanel 是收益页右侧的料理详情，和加工页详情同一套版式习惯。
func (a *nativeApp) dishPanel(row *cookFoodRow, width, maxHeight float32, stacked bool) {
	ui.Shortcut(0, ui.KeyEscape, func() {
		if a.page.Peek() == nativePageHome && a.homeState.selected != "" &&
			!a.homeState.productionOpen.Peek() && !a.settingsOpen.Peek() {
			a.homeState.selected = ""
			a.invalidate()
		}
	})
	detailKey := "home-detail:empty"
	if row != nil {
		detailKey = "home-detail:" + row.Food.ID
	}
	panelAttrs := []s.Attr{
		s.Width(width),
		s.Background(a.pal.paper),
		s.BorderWidth(1),
		s.BorderColor(a.pal.line),
		s.Radius(16),
		s.Overflow(s.Clip),
		a.panelEnterStyle(),
	}
	if !stacked {
		panelAttrs = append(panelAttrs, s.MaxHeight(maxHeight), s.Position(s.Sticky), s.Top(12))
	}
	ui.Column().Style(panelAttrs...).Label("home-detail-panel").Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Padding(12, 16), s.Align(s.Center), s.BorderColor(a.pal.line), s.BorderWidth(0, 0, 1, 0)).Children(func() {
			ui.Text("料理详情").Style(s.FontSize(12), s.TextColor(a.pal.muted))
			ui.Box().Style(s.Grow(1))
			a.detailCloseButton(func() {
				a.homeState.selected = ""
				a.invalidate()
			})
		})
		body := func() {
			ui.Column().Style(s.Width(s.Fill), s.NoShrink(true), s.Padding(14, 16, 18, 16), s.Gap(12)).Children(func() {
				a.dishHero(row)
				a.dishFlags(row)
				a.dishInfoSection(row)
				a.dishCraftSection(row)
				a.dishMaterialSection(row)
				a.dishShortageSection(row)
			})
		}
		if stacked {
			body()
		} else {
			ui.ScrollView().TrackScroll(a.scrollState(detailKey)).Style(s.Width(s.Fill), s.Grow(1), s.MinHeight(0)).Children(body)
		}
	})
}

func (a *nativeApp) dishHero(row *cookFoodRow) {
	ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(12), s.Padding(14, 16), s.MinHeight(120), s.Background(a.pal.accentSoft), s.Radius(14)).Children(func() {
		ui.Column().Style(s.Grow(1), s.MinWidth(0)).Children(func() {
			ui.Text("料理 · "+cookTierLabel(row.Food.TierLevel)).Style(s.FontSize(11), s.FontWeight(s.Bold), s.TextColor(a.pal.accent))
			ui.Text(row.Food.Name).Style(s.FontSize(19), s.FontWeight(s.Bold), s.LineHeight(1.3), s.Margin(4, 0, 5, 0))
			meta := fmt.Sprintf("售价 %s 币", a.fmtCount(row.EffectivePrice))
			if row.MarketMult > 1 {
				meta = fmt.Sprintf("售价 %s 币 · 原价 %s 币", a.fmtCount(row.EffectivePrice), a.fmtCount(row.BasePrice))
			}
			ui.Text(meta).Style(s.FontSize(12), s.TextColor(a.pal.muted), s.Margin(0, 0, 8, 0))
			ui.Row().Style(s.Wrap(true), s.Gap(5)).Children(func() {
				if row.MarketMult > 1 {
					tag := "行情"
					if row.MatchedTag != "" {
						tag = row.MatchedTag
					}
					ui.Textf("%s ×%s", tag, cookMultText(row.MarketMult)).Style(s.FontSize(11), s.FontWeight(s.Bold), s.TextColor(a.pal.accent), s.Padding(1, 7), s.Radius(999), s.Background(mixColor(a.pal.paper, a.pal.accentSoft, 0.72)))
				}
				label := "含辅料"
				if row.IsPureFarm {
					label = "纯种植"
				}
				ui.Text(label).Style(s.FontSize(11), s.FontWeight(s.Bold), s.TextColor(a.pal.accent), s.Padding(1, 7), s.Radius(999), s.Background(mixColor(a.pal.paper, a.pal.accentSoft, 0.72)))
			})
		})
		if imgPath := nativeDataImagePath(row.Food.Image); imgPath != "" {
			ui.Box().Style(s.Width(92), s.Height(92), s.NoShrink(true)).Children(func() {
				a.image(imgPath, 92, 92, "")
			})
		} else {
			a.dishPlaceholder(92, 14, 40)
		}
	})
}

func (a *nativeApp) dishThumb(path, name string, size, radius float32) {
	if imgPath := nativeDataImagePath(path); imgPath != "" {
		ui.Box().Style(s.Width(size), s.Height(size), s.Background(a.pal.canvas), s.Radius(radius), s.Overflow(s.Clip)).Children(func() {
			a.image(imgPath, size, size, "")
		})
		return
	}
	a.dishPlaceholder(size, radius, 22)
}

func (a *nativeApp) dishPlaceholder(size, radius, iconSize float32) {
	ui.Row().Style(
		s.Width(size), s.Height(size), s.NoShrink(true),
		s.Align(s.Center), s.Justify(s.Center),
		s.Background(a.pal.canvas), s.BorderWidth(1), s.BorderColor(a.pal.line), s.Radius(radius),
	).Tooltip("资料站暂无图标").Children(func() {
		ui.Icon(iconDishEmpty).Style(s.Width(iconSize), s.Height(iconSize), s.TextColor(mixColor(a.pal.muted, a.pal.line, 0.55)))
	})
}

func (a *nativeApp) dishFlags(row *cookFoodRow) {
	ui.Row().Style(s.Width(s.Fill), s.Wrap(true), s.Gap(6)).Children(func() {
		a.dishFlag("每块\u00a0", fmt.Sprintf("%.1f", row.CoinsPerPlotHour), "\u00a0币/田·时")
		if row.ValueMultiplier > 0 {
			a.dishFlag("加工增值\u00a0", fmt.Sprintf("%.2f×", row.ValueMultiplier), "")
		}
		if row.InventoryCraftable > 0 {
			a.dishFlag("库存可做\u00a0", a.fmtCount(row.InventoryCraftable), "\u00a0份")
		} else {
			a.dishFlag("库存不足一份", "", "")
		}
	})
}

func (a *nativeApp) dishFlag(label, value, suffix string) {
	ui.Row().Style(s.Align(s.Center), s.Padding(2, 9), s.Radius(7), s.Background(a.pal.canvas)).Children(func() {
		ui.Text(label).Style(s.FontSize(11.5), s.TextColor(a.pal.muted))
		if value != "" {
			ui.Text(value).Style(s.FontSize(11.5), s.FontWeight(s.Bold), s.TextColor(a.pal.ink))
		}
		if suffix != "" {
			ui.Text(suffix).Style(s.FontSize(11.5), s.TextColor(a.pal.muted))
		}
	})
}

func (a *nativeApp) dishInfoSection(row *cookFoodRow) {
	plan := a.recipePlan(row.Food.ID, 1, false)
	ui.Column().Style(s.Width(s.Fill), s.Gap(8)).Children(func() {
		ui.Text("烹制参数").Style(s.FontSize(13), s.FontWeight(s.Bold), s.TextColor(a.pal.accent))
		info := [][2]string{
			{"售价", a.fmtCount(row.EffectivePrice) + " 币"},
		}
		if row.MarketMult > 1 {
			info = append(info, [2]string{"原价", a.fmtCount(row.BasePrice) + " 币"})
		}
		info = append(info,
			[2]string{"单份耗田", cookPlotHoursText(row.TotalPlotHours)},
			[2]string{"烹饪耗时", cookDurationText(row.CookSec)},
		)
		materials := "无配方数据"
		if plan != nil {
			materials = fmt.Sprintf("%d 种", len(plan.Rows))
		}
		info = append(info, [2]string{"配方材料", materials})
		var crops []string
		for _, crop := range row.Crops {
			crops = append(crops, crop.Name)
		}
		for i := 0; i < len(info); i += 2 {
			begin := i
			ui.Row().Style(s.Width(s.Fill), s.Gap(14)).Children(func() {
				for j := begin; j < begin+2 && j < len(info); j++ {
					a.dishInfoCell(info[j][0], info[j][1])
				}
			})
		}
		a.dishInfoWide("主料", fallback(strings.Join(crops, " · "), "—"))
	})
}

func (a *nativeApp) dishInfoCell(label, value string) {
	ui.Box().Style(s.Grow(1), s.MinWidth(0)).Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(8), s.Padding(7, 0), s.BorderColor(a.pal.line), s.BorderWidth(0, 0, 1, 0)).Children(func() {
			ui.Text(label).Style(s.Width(72), s.FontSize(12), s.TextColor(a.pal.muted), s.NoWrap(true))
			ui.Text(value).Style(s.Grow(1), s.FontSize(13))
		})
	})
}

func (a *nativeApp) dishInfoWide(label, value string) {
	ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(8), s.Padding(7, 0), s.BorderColor(a.pal.line), s.BorderWidth(0, 0, 1, 0)).Children(func() {
		ui.Text(label).Style(s.Width(72), s.FontSize(12), s.TextColor(a.pal.muted), s.NoWrap(true))
		ui.Text(value).Style(s.Grow(1), s.FontSize(13))
	})
}

func (a *nativeApp) dishCraftSection(row *cookFoodRow) {
	ui.Column().Style(s.Width(s.Fill), s.Gap(8)).Children(func() {
		ui.Text("制作份数").Style(s.FontSize(13), s.FontWeight(s.Bold), s.TextColor(a.pal.accent))
		ui.Row().Style(s.Width(s.Fill), s.Padding(10, 12), s.Gap(14), s.Background(a.pal.paper), s.BorderWidth(1), s.BorderColor(a.pal.line), s.Radius(14), s.Align(s.Center), s.Wrap(true)).Children(func() {
			ui.Row().Style(s.Align(s.Center), s.Gap(6)).Children(func() {
				ui.Text("份数").Style(s.FontSize(13), s.TextColor(a.pal.muted), s.NoWrap(true))
				ui.Box().Style(s.Width(60), s.NoShrink(true)).Children(func() {
					a.numberField("crafts", &a.homeState.crafts, 1, 999, 52, 13, 30, 8, 4)
				})
			})
			deductSig := ui.NewSignal(a.homeState.deduct)
			ui.Checkbox(deductSig, "抵扣库存")
			ui.Effect(func() {
				if v := deductSig.Get(); v != a.homeState.deduct {
					a.homeState.deduct = v
					a.invalidate()
				}
			})
			ui.Textf("合计 %s · %s 币", cookPlotHoursText(row.TotalPlotHours*a.homeState.crafts),
				a.fmtCount(row.EffectivePrice*a.homeState.crafts)).Style(s.Grow(1), s.FontSize(12), s.TextColor(a.pal.muted), s.TextAlign(s.End), s.NoWrap(true))
		})
	})
}

func (a *nativeApp) dishMaterialSection(row *cookFoodRow) {
	plan := a.recipePlan(row.Food.ID, a.homeState.crafts, a.homeState.deduct)
	ui.Column().Style(s.Width(s.Fill), s.Gap(8)).Children(func() {
		ui.Text("配方材料").Style(s.FontSize(13), s.FontWeight(s.Bold), s.TextColor(a.pal.accent))
		if plan == nil {
			ui.Text("这个料理没有配方数据。").Style(s.FontSize(12), s.TextColor(a.pal.muted))
			return
		}
		ui.Column().Style(s.Width(s.Fill), s.BorderWidth(1), s.BorderColor(a.pal.line), s.Radius(14), s.Overflow(s.Clip)).Children(func() {
			ui.Row().Style(s.Width(s.Fill), s.Height(38), s.Align(s.Center), s.Background(a.pal.paper), s.BorderColor(a.pal.line), s.BorderWidth(0, 0, 1, 0)).Children(func() {
				a.dishHeadCell("材料", 46, false)
				a.dishHeadCell("需要", 18, true)
				a.dishHeadCell("库存", 18, true)
				a.dishHeadCell("还缺", 18, true)
			})
			for i, item := range plan.Rows {
				need := item.Qty
				stock := 0.0
				missing := 0.0
				if a.homeState.deduct {
					for _, req := range row.Food.Recipes[0].Required {
						if req.Name == item.Name {
							stock = a.cookStock[req.ID]
							break
						}
					}
					missing = math.Max(0, need-stock)
				}
				tip, onJump := a.dishMaterialJump(item.Name)
				a.dishTableRow(i == len(plan.Rows)-1, tip, onJump, func() {
					a.dishCell(item.Name, 46, false)
					a.dishCell(cookFmtQty(need), 18, true)
					stockText := "—"
					if a.homeState.deduct {
						stockText = cookFmtQty(stock)
					}
					a.dishCell(stockText, 18, true)
					missingText := "—"
					if a.homeState.deduct && missing > 0 {
						missingText = cookFmtQty(missing)
					}
					ui.Box().Style(s.Grow(18), s.Padding(11, 14)).Children(func() {
						attrs := []s.Attr{s.FontSize(13), s.TextAlign(s.End), s.NoWrap(true)}
						if a.homeState.deduct && missing > 0 {
							attrs = append(attrs, s.TextColor(a.pal.accent), s.FontWeight(s.Bold))
						}
						ui.Text(missingText).Style(attrs...)
					})
				})
			}
		})
	})
}

func (a *nativeApp) dishHeadCell(text string, percent float32, right bool) {
	boxAttrs := []s.Attr{s.Grow(percent), s.Padding(10, 14)}
	if right {
		boxAttrs = append(boxAttrs, s.Align(s.End))
	}
	ui.Box().Style(boxAttrs...).Children(func() {
		textAttrs := []s.Attr{s.FontSize(12), s.FontWeight(s.Bold), s.TextColor(a.pal.muted), s.NoWrap(true), s.Ellipsis(text)}
		if right {
			textAttrs = append(textAttrs, s.TextAlign(s.End))
		}
		ui.Text(text).Style(textAttrs...)
	})
}

func (a *nativeApp) dishCell(text string, percent float32, right bool) {
	boxAttrs := []s.Attr{s.Grow(percent), s.Padding(11, 14)}
	if right {
		boxAttrs = append(boxAttrs, s.Align(s.End))
	}
	ui.Box().Style(boxAttrs...).Children(func() {
		textAttrs := []s.Attr{s.FontSize(13), s.NoWrap(true), s.Ellipsis(text)}
		if right {
			textAttrs = append(textAttrs, s.TextAlign(s.End))
		}
		ui.Text(text).Style(textAttrs...)
	})
}

func (a *nativeApp) dishShortageSection(row *cookFoodRow) {
	plan := a.recipePlan(row.Food.ID, a.homeState.crafts, a.homeState.deduct)
	ui.Column().Style(s.Width(s.Fill), s.Gap(8)).Children(func() {
		ui.Text("缺料的底层来源").Style(s.FontSize(13), s.FontWeight(s.Bold), s.TextColor(a.pal.accent))
		if plan == nil {
			return
		}
		if len(plan.Shortage) == 0 {
			ui.Text("库存够做，没有缺料。").Style(s.FontSize(12), s.TextColor(a.pal.muted), s.Padding(6, 0))
			return
		}
		ui.Column().Style(s.Width(s.Fill), s.BorderWidth(1), s.BorderColor(a.pal.line), s.Radius(14), s.Overflow(s.Clip)).Children(func() {
			ui.Row().Style(s.Width(s.Fill), s.Height(38), s.Align(s.Center), s.Background(a.pal.paper), s.BorderColor(a.pal.line), s.BorderWidth(0, 0, 1, 0)).Children(func() {
				a.dishHeadCell("材料", 56, false)
				a.dishHeadCell("类型", 22, false)
				a.dishHeadCell("还缺", 22, true)
			})
			for i, item := range plan.Shortage {
				kind := "材料"
				switch item.Kind {
				case "crop":
					kind = "作物"
				case "semi":
					kind = "半成品"
				}
				tip, onJump := a.dishMaterialJump(item.Name)
				a.dishTableRow(i == len(plan.Shortage)-1, tip, onJump, func() {
					a.dishCell(item.Name, 56, false)
					a.dishCell(kind, 22, false)
					a.dishCell(cookFmtQty(item.Qty), 22, true)
				})
			}
		})
	})
}

func (a *nativeApp) dishTableRow(last bool, tip string, onClick func(), body func()) {
	baseAttrs := []s.Attr{
		s.Width(s.Fill), s.Height(40), s.Padding(0), s.Align(s.Center),
		s.Background(s.Transparent), s.BorderColor(a.pal.line), s.BorderWidth(0, 0, borderBottom(last), 0),
	}
	if onClick == nil {
		ui.Row().Style(baseAttrs...).Children(body)
		return
	}
	baseAttrs = append(baseAttrs,
		s.Cursor(s.CursorPointer),
		s.Hover(s.Background(mixColor(a.pal.accentSoft, a.pal.paper, 0.58))),
		ui.Animate(buttonPressMotion),
		s.Pressed(s.Scale(0.992)),
	)
	btn := ui.ButtonBase().Style(baseAttrs...).Children(body)
	if tip != "" {
		btn.Tooltip(tip)
	}
	btn.OnClick(onClick)
}

// dishMaterialJump 为料理详情的配方材料与缺料来源查找可跳转的目标：
// 优先跳加工产物，其次跳仓库库存，再其次跳烹饪「作物与种子」筛选对应作物，最后回退到其他料理。
func (a *nativeApp) dishMaterialJump(name string) (string, func()) {
	if name == "" {
		return "", nil
	}
	if recipe := a.craftByName[name]; recipe != nil {
		id := recipe.ID
		return "在加工页查看 " + recipe.Name, func() {
			a.jumpToCraftItem(id)
		}
	}
	if a.storageRowByName(name) != nil {
		target := name
		return "在仓库页查看 " + target, func() {
			a.openStorageItemByName(target)
		}
	}
	if a.hasCropSeed(name) {
		target := name
		return "在作物与种子页查看 " + target, func() {
			a.openCropByName(target)
		}
	}
	if food := a.foodByName(name); food != nil {
		id := food.ID
		return "查看 " + food.Name, func() {
			a.openDishByID(id)
		}
	}
	return "", nil
}

func (a *nativeApp) hasCropSeed(name string) bool {
	if a.homestead == nil || name == "" {
		return false
	}
	for _, seed := range a.analyzeCook().Seeds {
		if seed.Metrics.CropName == name || seed.Seed.Name == name {
			return true
		}
	}
	return false
}

func (a *nativeApp) openCropByName(name string) {
	a.innerDirection = -1
	a.homeState.tab = 1
	a.homeState.selected = ""
	a.homeState.cropFilter = 0
	a.homeState.cropQuery = name
	a.scrollState("page:home").ScrollTo(0, 0)
	a.invalidate()
}

func (a *nativeApp) openDishByID(id string) {
	a.homeState.tab = 0
	a.homeState.foodFilter = 0
	a.homeState.tier = "全部"
	a.homeState.query = ""
	a.homeState.selected = id
	a.homeState.revealDishID = id
	a.homeState.crafts = 10
	a.homeState.deduct = true
	a.setPage(nativePageHome)
}

// —— 作物与种子 ——

func (a *nativeApp) homeCrops() {
	seeds := a.analyzeCook().Seeds
	rows := make([]*cookSeedRow, 0, len(seeds))
	query := strings.ToLower(strings.TrimSpace(a.homeState.cropQuery))
	for _, seed := range seeds {
		if a.homeState.cropFilter == 1 {
			onlyFertile := false
			for _, field := range seed.Seed.Fields {
				if field == "良田" {
					onlyFertile = true
				}
				if field == "旱田" {
					onlyFertile = false
					break
				}
			}
			if !onlyFertile {
				continue
			}
		}
		if query != "" {
			hay := strings.ToLower(seed.Seed.Name + " " + seed.Metrics.CropName)
			if !strings.Contains(hay, query) {
				continue
			}
		}
		rows = append(rows, seed)
	}
	sort.SliceStable(rows, func(i, j int) bool {
		return rows[i].Metrics.PlotHoursPerUnit < rows[j].Metrics.PlotHoursPerUnit
	})
	ui.Column().Style(s.Width(s.Fill), s.Gap(14)).Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(12)).Children(func() {
			ui.Row().Style(s.Gap(6)).Children(func() {
				for i, label := range []string{"全部种子", "只能种良田"} {
					index := i
					a.cookChip(label, a.homeState.cropFilter == index, func() {
						a.homeState.cropFilter = index
						a.invalidate()
					})
				}
			})
			ui.Box().Style(s.Grow(1))
			cropQuerySig := ui.NewSignal(a.homeState.cropQuery)
			a.searchField("搜索作物或种子", cropQuerySig, s.Width(280), s.Height(36))
			ui.Effect(func() {
				if v := cropQuerySig.Get(); v != a.homeState.cropQuery {
					a.homeState.cropQuery = v
					a.invalidateSearch("搜索作物或种子")
				}
			})

		})
		ui.Column().Style(s.Width(s.Fill), s.Background(a.pal.paper), s.BorderWidth(1), s.BorderColor(a.pal.line), s.Radius(14), s.Overflow(s.Clip)).Children(func() {
			ui.Row().Style(s.Width(s.Fill), s.Height(38), s.Align(s.Center), s.Background(a.pal.paper), s.BorderColor(a.pal.line), s.BorderWidth(0, 0, 1, 0)).Children(func() {
				a.cropHeaderCell("种子", 30, false)
				a.cropHeaderCell("田地", 16, false)
				a.cropHeaderCell("生长时间", 16, true)
				a.cropHeaderCell("有效亩产", 16, true)
				a.cropHeaderCell("田·时 / 份", 22, true)
			})
			ui.Column().Style(s.Width(s.Fill)).Children(func() {
				for i, seed := range rows {
					ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.BorderColor(a.pal.line), s.BorderWidth(0, 0, borderBottom(i == len(rows)-1), 0), s.Hover(s.Background(mixColor(a.pal.accentSoft, a.pal.paper, 0.55)))).Children(func() {
						ui.Box().Style(s.Grow(30), s.Padding(11, 14)).Children(func() {
							ui.Column().Style(s.Width(s.Fill), s.Gap(2)).Children(func() {
								ui.Text(seed.Seed.Name).Style(s.FontSize(13), s.FontWeight(s.Bold), s.Ellipsis(seed.Seed.Name))
								ui.Text(seed.Metrics.CropName).Style(s.FontSize(12), s.TextColor(a.pal.muted), s.Ellipsis(seed.Metrics.CropName))
							})
						})
						ui.Box().Style(s.Grow(16), s.Padding(11, 14)).Children(func() {
							ui.Text(strings.Join(seed.Seed.Fields, " / ")).Style(s.FontSize(13), s.NoWrap(true), s.Ellipsis(strings.Join(seed.Seed.Fields, " / ")))
						})
						ui.Box().Style(s.Grow(16), s.Padding(11, 14), s.Align(s.End)).Children(func() {
							text := "—"
							if seed.Metrics.EffGrowMin > 0 {
								text = fmt.Sprintf("%.0f 分", seed.Metrics.EffGrowMin)
							}
							ui.Text(text).Style(s.FontSize(13), s.TextAlign(s.End), s.NoWrap(true))
						})
						ui.Box().Style(s.Grow(16), s.Padding(11, 14), s.Align(s.End)).Children(func() {
							text := "—"
							if seed.Metrics.EffYield > 0 {
								text = cookFmtQty(math.Round(seed.Metrics.EffYield*100) / 100)
							}
							ui.Text(text).Style(s.FontSize(13), s.TextAlign(s.End), s.NoWrap(true))
						})
						ui.Box().Style(s.Grow(24), s.Padding(11, 14), s.Align(s.End)).Children(func() {
							ui.Text(cookPlotHoursText(seed.Metrics.PlotHoursPerUnit)).Style(s.FontSize(13), s.TextAlign(s.End), s.NoWrap(true))
						})
					})
				}
			})
		})
		ui.Text("有效亩产已按当前良田比例、土壤科技折算；生长时间为提速后的估算。").
			Style(s.FontSize(12), s.TextColor(a.pal.muted))
	})
}

func (a *nativeApp) cropHeaderCell(label string, weight float32, right bool) {
	boxAttrs := []s.Attr{s.Grow(weight), s.Padding(10, 14)}
	if right {
		boxAttrs = append(boxAttrs, s.Align(s.End))
	}
	ui.Box().Style(boxAttrs...).Children(func() {
		textAttrs := []s.Attr{s.FontSize(12), s.FontWeight(s.Bold), s.TextColor(a.pal.muted), s.NoWrap(true)}
		if right {
			textAttrs = append(textAttrs, s.TextAlign(s.End))
		}
		ui.Text(label).Style(textAttrs...)
	})
}

// —— 果树 ——

func (a *nativeApp) homeTrees() {
	var trees []nativeFruitTree
	if a.inventory != nil {
		trees = a.inventory.Trees
	}
	rows := make([]nativeFruitTree, len(trees))
	copy(rows, trees)
	sortFruitTrees(rows)
	now := time.Now().Unix()
	stock := map[int64]float64{}
	if a.inventory != nil {
		for _, item := range a.inventory.Items {
			stock[item.ID] = item.Count
		}
	}
	ready := 0
	for _, tree := range rows {
		if fruitTreeReady(tree, now) {
			ready++
		}
	}
	ui.Column().Style(s.Width(s.Fill), s.Gap(14)).Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Align(s.End), s.Gap(16), s.Wrap(true)).Children(func() {
			ui.Column().Style(s.Grow(1), s.Gap(1)).Children(func() {
				title := "已种植 0 棵果树"
				if len(rows) > 0 {
					title = fmt.Sprintf("已种植 %d 棵果树", len(rows))
				}
				ui.Text(title).Style(s.FontSize(16), s.FontWeight(s.Bold))
				summary := "插件还没有采到果树数据。"
				if len(rows) > 0 {
					summary = fmt.Sprintf("%d 棵可收获；按星级从高到低排序，同星级按成熟时间。", ready)
				}
				ui.Text(summary).Style(s.FontSize(12), s.TextColor(a.pal.muted))
			})
			ui.Text("在小玉设置 → 插件里刷新后与游戏同步").
				Style(s.FontSize(12), s.TextColor(a.pal.muted))
		})
		ui.Column().Style(s.Width(s.Fill), s.Background(a.pal.paper), s.BorderWidth(1), s.BorderColor(a.pal.line), s.Radius(14), s.Overflow(s.Clip)).Children(func() {
			ui.Row().Style(s.Width(s.Fill), s.Height(38), s.Align(s.Center), s.Background(a.pal.paper), s.BorderColor(a.pal.line), s.BorderWidth(0, 0, 1, 0)).Children(func() {
				a.cropHeaderCell("果树", 20, false)
				a.cropHeaderCell("星级", 5, false)
				a.cropHeaderCell("剩余成熟时间", 15, true)
				a.cropHeaderCell("收获数量", 60, true)
			})
			ui.Column().Style(s.Width(s.Fill)).Children(func() {
				if len(rows) == 0 {
					a.fruitTreeRow(nativeFruitTree{}, now, true, stock)
					return
				}
				for i, tree := range rows {
					a.fruitTreeRow(tree, now, i == len(rows)-1, stock)
				}
			})
		})
		ui.Text("数据来自采集插件；没采到数据时按一星显示，成熟时间与收获数量显示 --。").
			Style(s.FontSize(12), s.TextColor(a.pal.muted))
	})
}

func sortFruitTrees(rows []nativeFruitTree) {
	sort.SliceStable(rows, func(i, j int) bool {
		left, right := rows[i], rows[j]
		leftStar, rightStar := left.Star, right.Star
		if leftStar <= 0 {
			leftStar = 1
		}
		if rightStar <= 0 {
			rightStar = 1
		}
		if leftStar != rightStar {
			return leftStar > rightStar
		}
		if (left.StateFinishTime <= 0) != (right.StateFinishTime <= 0) {
			return right.StateFinishTime <= 0
		}
		if left.StateFinishTime != right.StateFinishTime {
			return left.StateFinishTime < right.StateFinishTime
		}
		return left.GUID < right.GUID
	})
}

func (a *nativeApp) fruitTreeRow(tree nativeFruitTree, now int64, last bool, stock map[int64]float64) {
	name := strings.TrimSpace(tree.Name)
	if name == "" {
		if tree.SeedID > 0 {
			name = fmt.Sprintf("种子 %d", tree.SeedID)
		} else {
			name = "未读到果树"
		}
	}
	star := tree.Star
	if star <= 0 {
		star = 1
	}
	detail := make([]string, 0, len(tree.Harvest))
	for _, item := range tree.Harvest {
		label := strings.TrimSpace(item.Name)
		if label == "" {
			label = fmt.Sprintf("道具 %d", item.ID)
		}
		detail = append(detail, fmt.Sprintf("%s ×%d（%s）", label, item.Count, a.fmtCount(stock[item.ID])))
	}
	harvestText := "--"
	if len(detail) > 0 {
		harvestText = strings.Join(detail, "、")
	} else if tree.HarvestCount > 0 {
		harvestText = fmt.Sprintf("共 %d 个", tree.HarvestCount)
	}
	sub := "--"
	if tree.HarvestCount > 0 {
		sub = fmt.Sprintf("共 %d 个", tree.HarvestCount)
	}
	ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.BorderColor(a.pal.line), s.BorderWidth(0, 0, borderBottom(last), 0), s.Hover(s.Background(mixColor(a.pal.accentSoft, a.pal.paper, 0.55)))).Children(func() {
		ui.Box().Style(s.Grow(20), s.Padding(11, 10)).Children(func() {
			ui.Column().Style(s.Width(s.Fill), s.Gap(2)).Children(func() {
				ui.Text(name).Style(s.FontSize(13), s.FontWeight(s.Bold), s.Ellipsis(name))
				ui.Text(sub).Style(s.FontSize(12), s.TextColor(a.pal.muted), s.Ellipsis(sub))
			})
		})
		ui.Box().Style(s.Grow(5), s.Padding(11, 6)).Children(func() {
			ui.Text(fmt.Sprintf("%d 星", star)).Style(s.FontSize(13), s.NoWrap(true))
		})
		ui.Box().Style(s.Grow(15), s.Padding(11, 6), s.Align(s.End)).Children(func() {
			ui.Text(fruitTreeTimeText(tree, now)).Style(s.FontSize(13), s.TextAlign(s.End), s.NoWrap(true))
		})
		ui.Box().Style(s.Grow(60), s.Padding(11, 6), s.Align(s.End)).Children(func() {
			ui.Text(harvestText).Style(s.FontSize(11), s.TextAlign(s.End), s.NoWrap(true), s.Ellipsis(harvestText))
		})
	})
}

func fruitTreeReady(tree nativeFruitTree, now int64) bool {
	if tree.State == 4 {
		return true
	}
	return tree.StateFinishTime > 0 && tree.StateFinishTime <= now
}

func fruitTreeTimeText(tree nativeFruitTree, now int64) string {
	if fruitTreeReady(tree, now) {
		return "可收获"
	}
	if tree.StateFinishTime <= 0 {
		return "--"
	}
	left := tree.StateFinishTime - now
	if left < 60 {
		return "不到 1 分钟"
	}
	hours := left / 3600
	minutes := left % 3600 / 60
	if hours >= 24 {
		return fmt.Sprintf("%d 天 %d 小时", hours/24, hours%24)
	}
	if hours <= 0 {
		return fmt.Sprintf("%d 分钟", minutes)
	}
	return fmt.Sprintf("%d 小时 %d 分", hours, minutes)
}

// —— 推荐 ——

func (a *nativeApp) homePlan() {
	c := ui.Current()
	plan := a.recommend()
	ui.Column().Style(s.Width(s.Fill), s.Gap(14)).Children(func() {
		a.planHead(plan)
		a.marketStrip()
		if a.homeState.noticeText != "" {
			ui.Text(a.homeState.noticeText).Style(s.FontSize(12), s.TextColor(a.pal.muted))
		}
		width := c.Size().Get().Width
		contentWidth := width - 80
		planMetricWidth := (contentWidth - 12) / 2
		ui.Row().Style(s.Width(s.Fill), s.Height(100), s.Margin(5, 0, 5, 0), s.Gap(12), s.Align(s.Stretch)).Children(func() {
			a.homeMetric("预计收入", a.fmtCount(plan.TotalCoins)+" 币", fmt.Sprintf("%s 份料理", a.fmtCount(math.Round(plan.TotalDishes))), planMetricWidth)
			a.homeMetric("田·时占用", fmt.Sprintf("%.1f / %.0f 田·时", plan.UsedPlotHours, plan.BudgetPlotHours),
				fmt.Sprintf("%d 块 × %.0f 小时", a.settings.NormalPlots+a.settings.FertilePlots, a.homeState.planHours), planMetricWidth)
		})
		ui.Column().Style(s.Width(s.Fill), s.Gap(6)).Children(func() {
			ui.Row().Style(s.Width(s.Fill), s.Padding(12, 16), s.Background(a.pal.paper), s.BorderWidth(1), s.BorderColor(a.pal.line), s.Radius(14), s.Wrap(true), s.Gap(14), s.Align(s.Center)).Children(func() {
				stockSig := ui.NewSignal(a.homeState.planUseStock)
				seedSig := ui.NewSignal(a.homeState.planShopSeeds)
				auxSig := ui.NewSignal(a.homeState.planAllowAux)
				boostSig := ui.NewSignal(a.homeState.planBoosted)
				ui.Checkbox(stockSig, "用现有库存")
				ui.Checkbox(seedSig, "计入每日买种")
				ui.Checkbox(auxSig, "允许缺辅助料")
				ui.Checkbox(boostSig, "只看行情加成")
				ui.Effect(func() {
					useStock := stockSig.Get()
					shopSeeds := seedSig.Get()
					allowAux := auxSig.Get()
					boosted := boostSig.Get()
					if useStock != a.homeState.planUseStock || shopSeeds != a.homeState.planShopSeeds ||
						allowAux != a.homeState.planAllowAux || boosted != a.homeState.planBoosted {
						persistChanged := useStock != a.homeState.planUseStock ||
							shopSeeds != a.homeState.planShopSeeds ||
							allowAux != a.homeState.planAllowAux
						a.homeState.planUseStock = useStock
						a.homeState.planShopSeeds = shopSeeds
						a.homeState.planAllowAux = allowAux
						a.homeState.planBoosted = boosted
						if persistChanged {
							a.settings.RecUseStock = boolPtr(useStock)
							a.settings.RecIncludeDailyShop = boolPtr(shopSeeds)
							a.settings.RecLimitAux = boolPtr(!allowAux)
							a.saveCookSettings()
						}
						a.invalidate()
					}
				})
				ui.Textf("%d 种料理 · %d 种种子", len(plan.Dishes), len(plan.Plants)).
					Style(s.FontSize(12), s.TextColor(a.pal.muted))
			})
			if width <= 1180 {
				ui.Column().Style(s.Width(s.Fill), s.Gap(12)).Children(func() {
					a.planDishPanel(plan, contentWidth)
					a.planPlantPanel(plan, contentWidth)
				})
			} else {
				ui.Row().Style(s.Width(s.Fill), s.Gap(12), s.Align(s.Stretch)).Children(func() {
					a.planDishPanel(plan, planMetricWidth)
					a.planPlantPanel(plan, planMetricWidth)
				})
			}
		})
		ui.Text("推荐按「单位田·时收益」贪心排产，受地块剩余时间、每日买种上限和库存约束；出现截断时只排得下一部分。").
			Style(s.FontSize(12), s.TextColor(a.pal.muted))
	})
}

func (a *nativeApp) planHead(plan *cookPlan) {
	ui.Row().Style(s.Width(s.Fill), s.Align(s.End), s.Gap(16), s.Wrap(true)).Children(func() {
		ui.Column().Style(s.Grow(1), s.Gap(1)).Children(func() {
			ui.Text("种植与加工推荐").Style(s.FontSize(16), s.FontWeight(s.Bold))
			summary := "按当前田地、库存和计划时长排田。"
			if plan.Truncated {
				summary = "排到计划上限后被截断，下面的结果是已排下的部分。"
			}
			ui.Text(summary).Style(s.FontSize(12), s.TextColor(a.pal.muted))
		})
		ui.Row().Style(s.Align(s.Center), s.Gap(8)).Children(func() {
			ui.Text("计划时长").Style(s.FontSize(13), s.TextColor(a.pal.muted))
			ui.Box().Style(s.Width(70), s.NoShrink(true)).Children(func() {
				a.numberField("planHours", &a.homeState.planHours, 1, 48, 62, 13, 30, 8, 4)
			})
			ui.Text("小时").Style(s.FontSize(13), s.TextColor(a.pal.muted))
			recalc := motionButton().Style(s.Padding(7, 14), s.Radius(9), s.Background(a.pal.accentFill), s.Cursor(s.CursorPointer)).
				Children(func() {
					ui.Text("重算").Style(s.FontSize(13), s.FontWeight(s.Bold), s.TextColor(s.Hex("#ffffff")))
				})
			recalc.OnClick(func() {
				a.invalidate()
			})
		})
	})
}

func (a *nativeApp) marketStrip() {
	ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Wrap(true), s.Gap(8), s.Padding(8, 14), s.Margin(2, 0, 12, 0), s.Background(a.pal.paper), s.BorderWidth(1), s.BorderColor(a.pal.line), s.Radius(14)).Children(func() {
		ui.Text("今日特价").Style(s.FontSize(12.5), s.TextColor(a.pal.muted), s.NoWrap(true))
		var tags []string
		for tag, value := range a.settings.MarketBoosts {
			if value > 1 {
				tags = append(tags, fmt.Sprintf("%s ×%s", tag, cookMultText(value)))
			}
		}
		sort.Strings(tags)
		if len(tags) == 0 {
			ui.Text("没有加成").Style(s.FontSize(12.5), s.TextColor(a.pal.muted))
		} else {
			for _, tag := range tags {
				ui.Text(tag).Style(s.FontSize(12.5), s.FontWeight(s.Bold), s.TextColor(a.pal.accent), s.Padding(0, 7), s.Radius(999), s.Background(a.pal.accentSoft))
			}
		}
		ui.Text("明日").Style(s.FontSize(12.5), s.TextColor(a.pal.muted))
		tomorrow := "—"
		if len(a.settings.TomorrowTags) > 0 {
			tomorrow = strings.Join(a.settings.TomorrowTags, " · ")
		}
		ui.Text(tomorrow).Style(s.FontSize(12.5), s.TextColor(a.pal.ink))
		date := "未同步"
		if a.settings.MarketDate != "" {
			date = "同步 " + a.settings.MarketDate
		}
		ui.Text(date).Style(s.FontSize(12.5), s.TextColor(a.pal.muted))
		ui.Box().Style(s.Grow(1))
		labels := []string{"今日实价", "明日预估", "手动倍率"}
		a.applyMarketLabel()
		a.petSelectMenu(a.homeState.marketLabel, labels, petSelectConfig{
			Width: petSelectButtonWidth(a.homeState.marketLabel, 13, 8, 62, 0),
			PadX:  8,
		}, func(v string) {
			a.homeState.marketLabel = v
			a.applyMarketLabel()
			a.invalidate()
		})
		if a.homeState.marketLabel == "手动倍率" {
			a.numberField("multiplier", &a.homeState.multiplier, 1, 3, 64, 12, 26, 6, 2)
		}
		syncLabel := "同步"
		syncAttrs := []s.Attr{s.Padding(4, 10), s.Radius(8), s.BorderWidth(1), s.BorderColor(a.pal.line), s.Background(a.pal.paper)}
		var sync ui.Element
		if a.homeState.marketSyncing {
			syncLabel = "正在同步…"
			syncAttrs = append(syncAttrs, s.Opacity(0.5), s.Cursor(s.CursorDefault))
			sync = ui.ButtonBase().Style(syncAttrs...)
		} else {
			syncAttrs = append(syncAttrs, s.Hover(s.BorderColor(a.pal.accent)))
			sync = motionButton().Style(syncAttrs...)
		}
		sync.Children(func() {
			ui.Text(syncLabel).Style(s.FontSize(12), s.TextColor(a.pal.ink))
		})
		sync.OnClick(func() {
			if !a.homeState.marketSyncing {
				a.syncMarket()
			}
		})
		clear := motionButton().Style(s.Padding(4, 10), s.Radius(8), s.BorderWidth(1), s.BorderColor(a.pal.line), s.Background(s.Transparent), s.Hover(s.BorderColor(a.pal.accent))).Children(func() {
			ui.Text("清空").Style(s.FontSize(12), s.TextColor(a.pal.muted))
		})
		clear.OnClick(func() {
			a.settings.MarketBoosts = map[string]float64{}
			a.homeState.onlinePrices = nil
			a.homeState.noticeText = "已清空行情加成与精确售价，按基础价计算。"
			a.saveCookSettings()
			a.invalidate()
		})
	})
}

// applyMarketLabel 在模式切换时重建行情加成，和旧版一样不沿用另一天的标签。
func (a *nativeApp) applyMarketLabel() {
	label := a.homeState.marketLabel
	want := 0
	switch label {
	case "明日预估":
		want = 1
	case "手动倍率":
		want = 2
	}
	if want == a.homeState.marketMode && label != "" {
		if want != 2 || a.homeState.multiplier == a.homeState.multiApplied {
			return
		}
	}
	a.homeState.marketMode = want
	boosts := map[string]float64{}
	switch want {
	case 0:
		// main 切回今日实价时用同步接口返回的 marketMult，只有明日预估固定 1.35。
		mult := a.homeState.marketMult
		if mult <= 0 {
			mult = 1.35
		}
		for _, tag := range a.settings.TodayMarketTags {
			boosts[tag] = mult
		}
	case 1:
		for _, tag := range a.settings.TomorrowTags {
			boosts[tag] = 1.35
		}
	default:
		mult := math.Max(1, math.Min(3, a.homeState.multiplier))
		if mult > 1 {
			tagSet := map[string]bool{}
			for _, tag := range a.settings.TodayMarketTags {
				tagSet[tag] = true
			}
			for _, row := range a.cookFoodRows() {
				for _, tag := range row.Food.MarketTags {
					tagSet[tag] = true
				}
			}
			for _, seed := range a.analyzeCook().Seeds {
				for _, tag := range seed.MarketTags {
					tagSet[tag] = true
				}
			}
			for tag := range a.settings.MarketBoosts {
				tagSet[tag] = true
			}
			for tag := range tagSet {
				boosts[tag] = mult
			}
		}
		a.homeState.multiApplied = a.homeState.multiplier
	}
	a.settings.MarketBoosts = boosts
	a.saveCookSettings()
}

func (a *nativeApp) syncMarket() {
	if a.homeState.marketSyncing {
		return
	}
	a.homeState.marketSyncing = true
	a.homeState.noticeText = "正在从星原档案室同步今日实时行情…"
	a.invalidate()
	applyResult := func(result ocr.OnlineMarketResult, err error) {
		a.homeState.marketSyncing = false
		if err != nil {
			a.homeState.noticeText = "行情同步失败：" + err.Error()
			a.invalidate()
			return
		}
		if result.DefaultMult <= 0 {
			result.DefaultMult = 1.35
		}
		boosts := map[string]float64{}
		tags := result.TodayTags
		if a.homeState.marketMode == 1 {
			tags = result.TomorrowTags
		}
		for _, tag := range tags {
			boosts[tag] = result.DefaultMult
		}
		a.settings.MarketBoosts = boosts
		a.settings.MarketDate = result.Date
		a.settings.TodayMarketTags = result.TodayTags
		a.settings.TomorrowTags = result.TomorrowTags
		a.homeState.marketMult = result.DefaultMult
		a.homeState.onlinePrices = result.ItemPrices
		exact := len(result.ItemPrices)
		if len(tags) == 0 {
			a.homeState.noticeText = fmt.Sprintf("已同步 %s，但接口没有返回加成标签", result.Date)
		} else if exact > 0 {
			a.homeState.noticeText = fmt.Sprintf("已同步 %s：%s（×%s，精确售价 %d 条）", result.Date, strings.Join(tags, "、"), cookMultText(result.DefaultMult), exact)
		} else {
			a.homeState.noticeText = fmt.Sprintf("已同步 %s：%s（×%s）", result.Date, strings.Join(tags, "、"), cookMultText(result.DefaultMult))
		}
		a.saveCookSettings()
		a.invalidate()
	}
	if a.win == nil {
		result, err := (ocr.InventoryService{}).SyncOnlineMarket()
		applyResult(result, err)
		return
	}
	go func() {
		result, err := (ocr.InventoryService{}).SyncOnlineMarket()
		if a.win == nil {
			return
		}
		a.win.Update(func() {
			applyResult(result, err)
		})
	}()
}

func (a *nativeApp) planDishPanel(plan *cookPlan, width float32) {
	ui.Column().Style(s.Width(width), s.Padding(14, 16), s.Gap(10), s.Background(a.pal.paper), s.BorderWidth(1), s.BorderColor(a.pal.line), s.Radius(14), s.Overflow(s.Clip)).Children(func() {
		ui.Text("排产料理").Style(s.FontSize(14), s.FontWeight(s.Bold))
		ui.Row().Style(s.Width(s.Fill), s.Height(38), s.Align(s.Center), s.Background(a.pal.paper), s.BorderColor(a.pal.line), s.BorderWidth(0, 0, 1, 0)).Children(func() {
			a.planHeadCell("料理", 52, false)
			a.planHeadCell("份数", 16, true)
			a.planHeadCell("收入", 16, true)
			a.planHeadCell("来源", 16, true)
		})
		ui.Column().Style(s.Width(s.Fill)).Children(func() {
			if len(plan.Dishes) == 0 {
				reason := "当前条件下排不出料理，试试放宽库存或买种限制。"
				if a.homeState.planBoosted {
					reason = "「只看行情加成」开着，但当前没有命中加成标签的料理：同步行情或取消这个勾选。"
				}
				ui.Text(reason).Style(s.FontSize(12), s.TextColor(a.pal.muted))
				return
			}
			lastDish := len(plan.Dishes)
			if lastDish > 12 {
				lastDish = 12
			}
			for i, item := range plan.Dishes {
				if i >= 12 {
					break
				}
				origin := "纯库存"
				if item.StockOnly > 0 && item.FarmCrafts > 0 {
					origin = "库存+种植"
				} else if item.FarmCrafts > 0 {
					origin = "新种植"
				}
				ui.Row().Style(s.Width(s.Fill), s.Height(40), s.Align(s.Center), s.BorderColor(a.pal.line), s.BorderWidth(0, 0, borderBottom(i == lastDish-1), 0), s.Hover(s.Background(mixColor(a.pal.accentSoft, a.pal.paper, 0.55)))).Children(func() {
					name := item.Food.Food.Name
					dealTip := ""
					if item.Food.MatchedTag != "" && item.Food.MarketMult > 1 {
						dealTip = fmt.Sprintf("%s ×%s", item.Food.MatchedTag, cookMultText(item.Food.MarketMult))
					}
					a.planDishNameCell(name, dealTip, 52)
					a.planCell(fmt.Sprintf("≈ %s", a.fmtCount(math.Round(item.Qty))), 16, true)
					a.planCell(a.fmtCount(item.Revenue), 16, true)
					a.planCellMuted(origin, 16, true)
				})
			}
		})
	})
}

func (a *nativeApp) planPlantPanel(plan *cookPlan, width float32) {
	ui.Column().Style(s.Width(width), s.Padding(14, 16), s.Gap(10), s.Background(a.pal.paper), s.BorderWidth(1), s.BorderColor(a.pal.line), s.Radius(14), s.Overflow(s.Clip)).Children(func() {
		ui.Text("需要种的种子").Style(s.FontSize(14), s.FontWeight(s.Bold))
		ui.Row().Style(s.Width(s.Fill), s.Height(38), s.Align(s.Center), s.Background(a.pal.paper), s.BorderColor(a.pal.line), s.BorderWidth(0, 0, 1, 0)).Children(func() {
			a.planHeadCell("种子", 44, false)
			a.planHeadCell("播种", 14, true)
			a.planHeadCell("预计收获", 14, true)
			a.planHeadCell("买种", 18, true)
			a.planHeadCell("建议块数", 14, true)
		})
		ui.Column().Style(s.Width(s.Fill)).Children(func() {
			if len(plan.Plants) == 0 {
				ui.Text("这一轮不需要新种植。").Style(s.FontSize(12), s.TextColor(a.pal.muted))
				return
			}
			lastPlant := len(plan.Plants)
			if lastPlant > 12 {
				lastPlant = 12
			}
			for i, item := range plan.Plants {
				if i >= 12 {
					break
				}
				buy := "库存"
				if item.FromShop > 0 {
					buy = fmt.Sprintf("%.0f 包 / %s 币", item.ShopPacks, a.fmtCount(item.ShopCost))
				}
				ui.Row().Style(s.Width(s.Fill), s.Height(40), s.Align(s.Center), s.BorderColor(a.pal.line), s.BorderWidth(0, 0, borderBottom(i == lastPlant-1), 0), s.Hover(s.Background(mixColor(a.pal.accentSoft, a.pal.paper, 0.55)))).Children(func() {
					a.planCell(item.Seed.Seed.Name, 44, false)
					a.planCell(a.fmtCount(item.SeedsUsed), 14, true)
					a.planCell(a.fmtCount(item.EstHarvest), 14, true)
					a.planCell(buy, 18, true)
					a.planCell(fmt.Sprintf("%.1f", item.SuggestedPlots), 14, true)
				})
			}
		})
	})
}

func (a *nativeApp) planHeadCell(text string, percent float32, right bool) {
	boxAttrs := []s.Attr{s.Grow(percent), s.Padding(10, 14)}
	if right {
		boxAttrs = append(boxAttrs, s.Align(s.End))
	}
	ui.Box().Style(boxAttrs...).Children(func() {
		attrs := []s.Attr{s.FontSize(12), s.TextColor(a.pal.muted), s.NoWrap(true), s.Ellipsis(text)}
		if right {
			attrs = append(attrs, s.TextAlign(s.End))
		}
		ui.Text(text).Style(attrs...)
	})
}

func (a *nativeApp) planDishNameCell(name, dealTip string, percent float32) {
	ui.Box().Style(s.Grow(percent), s.Padding(11, 14)).Children(func() {
		ui.Row().Style(s.Align(s.Center), s.Gap(6)).Children(func() {
			ui.Text(name).Style(s.FontSize(13), s.NoWrap(true), s.Ellipsis(name))
			if dealTip != "" {
				ui.Text("特价").Style(s.FontSize(11), s.FontWeight(s.Bold), s.TextColor(a.pal.accent), s.Padding(0, 6), s.Radius(999), s.Background(a.pal.accentSoft)).Tooltip(dealTip)
			}
		})
	})
}

func (a *nativeApp) planCell(text string, percent float32, right bool) {
	boxAttrs := []s.Attr{s.Grow(percent), s.Padding(11, 14)}
	if right {
		boxAttrs = append(boxAttrs, s.Align(s.End))
	}
	ui.Box().Style(boxAttrs...).Children(func() {
		attrs := []s.Attr{s.FontSize(13), s.NoWrap(true), s.Ellipsis(text)}
		if right {
			attrs = append(attrs, s.TextAlign(s.End))
		}
		ui.Text(text).Style(attrs...)
	})
}

func (a *nativeApp) planCellMuted(text string, percent float32, right bool) {
	boxAttrs := []s.Attr{s.Grow(percent), s.Padding(11, 14)}
	if right {
		boxAttrs = append(boxAttrs, s.Align(s.End))
	}
	ui.Box().Style(boxAttrs...).Children(func() {
		attrs := []s.Attr{s.FontSize(12), s.TextColor(a.pal.muted), s.NoWrap(true), s.Ellipsis(text)}
		if right {
			attrs = append(attrs, s.TextAlign(s.End))
		}
		ui.Text(text).Style(attrs...)
	})
}

// —— 奇波与科技弹窗 ——

func (a *nativeApp) openProduction() {
	a.homeState.prodFarm = a.settings.FarmSpeedPct
	a.homeState.prodCraft = a.settings.CraftSpeedPct
	a.homeState.prodPlant = a.settings.PlantPioneerPct
	a.homeState.prodWater = a.settings.WaterPioneerPct
	a.homeState.prodWaterSpeed = a.settings.WaterSpeedPct
	a.homeState.prodSeedSave = a.settings.SeedSavePct
	a.homeState.prodSoil = a.settings.TechSoilLevel
	switch a.homeState.prodSoil {
	case 2:
		a.homeState.prodSoilLabel = "Ⅱ +0.2 亩产"
	case 1:
		a.homeState.prodSoilLabel = "Ⅰ +0.1 亩产"
	default:
		a.homeState.prodSoilLabel = "未解锁"
	}
	a.homeState.prodTool1 = a.settings.TechTool1
	a.homeState.prodTool2 = a.settings.TechTool2
	a.homeState.prodCookMaster = a.settings.TechCookMaster
	a.homeState.prodCook1 = a.settings.TechCookTool1
	a.homeState.prodCook2 = a.settings.TechCookTool2
	a.homeState.prodLoaded = true
	a.homeState.productionOpen.Set(true)
}

func (a *nativeApp) productionDialog() {
	c := ui.Current()
	dialogWidth := float32(620)
	if w := c.Size().Get().Width * 0.92; w > 0 && w < dialogWidth {
		dialogWidth = w
	}
	if dialogWidth < 420 {
		dialogWidth = 420
	}
	ui.DialogBase(a.homeState.productionOpen, func(backdrop, panel ui.Element) {
		a.styleGlassDialogBackdrop(backdrop)
		styleDialogPanelMotion(panel)
		a.applyGlassDialogSurface(panel.Style(s.Width(dialogWidth), s.Padding(0)), 18).Children(func() {
			ui.Row().Style(s.Width(s.Fill), s.Padding(14, 18), s.Align(s.Center), s.BorderColor(a.pal.line), s.BorderWidth(0, 0, 1, 0)).Children(func() {
				ui.Text("奇波与科技").Style(s.FontSize(16), s.FontWeight(s.Bold))
				ui.Box().Style(s.Grow(1))
				a.modalCloseButton(func() {
					a.homeState.productionOpen.Set(false)
				})
			})
			ui.Column().Style(s.Width(s.Fill), s.Padding(16, 18, 20, 18), s.Gap(14)).Children(func() {
				ui.Row().Style(s.Width(s.Fill), s.Padding(12, 16), s.Background(a.pal.paper), s.BorderWidth(1), s.BorderColor(a.pal.line), s.Radius(14), s.Wrap(true), s.Gap(14), s.Align(s.Center)).Children(func() {
					a.productionField("作物成熟提速 %", "prodFarm", &a.homeState.prodFarm, 0, 100)
					a.productionField("加工提速 %", "prodCraft", &a.homeState.prodCraft, 0, 100)
					a.productionField("种植先锋 %", "prodPlant", &a.homeState.prodPlant, 0, 60)
					a.productionField("浇水先锋 %", "prodWater", &a.homeState.prodWater, 0, 60)
					a.productionField("浇水提速 %", "prodWaterSpeed", &a.homeState.prodWaterSpeed, 0, 100)
					a.productionField("省种 %", "prodSeedSave", &a.homeState.prodSeedSave, 0, 80)
					ui.Row().Style(s.Width(190), s.Align(s.Center), s.Gap(6)).Children(func() {
						ui.Text("土壤科技").Style(s.FontSize(13), s.TextColor(a.pal.muted), s.NoWrap(true))
						soilLabels := []string{"未解锁", "Ⅰ +0.1 亩产", "Ⅱ +0.2 亩产"}
						a.petSelectMenu(a.homeState.prodSoilLabel, soilLabels, petSelectConfig{
							Width:    petSelectButtonWidth(a.homeState.prodSoilLabel, 13, 8, 62, 0),
							FontSize: 13,
							PadX:     8,
						}, func(v string) {
							a.homeState.prodSoilLabel = v
							switch v {
							case "Ⅱ +0.2 亩产":
								a.homeState.prodSoil = 2
							case "Ⅰ +0.1 亩产":
								a.homeState.prodSoil = 1
							default:
								a.homeState.prodSoil = 0
							}
							a.invalidate()
						})
					})
				})
				ui.Row().Style(s.Width(s.Fill), s.Padding(12, 16), s.Background(a.pal.paper), s.BorderWidth(1), s.BorderColor(a.pal.line), s.Radius(14), s.Wrap(true), s.Gap(14), s.Align(s.Center)).Children(func() {
					a.productionCheck(&a.homeState.prodTool1, "农具改良 Ⅰ")
					a.productionCheck(&a.homeState.prodTool2, "农具改良 Ⅱ")
					a.productionCheck(&a.homeState.prodCookMaster, "料理达人 +10% 产出")
					a.productionCheck(&a.homeState.prodCook1, "加工工具 Ⅰ")
					a.productionCheck(&a.homeState.prodCook2, "加工工具 Ⅱ")
				})
				ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Margin(4, 0, 0, 0)).Children(func() {
					ui.Text("这些加成同样作用于作物与推荐。").Style(s.FontSize(12), s.TextColor(a.pal.muted), s.Grow(1))
					done := motionButton().Style(s.Padding(7, 14), s.Radius(9), s.Background(a.pal.accentFill), s.Hover(s.Background(primaryButtonHover))).Children(func() {
						ui.Text("完成").Style(s.FontSize(13), s.FontWeight(s.Bold), s.TextColor(s.Hex("#ffffff")))
					})
					done.OnClick(func() {
						a.applyProduction()
					})
				})
			})
		})
	})
}

func (a *nativeApp) productionField(label, key string, value *float64, lo, hi float64) {
	ui.Row().Style(s.Width(190), s.Align(s.Center), s.Gap(6)).Children(func() {
		ui.Text(label).Style(s.FontSize(13), s.TextColor(a.pal.muted), s.NoWrap(true))
		ui.Box().Style(s.Width(70), s.NoShrink(true)).Children(func() {
			a.numberField("prod-"+key, value, lo, hi, 62, 13, 30, 8, 4)
		})
	})
}

func (a *nativeApp) productionCheck(value *bool, label string) {
	ui.Box().Style(s.Width(190)).Children(func() {
		sig := ui.NewSignal(*value)
		ui.Checkbox(sig, label)
		ui.Effect(func() {
			if v := sig.Get(); v != *value {
				*value = v
			}
		})
	})
}

func (a *nativeApp) applyProduction() {
	a.settings.FarmSpeedPct = a.homeState.prodFarm
	a.settings.CraftSpeedPct = a.homeState.prodCraft
	a.settings.PlantPioneerPct = a.homeState.prodPlant
	a.settings.WaterPioneerPct = a.homeState.prodWater
	a.settings.WaterSpeedPct = a.homeState.prodWaterSpeed
	a.settings.SeedSavePct = a.homeState.prodSeedSave
	a.settings.TechSoilLevel = a.homeState.prodSoil
	a.settings.TechTool1 = a.homeState.prodTool1
	a.settings.TechTool2 = a.homeState.prodTool2
	a.settings.TechCookMaster = a.homeState.prodCookMaster
	a.settings.TechCookTool1 = a.homeState.prodCook1
	a.settings.TechCookTool2 = a.homeState.prodCook2
	a.homeState.productionOpen.Set(false)
	a.saveCookSettings()
}
