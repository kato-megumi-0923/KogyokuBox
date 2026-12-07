package main

import (
	"fmt"
	"math"
	"sort"
	"strconv"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func (a *nativeApp) homePage() {
	detailMaxHeight := a.detailPanelMaxHeight()
	ui.ScrollView().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
		ui.Column().Style(s.Width(s.Fill), s.Padding(0, 40, 48, 40), s.Gap(16)).Children(func() {
			a.homeHeader()
			a.homeTabs()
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
			switch a.homeState.tab {
			case 1:
				a.homeCrops()
			case 2:
				a.homePlan()
			default:
				a.homeIncome(detailMaxHeight)
			}
		})
	})
	if a.homeState.productionOpen {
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
			// TODO(mygo 1.0): .TextColor(a.pal.muted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text(sub).Style(s.FontSize(12), s.TextColor(a.pal.muted))
		})
		// TODO(mygo 1.0): .TextColor(a.pal.muted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Text("田地与科技只影响收益和作物；行情与特价在「推荐」页；库存统一在顶部「仓库」页看。").
			Style(s.Width(520), s.FontSize(12), s.TextColor(a.pal.muted), s.TextAlign(s.End), s.LineHeight(1.6))
	})
}

func (a *nativeApp) homeTabs() {
	a.homeSegmented(&a.homeState.tab, []string{"收益", "作物与种子", "推荐"})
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
	if int(normal) != a.settings.NormalPlots || int(fertile) != a.settings.FertilePlots {
		a.settings.NormalPlots = int(normal)
		a.settings.FertilePlots = int(fertile)
		a.settings.PlotsSet = true
		a.saveCookSettings()
	}
}

func (a *nativeApp) saveCookSettings() {
	a.settings.MarketBoosts = a.settings.MarketBoosts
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
	// TODO(mygo 1.0): c.Size() returns a ui.Reader[ui.Size] (.Get().Width, .Get().Height) in 1.0: read it with Get in a binding to follow it
	width, _ := c.Size()
	detailWidth := width * 0.34
	if detailWidth < 320 {
		detailWidth = 320
	}
	if detailWidth > 430 {
		detailWidth = 430
	}
	leftWidth := width - 80 - detailWidth - 14
	if selected == nil {
		leftWidth = width - 80
	}
	ui.Column().Style(s.Width(s.Fill), s.Gap(14)).Children(func() {
		a.homeParams()
		a.homeMetrics(rows, width-80)
		a.homeIncomeToolbar(detailWidth)
		ui.Row().Style(s.Width(s.Fill), s.Gap(14), s.Align(s.Start)).Children(func() {
			ui.Box().Style(s.Grow(1), s.MinWidth(0)).Children(func() {
				a.foodTable(rows, leftWidth)
			})
			if selected != nil {
				a.dishPanel(selected, detailWidth, detailMaxHeight)
			}
		})
		// TODO(mygo 1.0): .TextColor(a.pal.muted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Text("售价按当前行情计算；全田估算取榜首料理满负荷，未扣种子成本，也未计加工瓶颈。").
			Style(s.FontSize(12), s.TextColor(a.pal.muted))
	})
}

func (a *nativeApp) homeParams() {
	// TODO(mygo 1.0): .Background(a.pal.paper) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Border(a.pal.line) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Border(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(14), s.Padding(12, 16), s.Background(a.pal.paper), s.BorderWidth(1), s.BorderColor(a.pal.line), s.Radius(14), s.Wrap(true)).Children(func() {
		ui.Row().Style(s.Align(s.Center), s.Gap(6)).Children(func() {
			// TODO(mygo 1.0): .TextColor(a.pal.muted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text("常规田").Style(s.FontSize(13), s.TextColor(a.pal.muted), s.NoWrap(true))
			a.numberField("normal", &a.homeState.normal, 0, 200, 52, 13, 30, 8, 4)
		})
		ui.Row().Style(s.Align(s.Center), s.Gap(6)).Children(func() {
			// TODO(mygo 1.0): .TextColor(a.pal.muted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text("良田").Style(s.FontSize(13), s.TextColor(a.pal.muted), s.NoWrap(true))
			a.numberField("fertile", &a.homeState.fertile, 0, 200, 52, 13, 30, 8, 4)
		})
		// TODO(mygo 1.0): .Border(a.pal.line) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Border(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Background(a.pal.paper) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		b := ui.ButtonBase().Style(s.Padding(7, 14), s.Radius(9), s.BorderWidth(1), s.BorderColor(a.pal.line), s.Background(a.pal.paper)).Children(func() {
			// TODO(mygo 1.0): .TextColor(a.pal.ink) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text("奇波与科技").Style(s.FontSize(13), s.TextColor(a.pal.ink))
		})
		// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
		if b.Hovered() {
			// TODO(mygo 1.0): .BorderColor is an attribute now: put s.BorderColor(…) in the element's Style, given a signal or a function of the state
			b.BorderColor(a.pal.accent)
		}
		b.OnClick(func() {
			a.openProduction()
		})
		// TODO(mygo 1.0): .TextColor(a.pal.muted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Ellipsis(a.productionSummary()) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Ellipsis(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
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
	// TODO(mygo 1.0): ui.TextInput takes a signal in 1.0, not a pointer: keep text in a *ui.Signal and pass it
	// TODO(mygo 1.0): .TextColor(a.pal.ink) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Background(a.pal.canvas) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Border(a.pal.line) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Border(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	input := ui.TextInput(&text).Style(s.Width(width), s.MinWidth(width), s.NoShrink(true), s.Height(height), s.Padding(padY, padX), s.FontSize(fontSize), s.TextColor(a.pal.ink), s.Background(a.pal.canvas), s.BorderWidth(1), s.BorderColor(a.pal.line), s.Radius(7))
	// TODO(mygo 1.0): Changed() is gone: .OnChange(fn) runs after the user changes the widget's value; ui.Watch or ui.Effect on its signal follow the app's writes too
	if input.Changed() {
		if raw := strings.TrimSpace(text); raw != "" {
			if v, err := strconv.ParseFloat(raw, 64); err == nil {
				if v < lo {
					v = lo
				}
				if v > hi {
					v = hi
				}
				*value = v
				a.numLast[key] = v
				a.numText[key] = text
			}
		}
	}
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

func (a *nativeApp) homeMetrics(rows []*cookFoodRow, contentWidth float32) {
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
			tags = append(tags, fmt.Sprintf("%s ×%.2f", tag, value))
		}
		sort.Strings(tags)
		hint = strings.Join(tags, " · ")
	}
	mode := "今日实价"
	if a.homeState.marketMode == 1 {
		mode = "明日预估"
	}
	metricWidth := (contentWidth - 36) / 4
	if metricWidth < 160 {
		metricWidth = 160
	}
	ui.Row().Style(s.Width(s.Fill), s.Height(99), s.Margin(1, 0, 8, 0), s.Gap(12), s.Align(s.Stretch)).Children(func() {
		source := ""
		if a.plotsFromSave {
			source = " · 读自存档"
		}
		a.homeMetric("榜首单田收益", fmt.Sprintf("%.1f 币/田·时", bestRate), bestName, metricWidth)
		a.homeMetric("全田满负荷估算", fmt.Sprintf("%s 币/时", a.fmtCount(math.Round(bestRate*float64(total)))),
			fmt.Sprintf("按 %d 块田（常规 %d + 良田 %d）%s", total, a.settings.NormalPlots, a.settings.FertilePlots, source), metricWidth)
		a.homeMetric("行情模式", mode, hint, metricWidth)
		ui.Box().Style(s.Width(metricWidth), s.NoShrink(true), s.Height(s.Fill)).Children(func() {
			// TODO(mygo 1.0): .Background(a.pal.paper) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Border(a.pal.line) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Border(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(14, 16), s.Gap(6), s.Background(a.pal.paper), s.BorderWidth(1), s.BorderColor(a.pal.line), s.Radius(14)).Children(func() {
				// TODO(mygo 1.0): .TextColor(a.pal.muted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Text("计划时长").Style(s.FontSize(12), s.TextColor(a.pal.muted))
				ui.Row().Style(s.Align(s.Center), s.Gap(6)).Children(func() {
					ui.Box().Style(s.Width(70), s.NoShrink(true)).Children(func() {
						a.numberField("metricHours", &a.homeState.planHours, 1, 48, 62, 16, 26, 6, 2)
					})
					// TODO(mygo 1.0): .TextColor(a.pal.muted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Text("小时").Style(s.FontSize(12), s.TextColor(a.pal.muted))
				})
			})
		})
	})
}

