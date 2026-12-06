package main

import (
	"fmt"
	"math"
	"sort"
	"strconv"
	"strings"

	"github.com/egoist/mygo/ui"
)

func (a *nativeApp) homePage(c *ui.Context) {
	_, pageHeight := c.Size()
	detailMaxHeight := detailPanelMaxHeight(pageHeight)
	ui.Scroll(c).Fill().Children(func() {
		ui.Column(c).FillWidth().Padding(0, 40, 48, 40).Gap(16).Children(func() {
			a.homeHeader(c)
			a.homeTabs(c)
			if a.homestead == nil {
				a.notice(c, "烹饪数据没有载入。"+a.errorSuffix(a.homesteadErr))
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
				a.homeCrops(c)
			case 2:
				a.homePlan(c)
			default:
				a.homeIncome(c, detailMaxHeight)
			}
		})
	})
	if a.homeState.productionOpen {
		a.productionDialog(c)
	}
}

func (a *nativeApp) homeHeader(c *ui.Context) {
	ui.Row(c).FillWidth().AlignItems(ui.End).Gap(24).Padding(8, 0, 0, 0).Children(func() {
		ui.Column(c).Grow(1).Gap(1).Children(func() {
			ui.Text(c, "烹饪收益").FontSize(30).Bold().LineHeight(1.2)
			sub := "蓝色星原：旅谣 · 数据加载中…"
			if a.homestead != nil {
				sub = fmt.Sprintf("蓝色星原：旅谣 · %s · %d 料理 / %d 种子",
					a.homestead.Version, a.homestead.Counts.Foods, a.homestead.Counts.Seeds)
			}
			ui.Text(c, sub).FontSize(12).TextColor(a.pal.muted)
		})
		ui.Text(c, "田地与科技只影响收益和作物；行情与特价在「推荐」页；库存统一在顶部「仓库」页看。").
			Width(520).FontSize(12).TextColor(a.pal.muted).TextAlign(ui.End).LineHeight(1.6)
	})
}

