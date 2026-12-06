package main

import (
	"fmt"
	"strings"

	"github.com/egoist/mygo/ui"
)

func (a *nativeApp) filteredFoods() []nativeFood {
	if a.homestead == nil {
		return nil
	}
	query := strings.TrimSpace(a.homeState.query)
	out := make([]nativeFood, 0, len(a.homestead.Foods))
	for _, food := range a.homestead.Foods {
		if query != "" && !strings.Contains(food.Name, query) {
			continue
		}
		out = append(out, food)
	}
	return out
}

func (a *nativeApp) homePage(c *ui.Context) {
	foods := a.filteredFoods()
	ui.Column(c).Fill().Padding(14, 36, 22, 36).Gap(14).Children(func() {
		ui.Row(c).FillWidth().AlignItems(ui.End).Gap(18).Children(func() {
			ui.Column(c).Grow(1).Gap(2).Children(func() {
				ui.Text(c, "烹饪收益").FontSize(30).Bold().LineHeight(1.15)
				sub := "蓝色星原：旅谣 · 数据加载中"
				if a.homestead != nil {
					sub = fmt.Sprintf("料理 %d 条 · 种子 %d 条 · 物品 %d 条",
						a.homestead.Counts.Foods, a.homestead.Counts.Seeds, a.homestead.Counts.Items)
				}
				ui.Text(c, sub).FontSize(13).TextColor(a.pal.muted)
			})
			ui.SearchField(c, &a.homeState.query).Width(280).Placeholder("搜索料理")
		})
		a.homeSummary(c)
		if a.homestead == nil {
			a.notice(c, "烹饪数据没有载入。"+a.errorSuffix(a.homesteadErr))
			return
		}
		ui.Row(c).FillWidth().AlignItems(ui.Center).Children(func() {
			ui.Text(c, "料理一览").FontSize(16).Bold()
			ui.Box(c).Grow(1)
			ui.Text(c, "原生版本先展示基础数据，收益公式下一步接入").FontSize(11).TextColor(a.pal.muted)
		})
		ui.List(c, &a.homeState.list, len(foods), func(i int) {
			a.foodRow(c, &foods[i])
		}).Grow(1)
	})
}

func (a *nativeApp) homeSummary(c *ui.Context) {
	if a.homestead == nil {
		return
	}
	ui.Row(c).FillWidth().Gap(10).Children(func() {
		a.statCard(c, "常规田", fmt.Sprint(a.settings.NormalPlots), "块")
		a.statCard(c, "良田", fmt.Sprint(a.settings.FertilePlots), "块")
		a.statCard(c, "料理", fmt.Sprint(a.homestead.Counts.Foods), "条")
		a.statCard(c, "种子", fmt.Sprint(a.homestead.Counts.Seeds), "条")
		a.statCard(c, "行情标签", fmt.Sprint(len(a.homestead.MarketTags)), "个")
	})
}

func (a *nativeApp) foodRow(c *ui.Context, food *nativeFood) {
	ui.Row(c).FillWidth().Height(52).Padding(8, 12).Gap(10).AlignItems(ui.Center).
		BorderWidth(1, 0, 0, 0).BorderColor(a.pal.line).Children(func() {
		a.image(c, nativeDataImagePath(food.Image), 30, 30, nativeInitial(food.Name))
		ui.Column(c).Grow(1).MinWidth(0).Gap(1).Children(func() {
			ui.Text(c, food.Name).FontSize(13).Bold().Ellipsis(food.Name)
			ui.Text(c, food.Category+" · "+rarityText(food.Rarity)+" · 饱食 "+fmt.Sprint(food.Satiety)).
				FontSize(10).TextColor(a.pal.muted)
		})
		ui.Text(c, fmt.Sprintf("%s 币", nativeFloat(food.SellPrice))).Width(80).FontSize(12)
		ui.Text(c, "烹饪 "+fmtDuration(food.CookDuration)).Width(100).FontSize(11).TextColor(a.pal.muted)
		ui.Text(c, food.Effect).Width(360).FontSize(11).TextColor(a.pal.muted).Ellipsis(food.Effect)
		ui.Text(c, "详情后续").Width(60).FontSize(10).TextColor(a.pal.muted)
	})
}