func (a *nativeApp) homeMetric(label, value, sub string, width float32) {
	ui.Box().Style(s.Width(width), s.NoShrink(true), s.Height(s.Fill)).Children(func() {
		// TODO(mygo 1.0): .Background(a.pal.paper) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Border(a.pal.line) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Border(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(14, 16), s.Gap(6), s.Background(a.pal.paper), s.BorderWidth(1), s.BorderColor(a.pal.line), s.Radius(14)).Children(func() {
			// TODO(mygo 1.0): .TextColor(a.pal.muted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text(label).Style(s.FontSize(12), s.TextColor(a.pal.muted), s.NoWrap(true))
			ui.Text(value).Style(s.FontSize(21), s.FontWeight(s.Bold), s.NoWrap(true), s.Ellipsis(value))
			// TODO(mygo 1.0): .TextColor(a.pal.muted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text(fallback(sub, " ")).Style(s.FontSize(12), s.TextColor(a.pal.muted), s.NoWrap(true), s.Ellipsis(sub), s.MaxWidth(280))
		})
	})
}

func (a *nativeApp) homeIncomeToolbar(rightWidth float32) {
	ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(12)).Children(func() {
		ui.Row().Style(s.Gap(6)).Children(func() {
			for i, label := range []string{"全部料理", "纯种植", "含辅助料", "库存可做"} {
				index := i
				a.cookChip(label, a.homeState.foodFilter == index, func() { a.homeState.foodFilter = index })
			}
		})
		ui.Box().Style(s.Grow(1))
		ui.Row().Style(s.Width(rightWidth), s.Align(s.Center), s.Gap(8)).Children(func() {
			// TODO(mygo 1.0): .TextColor(a.pal.muted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text("品阶").Style(s.FontSize(13), s.TextColor(a.pal.muted), s.NoWrap(true))
			a.incomeTierSelect()
			// TODO(mygo 1.0): ui.SearchField takes a signal in 1.0, not a pointer: keep a.homeState.query in a *ui.Signal and pass it
			// TODO(mygo 1.0): .Background(a.pal.canvas) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Border(a.pal.line) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Border(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.SearchField(&a.homeState.query).
				Placeholder("搜索料理名、原料或行情标签").Style(s.Grow(1), s.MinWidth(0), s.Height(32), s.FontSize(13), s.Background(a.pal.canvas), s.BorderWidth(1), s.BorderColor(a.pal.line), s.Radius(8), s.Padding(7, 10))

		})
	})
}

// incomeTierSelect 是收益页的品阶下拉：按钮按最长选项定宽，选项整行高亮以兼顾上下文字对齐与左右留白对称。
func (a *nativeApp) incomeTierSelect() {
	c := ui.Current()
	options := []string{"全部", "普通 · 1星", "优质 · 2星", "卓越 · 3星", "完美 · 4星", "臻品 · 5星"}
	var maxLabelW float32
	for _, option := range options {
		// TODO(mygo 1.0): c.MeasureText is gone: lay the text out with ui.ShapeText, or its spans with ui.ShapeRichText, and read its Width and Height
		if w, _ := c.MeasureText(0, ui.Span{Text: option, Style: s.FontSize(13)}); w > maxLabelW {
			maxLabelW = w
		}
	}
	arrowW, _ := c.MeasureText(0, ui.Span{Text: "⌄", Style: s.FontSize(13)})
	// 左 padding(10) + 右 padding(8) + 边框(1*2) + 文字与箭头间距(6)
	triggerW := float32(math.Ceil(float64(maxLabelW + arrowW + 6 + 10 + 8 + 2)))
	// TODO(mygo 1.0): ui.SelectBase takes a signal in 1.0, not a pointer: keep a.homeState.tier in a *ui.Signal and pass it
	sel := ui.SelectBase(&a.homeState.tier)
	sel.Trigger.Width(triggerW).Height(30).Padding(4, 8, 4, 10).Background(a.pal.canvas).
		Border(1, a.pal.line).Radius(8).Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(6)).Children(func() {
			ui.Text(a.homeState.tier).Style(s.FontSize(13), s.Grow(1), s.NoWrap(true))
			// TODO(mygo 1.0): .TextColor(a.pal.muted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text("⌄").Style(s.FontSize(13), s.TextColor(a.pal.muted))
		})
	})
	sel.Popup(func(panel ui.Element) {
		panel.Padding(4, 5).Gap(2).Background(a.pal.paper).Border(1, a.pal.line).Radius(10)
		for _, option := range options {
			highlighted := false
			// TODO(mygo 1.0): .Radius is an attribute now: put s.Radius(…) in the element's Style, given a signal or a function of the state
			// TODO(mygo 1.0): .Padding is an attribute now: put s.Padding(…) in the element's Style, given a signal or a function of the state
			// TODO(mygo 1.0): .Justify is an attribute now: put s.Justify(…) in the element's Style, given a signal or a function of the state
			// TODO(mygo 1.0): .FillWidth is an attribute now: put s.FillWidth(…) in the element's Style, given a signal or a function of the state
			item := sel.Item(option).FillWidth().Justify(s.Center).Padding(5, 5).Radius(7)
			if item.Highlighted() {
				highlighted = true
				item.Background(a.pal.accentFill)
			}
			item.Children(func() {
				color := a.pal.ink
				if highlighted {
					color = a.pal.paper
				}
				// TODO(mygo 1.0): .TextColor(color) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Text(option).Style(s.FontSize(13), s.TextColor(color), s.NoWrap(true))
			})
		}
	})
}

func (a *nativeApp) cookChip(label string, selected bool, action func()) {
	background := a.pal.paper
	border := a.pal.line
	color := a.pal.muted
	if selected {
		background = a.pal.accentSoft
		border = a.pal.accent
		color = a.pal.accent
	}
	// TODO(mygo 1.0): .Background(background) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Border(border) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Border(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	b := ui.ButtonBase().Style(s.Padding(3, 10), s.Radius(999), s.Background(background), s.BorderWidth(1), s.BorderColor(border)).Children(func() {
		// TODO(mygo 1.0): .TextColor(color) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		text := ui.Text(label).Style(s.FontSize(12.5), s.TextColor(color), s.NoWrap(true))
		if selected {
			// TODO(mygo 1.0): .Bold is an attribute now: put s.Bold(…) in the element's Style, given a signal or a function of the state
			text.Bold()
		}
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
	// TODO(mygo 1.0): .Background(a.pal.paper) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Border(a.pal.line) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Border(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	ui.Column().Style(s.Width(s.Fill), s.Background(a.pal.paper), s.BorderWidth(1), s.BorderColor(a.pal.line), s.Radius(14), s.Overflow(s.Clip)).Children(func() {
		// TODO(mygo 1.0): .Background(a.pal.paper) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .BorderColor(a.pal.line) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.BorderColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Row().Style(s.Width(s.Fill), s.Height(38), s.Align(s.Center), s.Background(a.pal.paper), s.BorderColor(a.pal.line), s.BorderWidth(0, 0, 1, 0)).Children(func() {
			a.sortHeader("料理", nameWidth, false, "")
			a.sortHeader("售价", priceWidth, true, "effectivePrice")
			a.sortHeader("田·时 / 份", plotWidth, true, "totalPlotHours")
			a.sortHeader("币 / 田·时", rateWidth, true, "coinsPerPlotHour")
			a.sortHeader("烹饪耗时", cookWidth, true, "cookSec")
			a.sortHeader("库存可做", stockWidth, true, "inventoryCraftable")
			a.sortHeader("加工增值", liftWidth, true, "valueMultiplier")
		})
		if len(rows) == 0 {
			// TODO(mygo 1.0): .TextColor(a.pal.muted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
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
	var headerText ui.Element
	b := ui.ButtonBase().Style(s.Width(width), s.Padding(10, 14), s.Align(s.Center), s.Justify(align)).Children(func() {
		// TODO(mygo 1.0): .TextColor(a.pal.muted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		headerText = ui.Text(text).Style(s.FontSize(12), s.FontWeight(s.Bold), s.TextColor(a.pal.muted), s.NoWrap(true))
	})
	// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
	if b.Hovered() {
		headerText.TextColor(a.pal.accent)
	}
	// TODO(mygo 1.0): Clicked() is gone: run the code in .OnClick(func() { … })
	if b.Clicked() && key != "" {
		if a.homeState.sortKey == key {
			a.homeState.sortDesc = !a.homeState.sortDesc
		} else {
			a.homeState.sortKey = key
			a.homeState.sortDesc = true
		}
	}
}