func (a *nativeApp) homeTabs(c *ui.Context) {
	a.homeSegmented(c, &a.homeState.tab, []string{"收益", "作物与种子", "推荐"})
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

func (a *nativeApp) homeIncome(c *ui.Context, detailMaxHeight float32) {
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
	ui.Column(c).FillWidth().Gap(14).Children(func() {
		a.homeParams(c)
		a.homeMetrics(c, rows, width-80)
		a.homeIncomeToolbar(c, detailWidth)
		ui.Row(c).FillWidth().Gap(14).AlignItems(ui.Start).Children(func() {
			ui.Box(c).Grow(1).MinWidth(0).Children(func() {
				a.foodTable(c, rows, leftWidth)
			})
			if selected != nil {
				a.dishPanel(c, selected, detailWidth, detailMaxHeight)
			}
		})
		ui.Text(c, "售价按当前行情计算；全田估算取榜首料理满负荷，未扣种子成本，也未计加工瓶颈。").
			FontSize(12).TextColor(a.pal.muted)
	})
}

func (a *nativeApp) homeParams(c *ui.Context) {
	ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(14).Padding(12, 16).
		Background(a.pal.paper).Border(1, a.pal.line).Radius(14).Wrap().Children(func() {
		ui.Row(c).AlignItems(ui.Center).Gap(6).Children(func() {
			ui.Text(c, "常规田").FontSize(13).TextColor(a.pal.muted).NoWrap()
			a.numberField(c, "normal", &a.homeState.normal, 0, 200, 52, 13, 30, 8, 4)
		})
		ui.Row(c).AlignItems(ui.Center).Gap(6).Children(func() {
			ui.Text(c, "良田").FontSize(13).TextColor(a.pal.muted).NoWrap()
			a.numberField(c, "fertile", &a.homeState.fertile, 0, 200, 52, 13, 30, 8, 4)
		})
		b := ui.ButtonBase(c).Padding(7, 14).Radius(9).Border(1, a.pal.line).Background(a.pal.paper).Children(func() {
			ui.Text(c, "奇波与科技").FontSize(13).TextColor(a.pal.ink)
		})
		if b.Hovered() {
			b.BorderColor(a.pal.accent)
		}
		if b.Clicked() {
			a.openProduction()
		}
		ui.Text(c, a.productionSummary()).FontSize(12).TextColor(a.pal.muted).Grow(1).TextAlign(ui.End).NoWrap().
			Ellipsis(a.productionSummary())
	})
}

func (a *nativeApp) numberField(c *ui.Context, key string, value *float64, lo, hi float64, width, fontSize, height, padX, padY float32) {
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
	input := ui.TextInput(c, &text).Width(width).MinWidth(width).Shrink(0).Height(height).Padding(padY, padX).
		FontSize(fontSize).TextColor(a.pal.ink).Background(a.pal.canvas).
		Border(1, a.pal.line).Radius(7)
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

func (a *nativeApp) homeMetrics(c *ui.Context, rows []*cookFoodRow, contentWidth float32) {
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
	ui.Row(c).FillWidth().Height(99).Margin(1, 0, 8, 0).Gap(12).AlignItems(ui.Stretch).Children(func() {
		source := ""
		if a.plotsFromSave {
			source = " · 读自存档"
		}
		a.homeMetric(c, "榜首单田收益", fmt.Sprintf("%.1f 币/田·时", bestRate), bestName, metricWidth)
		a.homeMetric(c, "全田满负荷估算", fmt.Sprintf("%s 币/时", a.fmtCount(math.Round(bestRate*float64(total)))),
			fmt.Sprintf("按 %d 块田（常规 %d + 良田 %d）%s", total, a.settings.NormalPlots, a.settings.FertilePlots, source), metricWidth)
		a.homeMetric(c, "行情模式", mode, hint, metricWidth)
		ui.Box(c).Width(metricWidth).Shrink(0).FillHeight().Children(func() {
			ui.Column(c).FillWidth().FillHeight().Padding(14, 16).Gap(6).Background(a.pal.paper).Border(1, a.pal.line).Radius(14).Children(func() {
				ui.Text(c, "计划时长").FontSize(12).TextColor(a.pal.muted)
				ui.Row(c).AlignItems(ui.Center).Gap(6).Children(func() {
					ui.Box(c).Width(70).Shrink(0).Children(func() {
						a.numberField(c, "metricHours", &a.homeState.planHours, 1, 48, 62, 16, 26, 6, 2)
					})
					ui.Text(c, "小时").FontSize(12).TextColor(a.pal.muted)
				})
			})
		})
	})
}

func (a *nativeApp) homeMetric(c *ui.Context, label, value, sub string, width float32) {
	ui.Box(c).Width(width).Shrink(0).FillHeight().Children(func() {
		ui.Column(c).FillWidth().FillHeight().Padding(14, 16).Gap(6).Background(a.pal.paper).Border(1, a.pal.line).Radius(14).Children(func() {
			ui.Text(c, label).FontSize(12).TextColor(a.pal.muted).NoWrap()
			ui.Text(c, value).FontSize(21).Bold().NoWrap().Ellipsis(value)
			ui.Text(c, fallback(sub, " ")).FontSize(12).TextColor(a.pal.muted).NoWrap().Ellipsis(sub).MaxWidth(280)
		})
	})
}

func (a *nativeApp) homeIncomeToolbar(c *ui.Context, rightWidth float32) {
	ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(12).Children(func() {
		ui.Row(c).Gap(6).Children(func() {
			for i, label := range []string{"全部料理", "纯种植", "含辅助料", "库存可做"} {
				index := i
				a.cookChip(c, label, a.homeState.foodFilter == index, func() { a.homeState.foodFilter = index })
			}
		})
		ui.Box(c).Grow(1)
		ui.Row(c).Width(rightWidth).AlignItems(ui.Center).Gap(8).Children(func() {
			ui.Text(c, "品阶").FontSize(13).TextColor(a.pal.muted).NoWrap()
			a.incomeTierSelect(c)
			ui.SearchField(c, &a.homeState.query).Grow(1).MinWidth(0).Height(32).FontSize(13).
				Background(a.pal.canvas).Border(1, a.pal.line).Radius(8).Padding(7, 10).
				Placeholder("搜索料理名、原料或行情标签")
		})
	})
}

// incomeTierSelect 是收益页的品阶下拉：按钮按最长选项定宽，选项整行高亮以兼顾上下文字对齐与左右留白对称。
func (a *nativeApp) incomeTierSelect(c *ui.Context) {
	options := []string{"全部", "普通 · 1星", "优质 · 2星", "卓越 · 3星", "完美 · 4星", "臻品 · 5星"}
	var maxLabelW float32
	for _, option := range options {
		if w, _ := c.MeasureText(0, ui.Span{Text: option, Size: 13}); w > maxLabelW {
			maxLabelW = w
		}
	}
	arrowW, _ := c.MeasureText(0, ui.Span{Text: "⌄", Size: 13})
	// 左 padding(10) + 右 padding(8) + 边框(1*2) + 文字与箭头间距(6)
	triggerW := float32(math.Ceil(float64(maxLabelW + arrowW + 6 + 10 + 8 + 2)))
	sel := ui.SelectBase(c, &a.homeState.tier)
	sel.Trigger.Width(triggerW).Height(30).Padding(4, 8, 4, 10).Background(a.pal.canvas).
		Border(1, a.pal.line).Radius(8).Children(func() {
		ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(6).Children(func() {
			ui.Text(c, a.homeState.tier).FontSize(13).Grow(1).NoWrap()
			ui.Text(c, "⌄").FontSize(13).TextColor(a.pal.muted)
		})
	})
	sel.Popup(func(panel ui.Element) {
		panel.Padding(4, 5).Gap(2).Background(a.pal.paper).Border(1, a.pal.line).Radius(10)
		for _, option := range options {
			highlighted := false
			item := sel.Item(option).FillWidth().Justify(ui.Center).Padding(5, 5).Radius(7)
			if item.Highlighted() {
				highlighted = true
				item.Background(a.pal.accentFill)
			}
			item.Children(func() {
				color := a.pal.ink
				if highlighted {
					color = a.pal.paper
				}
				ui.Text(c, option).FontSize(13).TextColor(color).NoWrap()
			})
		}
	})
}

func (a *nativeApp) cookChip(c *ui.Context, label string, selected bool, action func()) {
	background := a.pal.paper
	border := a.pal.line
	color := a.pal.muted
	if selected {
		background = a.pal.accentSoft
		border = a.pal.accent
		color = a.pal.accent
	}
	b := ui.ButtonBase(c).Padding(3, 10).Radius(999).Background(background).Border(1, border).Children(func() {
		text := ui.Text(c, label).FontSize(12.5).TextColor(color).NoWrap()
		if selected {
			text.Bold()
		}
	})
	if b.Clicked() {
		action()
	}
}

func borderBottom(last bool) float32 {
	if last {
		return 0
	}
	return 1
}

// foodTable 是收益榜：七列，表头可点排序。
func (a *nativeApp) foodTable(c *ui.Context, rows []*cookFoodRow, width float32) {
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
	ui.Column(c).FillWidth().Background(a.pal.paper).Border(1, a.pal.line).Radius(14).Clip().Children(func() {
		ui.Row(c).FillWidth().Height(38).AlignItems(ui.Center).Background(a.pal.paper).
			BorderWidth(0, 0, 1, 0).BorderColor(a.pal.line).Children(func() {
			a.sortHeader(c, "料理", nameWidth, false, "")
			a.sortHeader(c, "售价", priceWidth, true, "effectivePrice")
			a.sortHeader(c, "田·时 / 份", plotWidth, true, "totalPlotHours")
			a.sortHeader(c, "币 / 田·时", rateWidth, true, "coinsPerPlotHour")
			a.sortHeader(c, "烹饪耗时", cookWidth, true, "cookSec")
			a.sortHeader(c, "库存可做", stockWidth, true, "inventoryCraftable")
			a.sortHeader(c, "加工增值", liftWidth, true, "valueMultiplier")
		})
		if len(rows) == 0 {
			ui.Text(c, "没有匹配的料理，换个关键词或筛选条件。").FontSize(12.5).TextColor(a.pal.muted).
				FillWidth().TextAlign(ui.Center).Padding(12, 14)
			return
		}
		ui.Column(c).FillWidth().Children(func() {
			for i, row := range rows {
				a.foodRow(c, row, nameWidth, priceWidth, plotWidth, rateWidth, cookWidth, stockWidth, liftWidth, i == len(rows)-1)
			}
		})
	})
}

func (a *nativeApp) sortHeader(c *ui.Context, label string, width float32, right bool, key string) {
	text := label
	if key != "" && a.homeState.sortKey == key {
		if a.homeState.sortDesc {
			text = strings.TrimSuffix(strings.TrimSuffix(label, " ↑"), " ↓") + " ↓"
		} else {
			text = strings.TrimSuffix(strings.TrimSuffix(label, " ↑"), " ↓") + " ↑"
		}
	}
	align := ui.Start
	if right {
		align = ui.End
	}
	var headerText ui.Element
	b := ui.ButtonBase(c).Width(width).Padding(10, 14).AlignItems(ui.Center).Justify(align).Children(func() {
		headerText = ui.Text(c, text).FontSize(12).Bold().TextColor(a.pal.muted).NoWrap()
	})
	if b.Hovered() {
		headerText.TextColor(a.pal.accent)
	}
	if b.Clicked() && key != "" {
		if a.homeState.sortKey == key {
			a.homeState.sortDesc = !a.homeState.sortDesc
		} else {
			a.homeState.sortKey = key
			a.homeState.sortDesc = true
		}
	}
}

func (a *nativeApp) foodRow(c *ui.Context, row *cookFoodRow, nameWidth, priceWidth, plotWidth, rateWidth, cookWidth, stockWidth, liftWidth float32, last bool) {
	selected := a.homeState.selected == row.Food.ID
	background := a.pal.paper
	if selected {
		background = mixColor(a.pal.accentSoft, a.pal.paper, 0.7)
	}
	b := ui.ButtonBase(c).FillWidth().Padding(0).Background(background).
		BorderWidth(0, 0, borderBottom(last), 0).BorderColor(a.pal.line).AlignItems(ui.Stretch).Justify(ui.Start).Children(func() {
		ui.Box(c).Width(nameWidth).Padding(11, 14).Clip().Children(func() {
			ui.Row(c).Gap(10).AlignItems(ui.Center).Children(func() {
				a.dishThumb(c, row.Food.Image, row.Food.Name, 38, 10)
				ui.Column(c).MinWidth(0).Gap(3).Children(func() {
					nameColor := a.pal.ink
					if selected {
						nameColor = a.pal.accent
					}
					ui.Text(c, row.Food.Name).FontSize(13).Bold().TextColor(nameColor).Ellipsis(row.Food.Name)
					ui.Row(c).Gap(6).Children(func() {
						ui.Text(c, cookTierLabel(row.Food.TierLevel)).FontSize(11).TextColor(a.pal.muted).
							Padding(1, 7).Radius(999).Background(a.pal.canvas)
						if row.MarketMult > 1 {
							tag := "行情"
							if row.MatchedTag != "" {
								tag = row.MatchedTag
							}
							ui.Text(c, fmt.Sprintf("%s 行情 ×%.2f", tag, row.MarketMult)).FontSize(11).
								TextColor(ui.Hex("#a5661b")).Padding(1, 7).Radius(999).Background(ui.Hex("#fdf3e3"))
						}
					})
				})
			})
		})
		ui.Box(c).Width(priceWidth).Padding(11, 14).AlignItems(ui.End).Children(func() {
			ui.Column(c).FillWidth().Gap(2).Children(func() {
				ui.Text(c, a.fmtCount(row.EffectivePrice)).FontSize(13).Bold().TextAlign(ui.End)
				if row.MarketMult > 1 {
					ui.Text(c, "原 "+a.fmtCount(row.Food.SellPrice)).FontSize(11).TextColor(a.pal.muted).TextAlign(ui.End).NoWrap()
				}
			})
		})
		ui.Box(c).Width(plotWidth).Padding(11, 14).AlignItems(ui.End).Children(func() {
			ui.Text(c, cookPlotHoursText(row.TotalPlotHours)).FontSize(13).TextAlign(ui.End).NoWrap()
		})
		ui.Box(c).Width(rateWidth).Padding(11, 14).AlignItems(ui.End).Children(func() {
			text := ui.Text(c, fmt.Sprintf("%.1f", row.CoinsPerPlotHour)).FontSize(13).Bold().TextAlign(ui.End).NoWrap()
			if row.CoinsPerPlotHour > 0 {
				text.TextColor(a.pal.accent)
			}
		})
		ui.Box(c).Width(cookWidth).Padding(11, 14).AlignItems(ui.End).Children(func() {
			ui.Text(c, cookDurationText(row.CookSec)).FontSize(13).TextAlign(ui.End).NoWrap()
		})
		ui.Box(c).Width(stockWidth).Padding(11, 14).AlignItems(ui.End).Children(func() {
			ui.Column(c).FillWidth().Gap(2).Children(func() {
				if row.InventoryCraftable > 0 {
					ui.Text(c, fmt.Sprintf("%s 份", a.fmtCount(row.InventoryCraftable))).FontSize(13).TextAlign(ui.End)
					ui.Text(c, a.fmtCount(row.InventoryValue)+" 币").FontSize(11).TextColor(a.pal.muted).TextAlign(ui.End)
				} else {
					ui.Text(c, "—").FontSize(13).TextColor(a.pal.muted).TextAlign(ui.End)
				}
			})
		})
		ui.Box(c).Width(liftWidth).Padding(11, 14).AlignItems(ui.End).Children(func() {
			value := "—"
			if row.ValueMultiplier > 0 {
				value = fmt.Sprintf("%.2f×", row.ValueMultiplier)
			}
			ui.Text(c, value).FontSize(13).TextAlign(ui.End).NoWrap()
		})
	})
	if b.Hovered() && !selected {
		b.Background(mixColor(a.pal.accentSoft, a.pal.paper, 0.55))
	}
	if b.Clicked() {
		a.homeState.selected = row.Food.ID
		a.homeState.crafts = 10
		a.homeState.deduct = true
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
func (a *nativeApp) dishPanel(c *ui.Context, row *cookFoodRow, width, maxHeight float32) {
	ui.Column(c).Width(width).MaxHeight(maxHeight).Sticky().Top(12).Background(a.pal.paper).Border(1, a.pal.line).Radius(16).Clip().Children(func() {
		ui.Row(c).FillWidth().Padding(12, 16).AlignItems(ui.Center).
			BorderWidth(0, 0, 1, 0).BorderColor(a.pal.line).Children(func() {
			ui.Text(c, "料理详情").FontSize(12).TextColor(a.pal.muted)
			ui.Box(c).Grow(1)
			b := ui.ButtonBase(c).Padding(3, 9).Radius(9).Border(1, a.pal.line).Background(a.pal.paper).Children(func() {
				ui.Text(c, "×").FontSize(16).LineHeight(1).TextColor(a.pal.muted)
			})
			if b.Hovered() {
				b.BorderColor(a.pal.accent)
			}
			if b.Clicked() {
				a.homeState.selected = ""
			}
		})
		ui.Scroll(c).MinHeight(0).Children(func() {
			ui.Column(c).FillWidth().Padding(14, 16, 18, 16).Gap(12).Children(func() {
				a.dishHero(c, row)
				a.dishFlags(c, row)
				a.dishInfoSection(c, row)
				a.dishCraftSection(c, row)
				a.dishMaterialSection(c, row)
				a.dishShortageSection(c, row)
			})
		})
	})
}

func (a *nativeApp) dishHero(c *ui.Context, row *cookFoodRow) {
	ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(12).Padding(14, 16).Height(120).
		Background(a.pal.accentSoft).Radius(14).Children(func() {
		ui.Column(c).Grow(1).MinWidth(0).Children(func() {
			ui.Text(c, "料理 · "+cookTierLabel(row.Food.TierLevel)).FontSize(11).Bold().TextColor(a.pal.accent)
			ui.Text(c, row.Food.Name).FontSize(19).Bold().LineHeight(1.3).Margin(4, 0, 5, 0)
			meta := fmt.Sprintf("售价 %s 币", a.fmtCount(row.EffectivePrice))
			if row.MarketMult > 1 {
				meta = fmt.Sprintf("售价 %s 币 · 原价 %s 币", a.fmtCount(row.EffectivePrice), a.fmtCount(row.BasePrice))
			}
			ui.Text(c, meta).FontSize(12).TextColor(a.pal.muted).Margin(0, 0, 8, 0)
			ui.Row(c).Wrap().Gap(5).Children(func() {
				if row.MarketMult > 1 {
					tag := "行情"
					if row.MatchedTag != "" {
						tag = row.MatchedTag
					}
					ui.Text(c, fmt.Sprintf("%s ×%.2f", tag, row.MarketMult)).FontSize(11).Bold().
						TextColor(a.pal.accent).Padding(1, 7).Radius(999).
						Background(mixColor(a.pal.paper, a.pal.accentSoft, 0.72))
				}
				label := "含辅料"
				if row.IsPureFarm {
					label = "纯种植"
				}
				ui.Text(c, label).FontSize(11).Bold().TextColor(a.pal.accent).Padding(1, 7).Radius(999).
					Background(mixColor(a.pal.paper, a.pal.accentSoft, 0.72))
			})
		})
		ui.Box(c).Width(92).Height(92).Shrink(0).Children(func() {
			a.image(c, nativeDataImagePath(row.Food.Image), 92, 92, nativeInitial(row.Food.Name))
		})
	})
}

func (a *nativeApp) dishThumb(c *ui.Context, path, name string, size, radius float32) {
	ui.Box(c).Width(size).Height(size).Background(a.pal.canvas).Radius(radius).Clip().Children(func() {
		a.image(c, nativeDataImagePath(path), size, size, nativeInitial(name))
	})
}

func (a *nativeApp) dishFlags(c *ui.Context, row *cookFoodRow) {
	ui.Row(c).FillWidth().Wrap().Gap(6).Children(func() {
		a.dishFlag(c, "每块\u00a0", fmt.Sprintf("%.1f", row.CoinsPerPlotHour), "\u00a0币/田·时")
		if row.ValueMultiplier > 0 {
			a.dishFlag(c, "加工增值\u00a0", fmt.Sprintf("%.2f×", row.ValueMultiplier), "")
		}
		if row.InventoryCraftable > 0 {
			a.dishFlag(c, "库存可做\u00a0", a.fmtCount(row.InventoryCraftable), "\u00a0份")
		} else {
			a.dishFlag(c, "库存不足一份", "", "")
		}
	})
}

func (a *nativeApp) dishFlag(c *ui.Context, label, value, suffix string) {
	ui.Row(c).AlignItems(ui.Center).Padding(2, 9).Radius(7).Background(a.pal.canvas).Children(func() {
		ui.Text(c, label).FontSize(11.5).TextColor(a.pal.muted)
		if value != "" {
			ui.Text(c, value).FontSize(11.5).Bold().TextColor(a.pal.ink)
		}
		if suffix != "" {
			ui.Text(c, suffix).FontSize(11.5).TextColor(a.pal.muted)
		}
	})
}

func (a *nativeApp) dishInfoSection(c *ui.Context, row *cookFoodRow) {
	plan := a.recipePlan(row.Food.ID, 1, false)
	ui.Column(c).FillWidth().Gap(8).Children(func() {
		ui.Text(c, "烹制参数").FontSize(13).Bold().TextColor(a.pal.accent)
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
		for i := 0; i < len(info); i += 2 {
			begin := i
			ui.Row(c).FillWidth().Gap(14).Children(func() {
				for j := begin; j < begin+2 && j < len(info); j++ {
					a.dishInfoCell(c, info[j][0], info[j][1])
				}
			})
		}
		a.dishInfoWide(c, "主料", fallback(strings.Join(crops, " · "), "—"))
	})
}

func (a *nativeApp) dishInfoCell(c *ui.Context, label, value string) {
	ui.Box(c).Grow(1).MinWidth(0).Children(func() {
		ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(8).Padding(7, 0).
			BorderWidth(0, 0, 1, 0).BorderColor(a.pal.line).Children(func() {
			ui.Text(c, label).Width(72).FontSize(12).TextColor(a.pal.muted).NoWrap()
			ui.Text(c, value).Grow(1).FontSize(13)
		})
	})
}

func (a *nativeApp) dishInfoWide(c *ui.Context, label, value string) {
	ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(8).Padding(7, 0).
		BorderWidth(0, 0, 1, 0).BorderColor(a.pal.line).Children(func() {
		ui.Text(c, label).Width(72).FontSize(12).TextColor(a.pal.muted).NoWrap()
		ui.Text(c, value).Grow(1).FontSize(13)
	})
}

func (a *nativeApp) dishCraftSection(c *ui.Context, row *cookFoodRow) {
	ui.Column(c).FillWidth().Gap(8).Children(func() {
		ui.Text(c, "制作份数").FontSize(13).Bold().TextColor(a.pal.accent)
		ui.Row(c).FillWidth().Padding(10, 12).Gap(14).Background(a.pal.paper).Border(1, a.pal.line).
			Radius(14).AlignItems(ui.Center).Wrap().Children(func() {
			ui.Row(c).AlignItems(ui.Center).Gap(6).Children(func() {
				ui.Text(c, "份数").FontSize(13).TextColor(a.pal.muted).NoWrap()
				ui.Box(c).Width(60).Shrink(0).Children(func() {
					a.numberField(c, "crafts", &a.homeState.crafts, 1, 999, 52, 13, 30, 8, 4)
				})
			})
			ui.Checkbox(c, &a.homeState.deduct, "抵扣库存")
			ui.Text(c, fmt.Sprintf("合计 %s · %s 币", cookPlotHoursText(row.TotalPlotHours*a.homeState.crafts),
				a.fmtCount(row.EffectivePrice*a.homeState.crafts))).FontSize(12).TextColor(a.pal.muted).NoWrap()
		})
	})
}

func (a *nativeApp) dishMaterialSection(c *ui.Context, row *cookFoodRow) {
	plan := a.recipePlan(row.Food.ID, a.homeState.crafts, a.homeState.deduct)
	ui.Column(c).FillWidth().Gap(8).Children(func() {
		ui.Text(c, "配方材料").FontSize(13).Bold().TextColor(a.pal.accent)
		if plan == nil {
			ui.Text(c, "这个料理没有配方数据。").FontSize(12).TextColor(a.pal.muted)
			return
		}
		ui.Column(c).FillWidth().Border(1, a.pal.line).Radius(14).Clip().Children(func() {
			ui.Row(c).FillWidth().Height(38).AlignItems(ui.Center).Background(a.pal.paper).
				BorderWidth(0, 0, 1, 0).BorderColor(a.pal.line).Children(func() {
				a.dishHeadCell(c, "材料", 46, false)
				a.dishHeadCell(c, "需要", 18, true)
				a.dishHeadCell(c, "库存", 18, true)
				a.dishHeadCell(c, "还缺", 18, true)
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
				ui.Row(c).FillWidth().Height(40).AlignItems(ui.Center).
					BorderWidth(0, 0, borderBottom(i == len(plan.Rows)-1), 0).BorderColor(a.pal.line).Children(func() {
					a.dishCell(c, item.Name, 46, false)
					a.dishCell(c, cookFmtQty(need), 18, true)
					stockText := "—"
					if a.homeState.deduct {
						stockText = cookFmtQty(stock)
					}
					a.dishCell(c, stockText, 18, true)
					missingText := "—"
					if a.homeState.deduct && missing > 0 {
						missingText = cookFmtQty(missing)
					}
					ui.Box(c).Grow(18).Padding(11, 14).Children(func() {
						text := ui.Text(c, missingText).FontSize(13).TextAlign(ui.End).NoWrap()
						if a.homeState.deduct && missing > 0 {
							text.TextColor(a.pal.accent).Bold()
						}
					})
				})
			}
		})
	})
}

func (a *nativeApp) dishHeadCell(c *ui.Context, text string, percent float32, right bool) {
	box := ui.Box(c).Grow(percent).Padding(10, 14)
	if right {
		box.AlignItems(ui.End)
	}
	box.Children(func() {
		t := ui.Text(c, text).FontSize(12).Bold().TextColor(a.pal.muted).NoWrap().Ellipsis(text)
		if right {
			t.TextAlign(ui.End)
		}
	})
}

func (a *nativeApp) dishCell(c *ui.Context, text string, percent float32, right bool) {
	box := ui.Box(c).Grow(percent).Padding(11, 14)
	if right {
		box.AlignItems(ui.End)
	}
	box.Children(func() {
		t := ui.Text(c, text).FontSize(13).NoWrap().Ellipsis(text)
		if right {
			t.TextAlign(ui.End)
		}
	})
}

func (a *nativeApp) dishShortageSection(c *ui.Context, row *cookFoodRow) {
	plan := a.recipePlan(row.Food.ID, a.homeState.crafts, a.homeState.deduct)
	ui.Column(c).FillWidth().Gap(8).Children(func() {
		ui.Text(c, "缺料的底层来源").FontSize(13).Bold().TextColor(a.pal.accent)
		if plan == nil {
			return
		}
		if len(plan.Shortage) == 0 {
			ui.Text(c, "库存够做，没有缺料。").FontSize(12).TextColor(a.pal.muted).Padding(6, 0)
			return
		}
		ui.Column(c).FillWidth().Border(1, a.pal.line).Radius(14).Clip().Children(func() {
			ui.Row(c).FillWidth().Height(38).AlignItems(ui.Center).Background(a.pal.paper).
				BorderWidth(0, 0, 1, 0).BorderColor(a.pal.line).Children(func() {
				a.dishHeadCell(c, "材料", 56, false)
				a.dishHeadCell(c, "类型", 22, false)
				a.dishHeadCell(c, "还缺", 22, true)
			})
			for i, item := range plan.Shortage {
				kind := "材料"
				switch item.Kind {
				case "crop":
					kind = "作物"
				case "semi":
					kind = "半成品"
				}
				ui.Row(c).FillWidth().Height(40).AlignItems(ui.Center).
					BorderWidth(0, 0, borderBottom(i == len(plan.Shortage)-1), 0).BorderColor(a.pal.line).Children(func() {
					a.dishCell(c, item.Name, 56, false)
					a.dishCell(c, kind, 22, false)
					a.dishCell(c, cookFmtQty(item.Qty), 22, true)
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

func (a *nativeApp) homeCrops(c *ui.Context) {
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
	ui.Column(c).FillWidth().Gap(14).Children(func() {
		ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(12).Children(func() {
			ui.Row(c).Gap(6).Children(func() {
				for i, label := range []string{"全部种子", "只能种良田"} {
					index := i
					a.cookChip(c, label, a.homeState.cropFilter == index, func() { a.homeState.cropFilter = index })
				}
			})
			ui.Box(c).Grow(1)
			ui.SearchField(c, &a.homeState.cropQuery).Width(280).Height(32).FontSize(13).
				Background(a.pal.canvas).Border(1, a.pal.line).Radius(8).Padding(7, 10).
				Placeholder("搜索作物或种子")
		})
		ui.Column(c).FillWidth().Background(a.pal.paper).Border(1, a.pal.line).Radius(14).Clip().Children(func() {
			ui.Row(c).FillWidth().Height(38).AlignItems(ui.Center).Background(a.pal.paper).
				BorderWidth(0, 0, 1, 0).BorderColor(a.pal.line).Children(func() {
				a.cropHeaderCell(c, "种子", 30, false)
				a.cropHeaderCell(c, "田地", 16, false)
				a.cropHeaderCell(c, "生长时间", 16, true)
				a.cropHeaderCell(c, "有效亩产", 16, true)
				a.cropHeaderCell(c, "田·时 / 份", 22, true)
			})
			ui.Column(c).FillWidth().Children(func() {
				for i, seed := range rows {
					ui.Row(c).FillWidth().AlignItems(ui.Center).
						BorderWidth(0, 0, borderBottom(i == len(rows)-1), 0).BorderColor(a.pal.line).Children(func() {
						ui.Box(c).Grow(30).Padding(11, 14).Children(func() {
							ui.Column(c).FillWidth().Gap(2).Children(func() {
								ui.Text(c, seed.Seed.Name).FontSize(13).Bold().Ellipsis(seed.Seed.Name)
								ui.Text(c, seed.Metrics.CropName).FontSize(12).TextColor(a.pal.muted).Ellipsis(seed.Metrics.CropName)
							})
						})
						ui.Box(c).Grow(16).Padding(11, 14).Children(func() {
							ui.Text(c, strings.Join(seed.Seed.Fields, " / ")).FontSize(13).NoWrap().Ellipsis(strings.Join(seed.Seed.Fields, " / "))
						})
						ui.Box(c).Grow(16).Padding(11, 14).AlignItems(ui.End).Children(func() {
							text := "—"
							if seed.Metrics.EffGrowMin > 0 {
								text = fmt.Sprintf("%.0f 分", seed.Metrics.EffGrowMin)
							}
							ui.Text(c, text).FontSize(13).TextAlign(ui.End).NoWrap()
						})
						ui.Box(c).Grow(16).Padding(11, 14).AlignItems(ui.End).Children(func() {
							text := "—"
							if seed.Metrics.EffYield > 0 {
								text = cookFmtQty(math.Round(seed.Metrics.EffYield*100) / 100)
							}
							ui.Text(c, text).FontSize(13).TextAlign(ui.End).NoWrap()
						})
						ui.Box(c).Grow(22).Padding(11, 14).AlignItems(ui.End).Children(func() {
							ui.Text(c, cookPlotHoursText(seed.Metrics.PlotHoursPerUnit)).FontSize(13).TextAlign(ui.End).NoWrap()
						})
					})
				}
			})
		})
		ui.Text(c, "有效亩产已按当前良田比例、土壤科技折算；生长时间为提速后的估算。").
			FontSize(12).TextColor(a.pal.muted)
	})
}

func (a *nativeApp) cropHeaderCell(c *ui.Context, label string, weight float32, right bool) {
	box := ui.Box(c).Grow(weight).Padding(10, 14)
	if right {
		box.AlignItems(ui.End)
	}
	box.Children(func() {
		text := ui.Text(c, label).FontSize(12).Bold().TextColor(a.pal.muted).NoWrap()
		if right {
			text.TextAlign(ui.End)
		}
	})
}

// —— 推荐 ——

func (a *nativeApp) homePlan(c *ui.Context) {
	plan := a.recommend()
	ui.Column(c).FillWidth().Gap(14).Children(func() {
		a.planHead(c, plan)
		a.marketStrip(c)
		if a.homeState.noticeText != "" {
			ui.Text(c, a.homeState.noticeText).FontSize(12).TextColor(a.pal.muted)
		}
		width, _ := c.Size()
		planMetricWidth := (width - 80 - 12) / 2
		ui.Row(c).FillWidth().Height(100).Margin(5, 0, 5, 0).Gap(12).AlignItems(ui.Stretch).Children(func() {
			a.homeMetric(c, "预计收入", a.fmtCount(plan.TotalCoins)+" 币", fmt.Sprintf("%.1f 份料理", plan.TotalDishes), planMetricWidth)
			a.homeMetric(c, "田·时占用", fmt.Sprintf("%.1f / %.0f 田·时", plan.UsedPlotHours, plan.BudgetPlotHours),
				fmt.Sprintf("%d 块 × %.0f 小时", a.settings.NormalPlots+a.settings.FertilePlots, a.homeState.planHours), planMetricWidth)
		})
		ui.Column(c).FillWidth().Gap(6).Children(func() {
			ui.Row(c).FillWidth().Padding(12, 16).Background(a.pal.paper).Border(1, a.pal.line).Radius(14).
				Wrap().Gap(14).AlignItems(ui.Center).Children(func() {
				ui.Checkbox(c, &a.homeState.planUseStock, "用现有库存")
				ui.Checkbox(c, &a.homeState.planShopSeeds, "计入每日买种")
				ui.Checkbox(c, &a.homeState.planAllowAux, "允许缺辅助料")
				ui.Checkbox(c, &a.homeState.planBoosted, "只看行情加成")
				ui.Text(c, fmt.Sprintf("%d 种料理 · %d 种种子", len(plan.Dishes), len(plan.Plants))).
					FontSize(12).TextColor(a.pal.muted)
			})
			ui.Row(c).FillWidth().Gap(12).AlignItems(ui.Stretch).Children(func() {
				a.planDishPanel(c, plan, width/2-6)
				a.planPlantPanel(c, plan, width/2-6)
			})
		})
		ui.Text(c, "推荐按「单位田·时收益」贪心排产，受地块剩余时间、每日买种上限和库存约束；出现截断时只排得下一部分。").
			FontSize(12).TextColor(a.pal.muted)
	})
}

func (a *nativeApp) planHead(c *ui.Context, plan *cookPlan) {
	ui.Row(c).FillWidth().AlignItems(ui.End).Gap(16).Wrap().Children(func() {
		ui.Column(c).Grow(1).Gap(1).Children(func() {
			ui.Text(c, "种植与加工推荐").FontSize(16).Bold()
			summary := "按当前田地、库存和计划时长排田。"
			if plan.Truncated {
				summary = "排到计划上限后被截断，下面的结果是已排下的部分。"
			}
			ui.Text(c, summary).FontSize(12).TextColor(a.pal.muted)
		})
		ui.Row(c).AlignItems(ui.Center).Gap(8).Children(func() {
			ui.Text(c, "计划时长").FontSize(13).TextColor(a.pal.muted)
			ui.Box(c).Width(70).Shrink(0).Children(func() {
				a.numberField(c, "planHours", &a.homeState.planHours, 1, 48, 62, 13, 30, 8, 4)
			})
			ui.Text(c, "小时").FontSize(13).TextColor(a.pal.muted)
			ui.ButtonBase(c).Padding(7, 14).Radius(9).Background(a.pal.accentFill).Cursor(ui.CursorPointer).
				Children(func() {
					ui.Text(c, "重算").FontSize(13).Bold().TextColor(ui.Hex("#ffffff"))
				})
		})
	})
}

func (a *nativeApp) marketStrip(c *ui.Context) {
	ui.Row(c).FillWidth().AlignItems(ui.Center).Wrap().Gap(8).Padding(10, 14).Margin(6, 0, 16, 0).
		Background(a.pal.paper).Border(1, a.pal.line).Radius(14).Children(func() {
		ui.Text(c, "今日特价").FontSize(12.5).TextColor(a.pal.muted).NoWrap()
		var tags []string
		for tag, value := range a.settings.MarketBoosts {
			if value > 1 {
				tags = append(tags, fmt.Sprintf("%s ×%.2f", tag, value))
			}
		}
		sort.Strings(tags)
		if len(tags) == 0 {
			ui.Text(c, "没有加成").FontSize(12.5).TextColor(a.pal.muted)
		} else {
			for _, tag := range tags {
				ui.Text(c, tag).FontSize(12.5).Bold().TextColor(a.pal.accent).
					Padding(0, 7).Radius(999).Background(a.pal.accentSoft)
			}
		}
		ui.Text(c, "明日").FontSize(12.5).TextColor(a.pal.muted)
		tomorrow := "—"
		if len(a.settings.TomorrowTags) > 0 {
			tomorrow = strings.Join(a.settings.TomorrowTags, " · ")
		}
		ui.Text(c, tomorrow).FontSize(12.5).TextColor(a.pal.ink)
		date := "未同步"
		if a.settings.MarketDate != "" {
			date = "同步 " + a.settings.MarketDate
		}
		ui.Text(c, date).FontSize(12.5).TextColor(a.pal.muted)
		ui.Box(c).Grow(1)
		labels := []string{"今日实价", "明日预估", "手动倍率"}
		ui.Select(c, &a.homeState.marketLabel, labels).FontSize(12).Height(26).
			Background(a.pal.canvas).Border(1, a.pal.line).Radius(8).Padding(0, 6)
		a.applyMarketLabel()
		if a.homeState.marketLabel == "手动倍率" {
			a.numberField(c, "multiplier", &a.homeState.multiplier, 1, 3, 64, 12, 26, 6, 2)
		}
		sync := ui.ButtonBase(c).Padding(4, 10).Radius(8).Border(1, a.pal.line).Background(a.pal.paper).Children(func() {
			ui.Text(c, "同步").FontSize(12).TextColor(a.pal.ink)
		})
		if sync.Hovered() {
			sync.BorderColor(a.pal.accent)
		}
		if sync.Clicked() {
			a.syncMarket()
		}
		clear := ui.ButtonBase(c).Padding(4, 10).Radius(8).Border(1, a.pal.line).Background(ui.Transparent).Children(func() {
			ui.Text(c, "清空").FontSize(12).TextColor(a.pal.muted)
		})
		if clear.Hovered() {
			clear.BorderColor(a.pal.accent)
		}
		if clear.Clicked() {
			a.settings.MarketBoosts = map[string]float64{}
			a.settings.MarketDate = ""
			a.settings.TodayMarketTags = nil
			a.settings.TomorrowTags = nil
			a.homeState.onlinePrices = nil
			a.saveCookSettings()
		}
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

func (a *nativeApp) planDishPanel(c *ui.Context, plan *cookPlan, width float32) {
	ui.Column(c).Width(width).Padding(14, 16).Gap(10).
		Background(a.pal.paper).Border(1, a.pal.line).Radius(14).Clip().Children(func() {
		ui.Text(c, "排产料理").FontSize(14).Bold()
		ui.Row(c).FillWidth().Height(38).AlignItems(ui.Center).Background(a.pal.paper).
			BorderWidth(0, 0, 1, 0).BorderColor(a.pal.line).Children(func() {
			a.planHeadCell(c, "料理", 52, false)
			a.planHeadCell(c, "份数", 16, true)
			a.planHeadCell(c, "收入", 16, true)
			a.planHeadCell(c, "来源", 16, true)
		})
		ui.Column(c).FillWidth().Children(func() {
			if len(plan.Dishes) == 0 {
				reason := "当前条件下排不出料理，试试放宽库存或买种限制。"
				if a.homeState.planBoosted {
					reason = "「只看行情加成」开着，但当前没有命中加成标签的料理。"
				}
				ui.Text(c, reason).FontSize(12).TextColor(a.pal.muted)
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
				ui.Row(c).FillWidth().Height(40).AlignItems(ui.Center).
					BorderWidth(0, 0, borderBottom(i == lastDish-1), 0).BorderColor(a.pal.line).Children(func() {
					name := item.Food.Food.Name
					deal := item.Food.MatchedTag != "" && item.Food.MarketMult > 1
					a.planDishNameCell(c, name, deal, 52)
					a.planCell(c, fmt.Sprintf("≈ %s", a.fmtCount(math.Round(item.Qty))), 16, true)
					a.planCell(c, a.fmtCount(item.Revenue), 16, true)
					a.planCellMuted(c, origin, 16, true)
				})
			}
		})
	})
}

func (a *nativeApp) planPlantPanel(c *ui.Context, plan *cookPlan, width float32) {
	ui.Column(c).Width(width).Padding(14, 16).Gap(10).
		Background(a.pal.paper).Border(1, a.pal.line).Radius(14).Clip().Children(func() {
		ui.Text(c, "需要种的种子").FontSize(14).Bold()
		ui.Row(c).FillWidth().Height(38).AlignItems(ui.Center).Background(a.pal.paper).
			BorderWidth(0, 0, 1, 0).BorderColor(a.pal.line).Children(func() {
			a.planHeadCell(c, "种子", 44, false)
			a.planHeadCell(c, "播种", 14, true)
			a.planHeadCell(c, "预计收获", 14, true)
			a.planHeadCell(c, "买种", 18, true)
			a.planHeadCell(c, "建议块数", 14, true)
		})
		ui.Column(c).FillWidth().Children(func() {
			if len(plan.Plants) == 0 {
				ui.Text(c, "这一轮不需要新种植。").FontSize(12).TextColor(a.pal.muted)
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
				ui.Row(c).FillWidth().Height(40).AlignItems(ui.Center).
					BorderWidth(0, 0, borderBottom(i == lastPlant-1), 0).BorderColor(a.pal.line).Children(func() {
					a.planCell(c, item.Seed.Seed.Name, 44, false)
					a.planCell(c, a.fmtCount(item.SeedsUsed), 14, true)
					a.planCell(c, a.fmtCount(item.EstHarvest), 14, true)
					a.planCell(c, buy, 18, true)
					a.planCell(c, fmt.Sprintf("%.1f", item.SuggestedPlots), 14, true)
				})
			}
		})
	})
}

func (a *nativeApp) planHeadCell(c *ui.Context, text string, percent float32, right bool) {
	box := ui.Box(c).Grow(percent).Padding(10, 14)
	if right {
		box.AlignItems(ui.End)
	}
	box.Children(func() {
		t := ui.Text(c, text).FontSize(12).TextColor(a.pal.muted).NoWrap().Ellipsis(text)
		if right {
			t.TextAlign(ui.End)
		}
	})
}

func (a *nativeApp) planDishNameCell(c *ui.Context, name string, deal bool, percent float32) {
	ui.Box(c).Grow(percent).Padding(11, 14).Children(func() {
		ui.Row(c).AlignItems(ui.Center).Gap(6).Children(func() {
			ui.Text(c, name).FontSize(13).NoWrap().Ellipsis(name)
			if deal {
				ui.Text(c, "特价").FontSize(11).Bold().TextColor(a.pal.accent).
					Padding(0, 6).Radius(999).Background(a.pal.accentSoft)
			}
		})
	})
}

func (a *nativeApp) planCell(c *ui.Context, text string, percent float32, right bool) {
	box := ui.Box(c).Grow(percent).Padding(11, 14)
	if right {
		box.AlignItems(ui.End)
	}
	box.Children(func() {
		t := ui.Text(c, text).FontSize(13).NoWrap().Ellipsis(text)
		if right {
			t.TextAlign(ui.End)
		}
	})
}

func (a *nativeApp) planCellMuted(c *ui.Context, text string, percent float32, right bool) {
	box := ui.Box(c).Grow(percent).Padding(11, 14)
	if right {
		box.AlignItems(ui.End)
	}
	box.Children(func() {
		t := ui.Text(c, text).FontSize(12).TextColor(a.pal.muted).NoWrap().Ellipsis(text)
		if right {
			t.TextAlign(ui.End)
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

func (a *nativeApp) productionDialog(c *ui.Context) {
	ui.Modal(c, &a.homeState.productionOpen, func() {
		ui.Column(c).Width(588).Background(a.pal.paper).Border(1, a.pal.line).Radius(16).Clip().Children(func() {
			ui.Row(c).FillWidth().Padding(14, 18).AlignItems(ui.Center).
				BorderWidth(0, 0, 1, 0).BorderColor(a.pal.line).Children(func() {
				ui.Text(c, "奇波与科技").FontSize(20).Bold()
				ui.Box(c).Grow(1)
				close := ui.ButtonBase(c).Padding(3, 9).Radius(9).Border(1, a.pal.line).Background(a.pal.paper).Children(func() {
					ui.Text(c, "×").FontSize(16).LineHeight(1).TextColor(a.pal.muted)
				})
				if close.Hovered() {
					close.BorderColor(a.pal.accent)
				}
				if close.Clicked() {
					a.homeState.productionOpen = false
				}
			})
			ui.Column(c).FillWidth().Padding(16, 18, 20, 18).Gap(14).Children(func() {
				ui.Row(c).FillWidth().Wrap().Gap(14).Children(func() {
					a.productionField(c, "作物成熟提速 %", "prodFarm", &a.homeState.prodFarm, 0, 100)
					a.productionField(c, "加工提速 %", "prodCraft", &a.homeState.prodCraft, 0, 100)
					a.productionField(c, "种植先锋 %", "prodPlant", &a.homeState.prodPlant, 0, 60)
					a.productionField(c, "浇水先锋 %", "prodWater", &a.homeState.prodWater, 0, 60)
					a.productionField(c, "浇水提速 %", "prodWaterSpeed", &a.homeState.prodWaterSpeed, 0, 100)
					a.productionField(c, "省种 %", "prodSeedSave", &a.homeState.prodSeedSave, 0, 80)
					ui.Row(c).Width(190).AlignItems(ui.Center).Gap(6).Children(func() {
						ui.Text(c, "土壤科技").FontSize(13).TextColor(a.pal.muted).NoWrap()
						ui.Select(c, &a.homeState.prodSoilLabel, []string{"未解锁", "Ⅰ +0.1 亩产", "Ⅱ +0.2 亩产"}).
							FontSize(13).Height(30).Background(a.pal.canvas).Border(1, a.pal.line).Radius(8).Padding(4, 8)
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
				ui.Row(c).FillWidth().Padding(12, 16).Background(a.pal.paper).Border(1, a.pal.line).Radius(14).
					Wrap().Gap(14).AlignItems(ui.Center).Children(func() {
					a.productionCheck(c, &a.homeState.prodTool1, "农具改良 Ⅰ")
					a.productionCheck(c, &a.homeState.prodTool2, "农具改良 Ⅱ")
					a.productionCheck(c, &a.homeState.prodCookMaster, "料理达人 +10% 产出")
					a.productionCheck(c, &a.homeState.prodCook1, "加工工具 Ⅰ")
					a.productionCheck(c, &a.homeState.prodCook2, "加工工具 Ⅱ")
				})
				ui.Row(c).FillWidth().AlignItems(ui.Center).Margin(4, 0, 0, 0).Children(func() {
					ui.Text(c, "这些加成同样作用于作物与推荐。").FontSize(12).TextColor(a.pal.muted).Grow(1)
					done := ui.ButtonBase(c).Padding(7, 14).Radius(9).Background(a.pal.accent).Children(func() {
						ui.Text(c, "完成").FontSize(13).Bold().TextColor(ui.Hex("#ffffff"))
					})
					if done.Hovered() {
						done.Background(a.pal.accentFill)
					}
					if done.Clicked() {
						a.applyProduction()
					}
				})
			})
		})
	})
}

func (a *nativeApp) productionField(c *ui.Context, label, key string, value *float64, lo, hi float64) {
	ui.Row(c).Width(190).AlignItems(ui.Center).Gap(6).Children(func() {
		ui.Text(c, label).FontSize(13).TextColor(a.pal.muted).NoWrap()
		ui.Box(c).Width(70).Shrink(0).Children(func() {
			a.numberField(c, "prod-"+key, value, lo, hi, 62, 13, 30, 8, 4)
		})
	})
}

func (a *nativeApp) productionCheck(c *ui.Context, value *bool, label string) {
	ui.Box(c).Width(190).Children(func() {
		ui.Checkbox(c, value, label)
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