func (a *nativeApp) foodRow(row *cookFoodRow, nameWidth, priceWidth, plotWidth, rateWidth, cookWidth, stockWidth, liftWidth float32, last bool) {
	selected := a.homeState.selected == row.Food.ID
	background := a.pal.paper
	if selected {
		background = mixColor(a.pal.accentSoft, a.pal.paper, 0.7)
	}
	// TODO(mygo 1.0): .Background(background) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .BorderWidth(borderBottom(last)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.BorderWidth(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .BorderColor(a.pal.line) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.BorderColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	b := ui.ButtonBase().Style(s.Width(s.Fill), s.Padding(0), s.Background(background), s.BorderColor(a.pal.line), s.Align(s.Stretch), s.Justify(s.Start), s.BorderWidth(0, 0, borderBottom(last), 0)).Children(func() {
		ui.Box().Style(s.Width(nameWidth), s.Padding(11, 14), s.Overflow(s.Clip)).Children(func() {
			ui.Row().Style(s.Gap(10), s.Align(s.Center)).Children(func() {
				a.dishThumb(row.Food.Image, row.Food.Name, 38, 10)
				ui.Column().Style(s.MinWidth(0), s.Gap(3)).Children(func() {
					nameColor := a.pal.ink
					if selected {
						nameColor = a.pal.accent
					}
					// TODO(mygo 1.0): .TextColor(nameColor) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					// TODO(mygo 1.0): .Ellipsis(row.Food.Name) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Ellipsis(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Text(row.Food.Name).Style(s.FontSize(13), s.FontWeight(s.Bold), s.TextColor(nameColor), s.Ellipsis(row.Food.Name))
					ui.Row().Style(s.Gap(6)).Children(func() {
						// TODO(mygo 1.0): .TextColor(a.pal.muted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						// TODO(mygo 1.0): .Background(a.pal.canvas) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						ui.Text(cookTierLabel(row.Food.TierLevel)).Style(s.FontSize(11), s.TextColor(a.pal.muted), s.Padding(1, 7), s.Radius(999), s.Background(a.pal.canvas))
						// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
						if row.MarketMult > 1 {
							tag := "行情"
							if row.MatchedTag != "" {
								tag = row.MatchedTag
							}
							ui.Textf("%s 行情 ×%.2f", tag, row.MarketMult).Style(s.FontSize(11), s.TextColor(s.Hex("#a5661b")), s.Padding(1, 7), s.Radius(999), s.Background(s.Hex("#fdf3e3")))
						}
					})
				})
			})
		})
		ui.Box().Style(s.Width(priceWidth), s.Padding(11, 14), s.Align(s.End)).Children(func() {
			ui.Column().Style(s.Width(s.Fill), s.Gap(2)).Children(func() {
				ui.Text(a.fmtCount(row.EffectivePrice)).Style(s.FontSize(13), s.FontWeight(s.Bold), s.TextAlign(s.End))
				// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
				if row.MarketMult > 1 {
					// TODO(mygo 1.0): .TextColor(a.pal.muted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Text("原 "+a.fmtCount(row.Food.SellPrice)).Style(s.FontSize(11), s.TextColor(a.pal.muted), s.TextAlign(s.End), s.NoWrap(true))
				}
			})
		})
		ui.Box().Style(s.Width(plotWidth), s.Padding(11, 14), s.Align(s.End)).Children(func() {
			ui.Text(cookPlotHoursText(row.TotalPlotHours)).Style(s.FontSize(13), s.TextAlign(s.End), s.NoWrap(true))
		})
		ui.Box().Style(s.Width(rateWidth), s.Padding(11, 14), s.Align(s.End)).Children(func() {
			text := ui.Textf("%.1f", row.CoinsPerPlotHour).Style(s.FontSize(13), s.FontWeight(s.Bold), s.TextAlign(s.End), s.NoWrap(true))
			if row.CoinsPerPlotHour > 0 {
				// TODO(mygo 1.0): .TextColor is an attribute now: put s.TextColor(…) in the element's Style, given a signal or a function of the state
				text.TextColor(a.pal.accent)
			}
		})
		ui.Box().Style(s.Width(cookWidth), s.Padding(11, 14), s.Align(s.End)).Children(func() {
			ui.Text(cookDurationText(row.CookSec)).Style(s.FontSize(13), s.TextAlign(s.End), s.NoWrap(true))
		})
		ui.Box().Style(s.Width(stockWidth), s.Padding(11, 14), s.Align(s.End)).Children(func() {
			ui.Column().Style(s.Width(s.Fill), s.Gap(2)).Children(func() {
				// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
				if row.InventoryCraftable > 0 {
					ui.Textf("%s 份", a.fmtCount(row.InventoryCraftable)).Style(s.FontSize(13), s.TextAlign(s.End))
					// TODO(mygo 1.0): .TextColor(a.pal.muted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Text(a.fmtCount(row.InventoryValue)+" 币").Style(s.FontSize(11), s.TextColor(a.pal.muted), s.TextAlign(s.End))
				} else {
					// TODO(mygo 1.0): .TextColor(a.pal.muted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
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
	// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
	if b.Hovered() && !selected {
		// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
		b.Background(mixColor(a.pal.accentSoft, a.pal.paper, 0.55))
	}
	// TODO(mygo 1.0): this handler changes a.homeState.selected, a.homeState.crafts, a.homeState.deduct, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
	b.OnClick(func() {
		a.homeState.selected = row.Food.ID
		a.homeState.crafts = 10
		a.homeState.deduct = true
	})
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
func (a *nativeApp) dishPanel(row *cookFoodRow, width, maxHeight float32) {
	// TODO(mygo 1.0): .Background(a.pal.paper) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Border(a.pal.line) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Border(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	ui.ScrollView().Style(s.Width(width), s.MaxHeight(maxHeight), s.Position(s.Sticky), s.Top(12), s.Background(a.pal.paper), s.BorderWidth(1), s.BorderColor(a.pal.line), s.Radius(16), s.Overflow(s.Clip)).Children(func() {
		ui.Column().Style(s.Width(s.Fill)).Children(func() {
			// TODO(mygo 1.0): .BorderColor(a.pal.line) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.BorderColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Row().Style(s.Width(s.Fill), s.Padding(12, 16), s.Align(s.Center), s.BorderColor(a.pal.line), s.BorderWidth(0, 0, 1, 0)).Children(func() {
				// TODO(mygo 1.0): .TextColor(a.pal.muted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Text("料理详情").Style(s.FontSize(12), s.TextColor(a.pal.muted))
				ui.Box().Style(s.Grow(1))
				// TODO(mygo 1.0): .Border(a.pal.line) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Border(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .Background(a.pal.paper) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				b := ui.ButtonBase().Style(s.Padding(3, 9), s.Radius(9), s.BorderWidth(1), s.BorderColor(a.pal.line), s.Background(a.pal.paper)).Children(func() {
					// TODO(mygo 1.0): .TextColor(a.pal.muted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Text("×").Style(s.FontSize(16), s.LineHeight(1), s.TextColor(a.pal.muted))
				})
				// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
				if b.Hovered() {
					// TODO(mygo 1.0): .BorderColor is an attribute now: put s.BorderColor(…) in the element's Style, given a signal or a function of the state
					b.BorderColor(a.pal.accent)
				}
				// TODO(mygo 1.0): this handler changes a.homeState.selected, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
				b.OnClick(func() {
					a.homeState.selected = ""
				})
			})
			ui.Column().Style(s.Width(s.Fill), s.Padding(14, 16, 18, 16), s.Gap(12)).Children(func() {
				a.dishHero(row)
				a.dishFlags(row)
				a.dishInfoSection(row)
				a.dishCraftSection(row)
				a.dishMaterialSection(row)
				a.dishShortageSection(row)
			})
		})
	})
}

func (a *nativeApp) dishHero(row *cookFoodRow) {
	// TODO(mygo 1.0): .Background(a.pal.accentSoft) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(12), s.Padding(14, 16), s.Height(120), s.Background(a.pal.accentSoft), s.Radius(14)).Children(func() {
		ui.Column().Style(s.Grow(1), s.MinWidth(0)).Children(func() {
			// TODO(mygo 1.0): .TextColor(a.pal.accent) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text("料理 · "+cookTierLabel(row.Food.TierLevel)).Style(s.FontSize(11), s.FontWeight(s.Bold), s.TextColor(a.pal.accent))
			ui.Text(row.Food.Name).Style(s.FontSize(19), s.FontWeight(s.Bold), s.LineHeight(1.3), s.Margin(4, 0, 5, 0))
			meta := fmt.Sprintf("售价 %s 币", a.fmtCount(row.EffectivePrice))
			if row.MarketMult > 1 {
				meta = fmt.Sprintf("售价 %s 币 · 原价 %s 币", a.fmtCount(row.EffectivePrice), a.fmtCount(row.BasePrice))
			}
			// TODO(mygo 1.0): .TextColor(a.pal.muted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text(meta).Style(s.FontSize(12), s.TextColor(a.pal.muted), s.Margin(0, 0, 8, 0))
			ui.Row().Style(s.Wrap(true), s.Gap(5)).Children(func() {
				// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
				if row.MarketMult > 1 {
					tag := "行情"
					if row.MatchedTag != "" {
						tag = row.MatchedTag
					}
					// TODO(mygo 1.0): .TextColor(a.pal.accent) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					// TODO(mygo 1.0): .Background(mixColor(a.pal.paper, a.pal.accentSoft, 0.72)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Textf("%s ×%.2f", tag, row.MarketMult).Style(s.FontSize(11), s.FontWeight(s.Bold), s.TextColor(a.pal.accent), s.Padding(1, 7), s.Radius(999), s.Background(mixColor(a.pal.paper, a.pal.accentSoft, 0.72)))
				}
				label := "含辅料"
				if row.IsPureFarm {
					label = "纯种植"
				}
				// TODO(mygo 1.0): .TextColor(a.pal.accent) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .Background(mixColor(a.pal.paper, a.pal.accentSoft, 0.72)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Text(label).Style(s.FontSize(11), s.FontWeight(s.Bold), s.TextColor(a.pal.accent), s.Padding(1, 7), s.Radius(999), s.Background(mixColor(a.pal.paper, a.pal.accentSoft, 0.72)))
			})
		})
		ui.Box().Style(s.Width(92), s.Height(92), s.NoShrink(true)).Children(func() {
			a.image(nativeDataImagePath(row.Food.Image), 92, 92, nativeInitial(row.Food.Name))
		})
	})
}

func (a *nativeApp) dishThumb(path, name string, size, radius float32) {
	// TODO(mygo 1.0): .Background(a.pal.canvas) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	ui.Box().Style(s.Width(size), s.Height(size), s.Background(a.pal.canvas), s.Radius(radius), s.Overflow(s.Clip)).Children(func() {
		a.image(nativeDataImagePath(path), size, size, nativeInitial(name))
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
	// TODO(mygo 1.0): .Background(a.pal.canvas) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	ui.Row().Style(s.Align(s.Center), s.Padding(2, 9), s.Radius(7), s.Background(a.pal.canvas)).Children(func() {
		// TODO(mygo 1.0): .TextColor(a.pal.muted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Text(label).Style(s.FontSize(11.5), s.TextColor(a.pal.muted))
		if value != "" {
			// TODO(mygo 1.0): .TextColor(a.pal.ink) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text(value).Style(s.FontSize(11.5), s.FontWeight(s.Bold), s.TextColor(a.pal.ink))
		}
		if suffix != "" {
			// TODO(mygo 1.0): .TextColor(a.pal.muted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text(suffix).Style(s.FontSize(11.5), s.TextColor(a.pal.muted))
		}
	})
}

func (a *nativeApp) dishInfoSection(row *cookFoodRow) {
	plan := a.recipePlan(row.Food.ID, 1, false)
	ui.Column().Style(s.Width(s.Fill), s.Gap(8)).Children(func() {
		// TODO(mygo 1.0): .TextColor(a.pal.accent) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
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
		materials := "—"
		if plan != nil {
			materials = fmt.Sprintf("%d 种", len(plan.Rows))
		}
		info = append(info, [2]string{"配方材料", materials})
		var crops []string
		for _, crop := range row.Crops {
			crops = append(crops, crop.Name)
		}
		// TODO(mygo 1.0): this loop runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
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
		// TODO(mygo 1.0): .BorderColor(a.pal.line) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.BorderColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(8), s.Padding(7, 0), s.BorderColor(a.pal.line), s.BorderWidth(0, 0, 1, 0)).Children(func() {
			// TODO(mygo 1.0): .TextColor(a.pal.muted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text(label).Style(s.Width(72), s.FontSize(12), s.TextColor(a.pal.muted), s.NoWrap(true))
			ui.Text(value).Style(s.Grow(1), s.FontSize(13))
		})
	})
}

func (a *nativeApp) dishInfoWide(label, value string) {
	// TODO(mygo 1.0): .BorderColor(a.pal.line) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.BorderColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(8), s.Padding(7, 0), s.BorderColor(a.pal.line), s.BorderWidth(0, 0, 1, 0)).Children(func() {
		// TODO(mygo 1.0): .TextColor(a.pal.muted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Text(label).Style(s.Width(72), s.FontSize(12), s.TextColor(a.pal.muted), s.NoWrap(true))
		ui.Text(value).Style(s.Grow(1), s.FontSize(13))
	})
}

func (a *nativeApp) dishCraftSection(row *cookFoodRow) {
	ui.Column().Style(s.Width(s.Fill), s.Gap(8)).Children(func() {
		// TODO(mygo 1.0): .TextColor(a.pal.accent) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Text("制作份数").Style(s.FontSize(13), s.FontWeight(s.Bold), s.TextColor(a.pal.accent))
		// TODO(mygo 1.0): .Background(a.pal.paper) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Border(a.pal.line) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Border(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Row().Style(s.Width(s.Fill), s.Padding(10, 12), s.Gap(14), s.Background(a.pal.paper), s.BorderWidth(1), s.BorderColor(a.pal.line), s.Radius(14), s.Align(s.Center), s.Wrap(true)).Children(func() {
			ui.Row().Style(s.Align(s.Center), s.Gap(6)).Children(func() {
				// TODO(mygo 1.0): .TextColor(a.pal.muted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Text("份数").Style(s.FontSize(13), s.TextColor(a.pal.muted), s.NoWrap(true))
				ui.Box().Style(s.Width(60), s.NoShrink(true)).Children(func() {
					a.numberField("crafts", &a.homeState.crafts, 1, 999, 52, 13, 30, 8, 4)
				})
			})
			// TODO(mygo 1.0): ui.Checkbox takes a signal in 1.0, not a pointer: keep a.homeState.deduct in a *ui.Signal and pass it
			ui.Checkbox(&a.homeState.deduct, "抵扣库存")
			// TODO(mygo 1.0): .TextColor(a.pal.muted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Textf("合计 %s · %s 币", cookPlotHoursText(row.TotalPlotHours*a.homeState.crafts),
				a.fmtCount(row.EffectivePrice*a.homeState.crafts)).Style(s.FontSize(12), s.TextColor(a.pal.muted), s.NoWrap(true))
		})
	})
}

func (a *nativeApp) dishMaterialSection(row *cookFoodRow) {
	plan := a.recipePlan(row.Food.ID, a.homeState.crafts, a.homeState.deduct)
	ui.Column().Style(s.Width(s.Fill), s.Gap(8)).Children(func() {
		// TODO(mygo 1.0): .TextColor(a.pal.accent) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Text("配方材料").Style(s.FontSize(13), s.FontWeight(s.Bold), s.TextColor(a.pal.accent))
		// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
		if plan == nil {
			// TODO(mygo 1.0): .TextColor(a.pal.muted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text("这个料理没有配方数据。").Style(s.FontSize(12), s.TextColor(a.pal.muted))
			return
		}
		// TODO(mygo 1.0): .Border(a.pal.line) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Border(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Column().Style(s.Width(s.Fill), s.BorderWidth(1), s.BorderColor(a.pal.line), s.Radius(14), s.Overflow(s.Clip)).Children(func() {
			// TODO(mygo 1.0): .Background(a.pal.paper) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .BorderColor(a.pal.line) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.BorderColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Row().Style(s.Width(s.Fill), s.Height(38), s.Align(s.Center), s.Background(a.pal.paper), s.BorderColor(a.pal.line), s.BorderWidth(0, 0, 1, 0)).Children(func() {
				a.dishHeadCell("材料", 46, false)
				a.dishHeadCell("需要", 18, true)
				a.dishHeadCell("库存", 18, true)
				a.dishHeadCell("还缺", 18, true)
			})
			// TODO(mygo 1.0): this loop runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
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
				// TODO(mygo 1.0): .BorderWidth(borderBottom(i == len(plan.Rows)-1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.BorderWidth(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .BorderColor(a.pal.line) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.BorderColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Row().Style(s.Width(s.Fill), s.Height(40), s.Align(s.Center), s.BorderColor(a.pal.line), s.BorderWidth(0, 0, borderBottom(i == len(plan.Rows)-1), 0)).Children(func() {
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
						text := ui.Text(missingText).Style(s.FontSize(13), s.TextAlign(s.End), s.NoWrap(true))
						if a.homeState.deduct && missing > 0 {
							// TODO(mygo 1.0): .Bold is an attribute now: put s.Bold(…) in the element's Style, given a signal or a function of the state
							// TODO(mygo 1.0): .TextColor is an attribute now: put s.TextColor(…) in the element's Style, given a signal or a function of the state
							text.TextColor(a.pal.accent).Bold()
						}
					})
				})
			}
		})
	})
}

func (a *nativeApp) dishHeadCell(text string, percent float32, right bool) {
	box := ui.Box().Style(s.Grow(percent), s.Padding(10, 14))
	if right {
		// TODO(mygo 1.0): .AlignItems is an attribute now: put s.AlignItems(…) in the element's Style, given a signal or a function of the state
		box.AlignItems(s.End)
	}
	box.Children(func() {
		// TODO(mygo 1.0): .TextColor(a.pal.muted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		t := ui.Text(text).Style(s.FontSize(12), s.FontWeight(s.Bold), s.TextColor(a.pal.muted), s.NoWrap(true), s.Ellipsis(text))
		if right {
			// TODO(mygo 1.0): .TextAlign is an attribute now: put s.TextAlign(…) in the element's Style, given a signal or a function of the state
			t.TextAlign(s.End)
		}
	})
}

func (a *nativeApp) dishCell(text string, percent float32, right bool) {
	box := ui.Box().Style(s.Grow(percent), s.Padding(11, 14))
	if right {
		// TODO(mygo 1.0): .AlignItems is an attribute now: put s.AlignItems(…) in the element's Style, given a signal or a function of the state
		box.AlignItems(s.End)
	}
	box.Children(func() {
		t := ui.Text(text).Style(s.FontSize(13), s.NoWrap(true), s.Ellipsis(text))
		if right {
			// TODO(mygo 1.0): .TextAlign is an attribute now: put s.TextAlign(…) in the element's Style, given a signal or a function of the state
			t.TextAlign(s.End)
		}
	})
}

func (a *nativeApp) dishShortageSection(row *cookFoodRow) {
	plan := a.recipePlan(row.Food.ID, a.homeState.crafts, a.homeState.deduct)
	ui.Column().Style(s.Width(s.Fill), s.Gap(8)).Children(func() {
		// TODO(mygo 1.0): .TextColor(a.pal.accent) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Text("缺料的底层来源").Style(s.FontSize(13), s.FontWeight(s.Bold), s.TextColor(a.pal.accent))
		if plan == nil {
			return
		}
		// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
		if len(plan.Shortage) == 0 {
			// TODO(mygo 1.0): .TextColor(a.pal.muted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text("库存够做，没有缺料。").Style(s.FontSize(12), s.TextColor(a.pal.muted), s.Padding(6, 0))
			return
		}
		// TODO(mygo 1.0): .Border(a.pal.line) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Border(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Column().Style(s.Width(s.Fill), s.BorderWidth(1), s.BorderColor(a.pal.line), s.Radius(14), s.Overflow(s.Clip)).Children(func() {
			// TODO(mygo 1.0): .Background(a.pal.paper) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .BorderColor(a.pal.line) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.BorderColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Row().Style(s.Width(s.Fill), s.Height(38), s.Align(s.Center), s.Background(a.pal.paper), s.BorderColor(a.pal.line), s.BorderWidth(0, 0, 1, 0)).Children(func() {
				a.dishHeadCell("材料", 56, false)
				a.dishHeadCell("类型", 22, false)
				a.dishHeadCell("还缺", 22, true)
			})
			// TODO(mygo 1.0): this loop runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
			for i, item := range plan.Shortage {
				kind := "材料"
				switch item.Kind {
				case "crop":
					kind = "作物"
				case "semi":
					kind = "半成品"
				}
				// TODO(mygo 1.0): .BorderWidth(borderBottom(i == len(plan.Shortage)-1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.BorderWidth(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .BorderColor(a.pal.line) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.BorderColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Row().Style(s.Width(s.Fill), s.Height(40), s.Align(s.Center), s.BorderColor(a.pal.line), s.BorderWidth(0, 0, borderBottom(i == len(plan.Shortage)-1), 0)).Children(func() {
					a.dishCell(item.Name, 56, false)
					a.dishCell(kind, 22, false)
					a.dishCell(cookFmtQty(item.Qty), 22, true)
				})
			}
		})
	})
}

func (a *nativeApp) openDishByID(id string) {
	a.homeState.tab = 0
	a.homeState.foodFilter = 0
	a.homeState.tier = "全部"
	a.homeState.query = ""
	a.homeState.selected = id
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
					a.cookChip(label, a.homeState.cropFilter == index, func() { a.homeState.cropFilter = index })
				}
			})
			ui.Box().Style(s.Grow(1))
			// TODO(mygo 1.0): ui.SearchField takes a signal in 1.0, not a pointer: keep a.homeState.cropQuery in a *ui.Signal and pass it
			// TODO(mygo 1.0): .Background(a.pal.canvas) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Border(a.pal.line) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Border(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.SearchField(&a.homeState.cropQuery).
				Placeholder("搜索作物或种子").Style(s.Width(280), s.Height(32), s.FontSize(13), s.Background(a.pal.canvas), s.BorderWidth(1), s.BorderColor(a.pal.line), s.Radius(8), s.Padding(7, 10))

		})
		// TODO(mygo 1.0): .Background(a.pal.paper) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Border(a.pal.line) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Border(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Column().Style(s.Width(s.Fill), s.Background(a.pal.paper), s.BorderWidth(1), s.BorderColor(a.pal.line), s.Radius(14), s.Overflow(s.Clip)).Children(func() {
			// TODO(mygo 1.0): .Background(a.pal.paper) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .BorderColor(a.pal.line) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.BorderColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Row().Style(s.Width(s.Fill), s.Height(38), s.Align(s.Center), s.Background(a.pal.paper), s.BorderColor(a.pal.line), s.BorderWidth(0, 0, 1, 0)).Children(func() {
				a.cropHeaderCell("种子", 30, false)
				a.cropHeaderCell("田地", 16, false)
				a.cropHeaderCell("生长时间", 16, true)
				a.cropHeaderCell("有效亩产", 16, true)
				a.cropHeaderCell("田·时 / 份", 22, true)
			})
			ui.Column().Style(s.Width(s.Fill)).Children(func() {
				// TODO(mygo 1.0): this loop runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
				for i, seed := range rows {
					// TODO(mygo 1.0): .BorderWidth(borderBottom(i == len(rows)-1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.BorderWidth(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					// TODO(mygo 1.0): .BorderColor(a.pal.line) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.BorderColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.BorderColor(a.pal.line), s.BorderWidth(0, 0, borderBottom(i == len(rows)-1), 0)).Children(func() {
						ui.Box().Style(s.Grow(30), s.Padding(11, 14)).Children(func() {
							ui.Column().Style(s.Width(s.Fill), s.Gap(2)).Children(func() {
								// TODO(mygo 1.0): .Ellipsis(seed.Seed.Name) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Ellipsis(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
								ui.Text(seed.Seed.Name).Style(s.FontSize(13), s.FontWeight(s.Bold), s.Ellipsis(seed.Seed.Name))
								// TODO(mygo 1.0): .TextColor(a.pal.muted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
								// TODO(mygo 1.0): .Ellipsis(seed.Metrics.CropName) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Ellipsis(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
								ui.Text(seed.Metrics.CropName).Style(s.FontSize(12), s.TextColor(a.pal.muted), s.Ellipsis(seed.Metrics.CropName))
							})
						})
						ui.Box().Style(s.Grow(16), s.Padding(11, 14)).Children(func() {
							// TODO(mygo 1.0): .Ellipsis(strings.Join(seed.Seed.Fields, " / ")) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Ellipsis(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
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
						ui.Box().Style(s.Grow(22), s.Padding(11, 14), s.Align(s.End)).Children(func() {
							ui.Text(cookPlotHoursText(seed.Metrics.PlotHoursPerUnit)).Style(s.FontSize(13), s.TextAlign(s.End), s.NoWrap(true))
						})
					})
				}
			})
		})
		// TODO(mygo 1.0): .TextColor(a.pal.muted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Text("有效亩产已按当前良田比例、土壤科技折算；生长时间为提速后的估算。").
			Style(s.FontSize(12), s.TextColor(a.pal.muted))
	})
}

func (a *nativeApp) cropHeaderCell(label string, weight float32, right bool) {
	box := ui.Box().Style(s.Grow(weight), s.Padding(10, 14))
	if right {
		// TODO(mygo 1.0): .AlignItems is an attribute now: put s.AlignItems(…) in the element's Style, given a signal or a function of the state
		box.AlignItems(s.End)
	}
	box.Children(func() {
		// TODO(mygo 1.0): .TextColor(a.pal.muted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		text := ui.Text(label).Style(s.FontSize(12), s.FontWeight(s.Bold), s.TextColor(a.pal.muted), s.NoWrap(true))
		if right {
			// TODO(mygo 1.0): .TextAlign is an attribute now: put s.TextAlign(…) in the element's Style, given a signal or a function of the state
			text.TextAlign(s.End)
		}
	})
}

// —— 推荐 ——

func (a *nativeApp) homePlan() {
	c := ui.Current()
	plan := a.recommend()
	ui.Column().Style(s.Width(s.Fill), s.Gap(14)).Children(func() {
		a.planHead(plan)
		a.marketStrip()
		// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
		if a.homeState.noticeText != "" {
			// TODO(mygo 1.0): .TextColor(a.pal.muted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text(a.homeState.noticeText).Style(s.FontSize(12), s.TextColor(a.pal.muted))
		}
		// TODO(mygo 1.0): c.Size() returns a ui.Reader[ui.Size] (.Get().Width, .Get().Height) in 1.0: read it with Get in a binding to follow it
		width, _ := c.Size()
		planMetricWidth := (width - 80 - 12) / 2
		ui.Row().Style(s.Width(s.Fill), s.Height(100), s.Margin(5, 0, 5, 0), s.Gap(12), s.Align(s.Stretch)).Children(func() {
			a.homeMetric("预计收入", a.fmtCount(plan.TotalCoins)+" 币", fmt.Sprintf("%.1f 份料理", plan.TotalDishes), planMetricWidth)
			a.homeMetric("田·时占用", fmt.Sprintf("%.1f / %.0f 田·时", plan.UsedPlotHours, plan.BudgetPlotHours),
				fmt.Sprintf("%d 块 × %.0f 小时", a.settings.NormalPlots+a.settings.FertilePlots, a.homeState.planHours), planMetricWidth)
		})
		ui.Column().Style(s.Width(s.Fill), s.Gap(6)).Children(func() {
			// TODO(mygo 1.0): .Background(a.pal.paper) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Border(a.pal.line) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Border(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Row().Style(s.Width(s.Fill), s.Padding(12, 16), s.Background(a.pal.paper), s.BorderWidth(1), s.BorderColor(a.pal.line), s.Radius(14), s.Wrap(true), s.Gap(14), s.Align(s.Center)).Children(func() {
				// TODO(mygo 1.0): ui.Checkbox takes a signal in 1.0, not a pointer: keep a.homeState.planUseStock in a *ui.Signal and pass it
				ui.Checkbox(&a.homeState.planUseStock, "用现有库存")
				// TODO(mygo 1.0): ui.Checkbox takes a signal in 1.0, not a pointer: keep a.homeState.planShopSeeds in a *ui.Signal and pass it
				ui.Checkbox(&a.homeState.planShopSeeds, "计入每日买种")
				// TODO(mygo 1.0): ui.Checkbox takes a signal in 1.0, not a pointer: keep a.homeState.planAllowAux in a *ui.Signal and pass it
				ui.Checkbox(&a.homeState.planAllowAux, "允许缺辅助料")
				// TODO(mygo 1.0): ui.Checkbox takes a signal in 1.0, not a pointer: keep a.homeState.planBoosted in a *ui.Signal and pass it
				ui.Checkbox(&a.homeState.planBoosted, "只看行情加成")
				// TODO(mygo 1.0): .TextColor(a.pal.muted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Textf("%d 种料理 · %d 种种子", len(plan.Dishes), len(plan.Plants)).
					Style(s.FontSize(12), s.TextColor(a.pal.muted))
			})
			ui.Row().Style(s.Width(s.Fill), s.Gap(12), s.Align(s.Stretch)).Children(func() {
				a.planDishPanel(plan, width/2-6)
				a.planPlantPanel(plan, width/2-6)
			})
		})
		// TODO(mygo 1.0): .TextColor(a.pal.muted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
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
			// TODO(mygo 1.0): .TextColor(a.pal.muted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text(summary).Style(s.FontSize(12), s.TextColor(a.pal.muted))
		})
		ui.Row().Style(s.Align(s.Center), s.Gap(8)).Children(func() {
			// TODO(mygo 1.0): .TextColor(a.pal.muted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text("计划时长").Style(s.FontSize(13), s.TextColor(a.pal.muted))
			ui.Box().Style(s.Width(70), s.NoShrink(true)).Children(func() {
				a.numberField("planHours", &a.homeState.planHours, 1, 48, 62, 13, 30, 8, 4)
			})
			// TODO(mygo 1.0): .TextColor(a.pal.muted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text("小时").Style(s.FontSize(13), s.TextColor(a.pal.muted))
			// TODO(mygo 1.0): .Background(a.pal.accentFill) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.ButtonBase().Style(s.Padding(7, 14), s.Radius(9), s.Background(a.pal.accentFill), s.Cursor(s.CursorPointer)).
				Children(func() {
					ui.Text("重算").Style(s.FontSize(13), s.FontWeight(s.Bold), s.TextColor(s.Hex("#ffffff")))
				})
		})
	})
}

func (a *nativeApp) marketStrip() {
	// TODO(mygo 1.0): .Background(a.pal.paper) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Border(a.pal.line) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Border(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Wrap(true), s.Gap(8), s.Padding(10, 14), s.Margin(6, 0, 16, 0), s.Background(a.pal.paper), s.BorderWidth(1), s.BorderColor(a.pal.line), s.Radius(14)).Children(func() {
		// TODO(mygo 1.0): .TextColor(a.pal.muted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Text("今日特价").Style(s.FontSize(12.5), s.TextColor(a.pal.muted), s.NoWrap(true))
		var tags []string
		for tag, value := range a.settings.MarketBoosts {
			if value > 1 {
				tags = append(tags, fmt.Sprintf("%s ×%.2f", tag, value))
			}
		}
		sort.Strings(tags)
		if len(tags) == 0 {
			// TODO(mygo 1.0): .TextColor(a.pal.muted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text("没有加成").Style(s.FontSize(12.5), s.TextColor(a.pal.muted))
		} else {
			for _, tag := range tags {
				// TODO(mygo 1.0): .TextColor(a.pal.accent) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .Background(a.pal.accentSoft) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Text(tag).Style(s.FontSize(12.5), s.FontWeight(s.Bold), s.TextColor(a.pal.accent), s.Padding(0, 7), s.Radius(999), s.Background(a.pal.accentSoft))
			}
		}
		// TODO(mygo 1.0): .TextColor(a.pal.muted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Text("明日").Style(s.FontSize(12.5), s.TextColor(a.pal.muted))
		tomorrow := "—"
		if len(a.settings.TomorrowTags) > 0 {
			tomorrow = strings.Join(a.settings.TomorrowTags, " · ")
		}
		// TODO(mygo 1.0): .TextColor(a.pal.ink) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Text(tomorrow).Style(s.FontSize(12.5), s.TextColor(a.pal.ink))
		date := "未同步"
		if a.settings.MarketDate != "" {
			date = "同步 " + a.settings.MarketDate
		}
		// TODO(mygo 1.0): .TextColor(a.pal.muted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Text(date).Style(s.FontSize(12.5), s.TextColor(a.pal.muted))
		ui.Box().Style(s.Grow(1))
		labels := []string{"今日实价", "明日预估", "手动倍率"}
		// TODO(mygo 1.0): ui.Select takes a signal in 1.0, not a pointer: keep a.homeState.marketLabel in a *ui.Signal and pass it
		// TODO(mygo 1.0): .Background(a.pal.canvas) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Border(a.pal.line) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Border(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Select(&a.homeState.marketLabel, labels).Style(s.FontSize(12), s.Height(26), s.Background(a.pal.canvas), s.BorderWidth(1), s.BorderColor(a.pal.line), s.Radius(8), s.Padding(0, 6))
		a.applyMarketLabel()
		if a.homeState.marketLabel == "手动倍率" {
			a.numberField("multiplier", &a.homeState.multiplier, 1, 3, 64, 12, 26, 6, 2)
		}
		// TODO(mygo 1.0): .Border(a.pal.line) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Border(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Background(a.pal.paper) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		sync := ui.ButtonBase().Style(s.Padding(4, 10), s.Radius(8), s.BorderWidth(1), s.BorderColor(a.pal.line), s.Background(a.pal.paper)).Children(func() {
			// TODO(mygo 1.0): .TextColor(a.pal.ink) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text("同步").Style(s.FontSize(12), s.TextColor(a.pal.ink))
		})
		// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
		if sync.Hovered() {
			// TODO(mygo 1.0): .BorderColor is an attribute now: put s.BorderColor(…) in the element's Style, given a signal or a function of the state
			sync.BorderColor(a.pal.accent)
		}
		sync.OnClick(func() {
			a.syncMarket()
		})
		// TODO(mygo 1.0): .Border(a.pal.line) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Border(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		clear := ui.ButtonBase().Style(s.Padding(4, 10), s.Radius(8), s.BorderWidth(1), s.BorderColor(a.pal.line), s.Background(s.Transparent)).Children(func() {
			// TODO(mygo 1.0): .TextColor(a.pal.muted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text("清空").Style(s.FontSize(12), s.TextColor(a.pal.muted))
		})
		// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
		if clear.Hovered() {
			// TODO(mygo 1.0): .BorderColor is an attribute now: put s.BorderColor(…) in the element's Style, given a signal or a function of the state
			clear.BorderColor(a.pal.accent)
		}
		// TODO(mygo 1.0): this handler changes a.settings.MarketBoosts, a.settings.MarketDate, a.settings.TodayMarketTags, a.settings.TomorrowTags, a.homeState.onlinePrices, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
		clear.OnClick(func() {
			a.settings.MarketBoosts = map[string]float64{}
			a.settings.MarketDate = ""
			a.settings.TodayMarketTags = nil
			a.settings.TomorrowTags = nil
			a.homeState.onlinePrices = nil
			a.saveCookSettings()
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
		for _, tag := range a.settings.TodayMarketTags {
			boosts[tag] = 1.35
		}
	case 1:
		for _, tag := range a.settings.TomorrowTags {
			boosts[tag] = 1.35
		}
	default:
		mult := math.Max(1, math.Min(3, a.homeState.multiplier))
		tagSet := map[string]bool{}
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
		a.homeState.multiApplied = a.homeState.multiplier
	}
	a.settings.MarketBoosts = boosts
	a.saveCookSettings()
}

func (a *nativeApp) syncMarket() {
	result, err := (InventoryService{}).SyncOnlineMarket()
	if err != nil {
		a.homeState.noticeText = "行情同步失败：" + err.Error()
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
	a.homeState.onlinePrices = result.ItemPrices
	a.homeState.noticeText = fmt.Sprintf("已同步 %s：%s（×%.2f）", result.Date, strings.Join(tags, "、"), result.DefaultMult)
	a.saveCookSettings()
}

func (a *nativeApp) planDishPanel(plan *cookPlan, width float32) {
	// TODO(mygo 1.0): .Background(a.pal.paper) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Border(a.pal.line) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Border(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	ui.Column().Style(s.Width(width), s.Padding(14, 16), s.Gap(10), s.Background(a.pal.paper), s.BorderWidth(1), s.BorderColor(a.pal.line), s.Radius(14), s.Overflow(s.Clip)).Children(func() {
		ui.Text("排产料理").Style(s.FontSize(14), s.FontWeight(s.Bold))
		// TODO(mygo 1.0): .Background(a.pal.paper) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .BorderColor(a.pal.line) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.BorderColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Row().Style(s.Width(s.Fill), s.Height(38), s.Align(s.Center), s.Background(a.pal.paper), s.BorderColor(a.pal.line), s.BorderWidth(0, 0, 1, 0)).Children(func() {
			a.planHeadCell("料理", 52, false)
			a.planHeadCell("份数", 16, true)
			a.planHeadCell("收入", 16, true)
			a.planHeadCell("来源", 16, true)
		})
		ui.Column().Style(s.Width(s.Fill)).Children(func() {
			// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
			if len(plan.Dishes) == 0 {
				reason := "当前条件下排不出料理，试试放宽库存或买种限制。"
				if a.homeState.planBoosted {
					reason = "「只看行情加成」开着，但当前没有命中加成标签的料理。"
				}
				// TODO(mygo 1.0): .TextColor(a.pal.muted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Text(reason).Style(s.FontSize(12), s.TextColor(a.pal.muted))
				return
			}
			lastDish := len(plan.Dishes)
			if lastDish > 12 {
				lastDish = 12
			}
			// TODO(mygo 1.0): this loop runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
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
				// TODO(mygo 1.0): .BorderWidth(borderBottom(i == lastDish-1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.BorderWidth(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .BorderColor(a.pal.line) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.BorderColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Row().Style(s.Width(s.Fill), s.Height(40), s.Align(s.Center), s.BorderColor(a.pal.line), s.BorderWidth(0, 0, borderBottom(i == lastDish-1), 0)).Children(func() {
					name := item.Food.Food.Name
					deal := item.Food.MatchedTag != "" && item.Food.MarketMult > 1
					a.planDishNameCell(name, deal, 52)
					a.planCell(fmt.Sprintf("≈ %s", a.fmtCount(math.Round(item.Qty))), 16, true)
					a.planCell(a.fmtCount(item.Revenue), 16, true)
					a.planCellMuted(origin, 16, true)
				})
			}
		})
	})
}

func (a *nativeApp) planPlantPanel(plan *cookPlan, width float32) {
	// TODO(mygo 1.0): .Background(a.pal.paper) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Border(a.pal.line) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Border(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	ui.Column().Style(s.Width(width), s.Padding(14, 16), s.Gap(10), s.Background(a.pal.paper), s.BorderWidth(1), s.BorderColor(a.pal.line), s.Radius(14), s.Overflow(s.Clip)).Children(func() {
		ui.Text("需要种的种子").Style(s.FontSize(14), s.FontWeight(s.Bold))
		// TODO(mygo 1.0): .Background(a.pal.paper) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .BorderColor(a.pal.line) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.BorderColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Row().Style(s.Width(s.Fill), s.Height(38), s.Align(s.Center), s.Background(a.pal.paper), s.BorderColor(a.pal.line), s.BorderWidth(0, 0, 1, 0)).Children(func() {
			a.planHeadCell("种子", 44, false)
			a.planHeadCell("播种", 14, true)
			a.planHeadCell("预计收获", 14, true)
			a.planHeadCell("买种", 18, true)
			a.planHeadCell("建议块数", 14, true)
		})
		ui.Column().Style(s.Width(s.Fill)).Children(func() {
			// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
			if len(plan.Plants) == 0 {
				// TODO(mygo 1.0): .TextColor(a.pal.muted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Text("这一轮不需要新种植。").Style(s.FontSize(12), s.TextColor(a.pal.muted))
				return
			}
			lastPlant := len(plan.Plants)
			if lastPlant > 12 {
				lastPlant = 12
			}
			// TODO(mygo 1.0): this loop runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
			for i, item := range plan.Plants {
				if i >= 12 {
					break
				}
				buy := "库存"
				if item.FromShop > 0 {
					buy = fmt.Sprintf("%.0f 包 / %s 币", item.ShopPacks, a.fmtCount(item.ShopCost))
				}
				// TODO(mygo 1.0): .BorderWidth(borderBottom(i == lastPlant-1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.BorderWidth(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .BorderColor(a.pal.line) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.BorderColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Row().Style(s.Width(s.Fill), s.Height(40), s.Align(s.Center), s.BorderColor(a.pal.line), s.BorderWidth(0, 0, borderBottom(i == lastPlant-1), 0)).Children(func() {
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
	box := ui.Box().Style(s.Grow(percent), s.Padding(10, 14))
	if right {
		// TODO(mygo 1.0): .AlignItems is an attribute now: put s.AlignItems(…) in the element's Style, given a signal or a function of the state
		box.AlignItems(s.End)
	}
	box.Children(func() {
		// TODO(mygo 1.0): .TextColor(a.pal.muted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		t := ui.Text(text).Style(s.FontSize(12), s.TextColor(a.pal.muted), s.NoWrap(true), s.Ellipsis(text))
		if right {
			// TODO(mygo 1.0): .TextAlign is an attribute now: put s.TextAlign(…) in the element's Style, given a signal or a function of the state
			t.TextAlign(s.End)
		}
	})
}

func (a *nativeApp) planDishNameCell(name string, deal bool, percent float32) {
	ui.Box().Style(s.Grow(percent), s.Padding(11, 14)).Children(func() {
		ui.Row().Style(s.Align(s.Center), s.Gap(6)).Children(func() {
			ui.Text(name).Style(s.FontSize(13), s.NoWrap(true), s.Ellipsis(name))
			if deal {
				// TODO(mygo 1.0): .TextColor(a.pal.accent) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .Background(a.pal.accentSoft) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Text("特价").Style(s.FontSize(11), s.FontWeight(s.Bold), s.TextColor(a.pal.accent), s.Padding(0, 6), s.Radius(999), s.Background(a.pal.accentSoft))
			}
		})
	})
}

func (a *nativeApp) planCell(text string, percent float32, right bool) {
	box := ui.Box().Style(s.Grow(percent), s.Padding(11, 14))
	if right {
		// TODO(mygo 1.0): .AlignItems is an attribute now: put s.AlignItems(…) in the element's Style, given a signal or a function of the state
		box.AlignItems(s.End)
	}
	box.Children(func() {
		t := ui.Text(text).Style(s.FontSize(13), s.NoWrap(true), s.Ellipsis(text))
		if right {
			// TODO(mygo 1.0): .TextAlign is an attribute now: put s.TextAlign(…) in the element's Style, given a signal or a function of the state
			t.TextAlign(s.End)
		}
	})
}

func (a *nativeApp) planCellMuted(text string, percent float32, right bool) {
	box := ui.Box().Style(s.Grow(percent), s.Padding(11, 14))
	if right {
		// TODO(mygo 1.0): .AlignItems is an attribute now: put s.AlignItems(…) in the element's Style, given a signal or a function of the state
		box.AlignItems(s.End)
	}
	box.Children(func() {
		// TODO(mygo 1.0): .TextColor(a.pal.muted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		t := ui.Text(text).Style(s.FontSize(12), s.TextColor(a.pal.muted), s.NoWrap(true), s.Ellipsis(text))
		if right {
			// TODO(mygo 1.0): .TextAlign is an attribute now: put s.TextAlign(…) in the element's Style, given a signal or a function of the state
			t.TextAlign(s.End)
		}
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
	a.homeState.productionOpen = true
}

func (a *nativeApp) productionDialog() {
	// TODO(mygo 1.0): ui.Modal takes a signal in 1.0, not a pointer: keep a.homeState.productionOpen in a *ui.Signal and pass it
	// TODO(mygo 1.0): ui.Modal is gone: use ui.Dialog(open, func(panel ui.Element) { … })
	ui.Modal(&a.homeState.productionOpen, func() {
		// TODO(mygo 1.0): .Background(a.pal.paper) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Border(a.pal.line) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Border(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Column().Style(s.Width(588), s.Background(a.pal.paper), s.BorderWidth(1), s.BorderColor(a.pal.line), s.Radius(16), s.Overflow(s.Clip)).Children(func() {
			// TODO(mygo 1.0): .BorderColor(a.pal.line) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.BorderColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Row().Style(s.Width(s.Fill), s.Padding(14, 18), s.Align(s.Center), s.BorderColor(a.pal.line), s.BorderWidth(0, 0, 1, 0)).Children(func() {
				ui.Text("奇波与科技").Style(s.FontSize(20), s.FontWeight(s.Bold))
				ui.Box().Style(s.Grow(1))
				// TODO(mygo 1.0): .Border(a.pal.line) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Border(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .Background(a.pal.paper) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				close := ui.ButtonBase().Style(s.Padding(3, 9), s.Radius(9), s.BorderWidth(1), s.BorderColor(a.pal.line), s.Background(a.pal.paper)).Children(func() {
					// TODO(mygo 1.0): .TextColor(a.pal.muted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Text("×").Style(s.FontSize(16), s.LineHeight(1), s.TextColor(a.pal.muted))
				})
				// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
				if close.Hovered() {
					// TODO(mygo 1.0): .BorderColor is an attribute now: put s.BorderColor(…) in the element's Style, given a signal or a function of the state
					close.BorderColor(a.pal.accent)
				}
				// TODO(mygo 1.0): this handler changes a.homeState.productionOpen, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
				close.OnClick(func() {
					a.homeState.productionOpen = false
				})
			})
			ui.Column().Style(s.Width(s.Fill), s.Padding(16, 18, 20, 18), s.Gap(14)).Children(func() {
				ui.Row().Style(s.Width(s.Fill), s.Wrap(true), s.Gap(14)).Children(func() {
					a.productionField("作物成熟提速 %", "prodFarm", &a.homeState.prodFarm, 0, 100)
					a.productionField("加工提速 %", "prodCraft", &a.homeState.prodCraft, 0, 100)
					a.productionField("种植先锋 %", "prodPlant", &a.homeState.prodPlant, 0, 60)
					a.productionField("浇水先锋 %", "prodWater", &a.homeState.prodWater, 0, 60)
					a.productionField("浇水提速 %", "prodWaterSpeed", &a.homeState.prodWaterSpeed, 0, 100)
					a.productionField("省种 %", "prodSeedSave", &a.homeState.prodSeedSave, 0, 80)
					ui.Row().Style(s.Width(190), s.Align(s.Center), s.Gap(6)).Children(func() {
						// TODO(mygo 1.0): .TextColor(a.pal.muted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						ui.Text("土壤科技").Style(s.FontSize(13), s.TextColor(a.pal.muted), s.NoWrap(true))
						// TODO(mygo 1.0): ui.Select takes a signal in 1.0, not a pointer: keep a.homeState.prodSoilLabel in a *ui.Signal and pass it
						// TODO(mygo 1.0): .Background(a.pal.canvas) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						// TODO(mygo 1.0): .Border(a.pal.line) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Border(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						ui.Select(&a.homeState.prodSoilLabel, []string{"未解锁", "Ⅰ +0.1 亩产", "Ⅱ +0.2 亩产"}).
							Style(s.FontSize(13), s.Height(30), s.Background(a.pal.canvas), s.BorderWidth(1), s.BorderColor(a.pal.line), s.Radius(8), s.Padding(4, 8))
						switch a.homeState.prodSoilLabel {
						case "Ⅱ +0.2 亩产":
							a.homeState.prodSoil = 2
						case "Ⅰ +0.1 亩产":
							a.homeState.prodSoil = 1
						default:
							a.homeState.prodSoil = 0
						}
					})
				})
				// TODO(mygo 1.0): .Background(a.pal.paper) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .Border(a.pal.line) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Border(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Row().Style(s.Width(s.Fill), s.Padding(12, 16), s.Background(a.pal.paper), s.BorderWidth(1), s.BorderColor(a.pal.line), s.Radius(14), s.Wrap(true), s.Gap(14), s.Align(s.Center)).Children(func() {
					a.productionCheck(&a.homeState.prodTool1, "农具改良 Ⅰ")
					a.productionCheck(&a.homeState.prodTool2, "农具改良 Ⅱ")
					a.productionCheck(&a.homeState.prodCookMaster, "料理达人 +10% 产出")
					a.productionCheck(&a.homeState.prodCook1, "加工工具 Ⅰ")
					a.productionCheck(&a.homeState.prodCook2, "加工工具 Ⅱ")
				})
				ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Margin(4, 0, 0, 0)).Children(func() {
					// TODO(mygo 1.0): .TextColor(a.pal.muted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Text("这些加成同样作用于作物与推荐。").Style(s.FontSize(12), s.TextColor(a.pal.muted), s.Grow(1))
					// TODO(mygo 1.0): .Background(a.pal.accent) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					done := ui.ButtonBase().Style(s.Padding(7, 14), s.Radius(9), s.Background(a.pal.accent)).Children(func() {
						ui.Text("完成").Style(s.FontSize(13), s.FontWeight(s.Bold), s.TextColor(s.Hex("#ffffff")))
					})
					// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
					if done.Hovered() {
						// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
						done.Background(a.pal.accentFill)
					}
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
		// TODO(mygo 1.0): .TextColor(a.pal.muted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Text(label).Style(s.FontSize(13), s.TextColor(a.pal.muted), s.NoWrap(true))
		ui.Box().Style(s.Width(70), s.NoShrink(true)).Children(func() {
			a.numberField("prod-"+key, value, lo, hi, 62, 13, 30, 8, 4)
		})
	})
}

func (a *nativeApp) productionCheck(value *bool, label string) {
	ui.Box().Style(s.Width(190)).Children(func() {
		ui.Checkbox(value, label)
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
	a.homeState.productionOpen = false
	a.saveCookSettings()
}
