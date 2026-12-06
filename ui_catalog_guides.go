package main

import (
	"fmt"
	"math"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"github.com/egoist/mygo/ui"
)

const (
	guideGridGap  = 12
	guideMinCard  = 320
	guideColumns  = 3
)

// catalogGuideContent 是「家园配置」分区：上面是劳作 / 牧场两个 tab，下面是内容网格。
func (a *nativeApp) catalogGuideContent(c *ui.Context) {
	if a.guides == nil {
		a.catalogPanelPlaceholder(c, "家园配置")
		return
	}
	owned := a.guideOwnedCounts()
	width, _ := c.Size()
	avail := width - 80
	columns := int((avail + guideGridGap) / (guideMinCard + guideGridGap))
	if columns < 1 {
		columns = 1
	}
	if columns > 4 {
		columns = 4
	}
	cardWidth := (avail - float32(columns-1)*guideGridGap) / float32(columns)
	ui.Scroll(c).Grow(1).Children(func() {
		ui.Column(c).FillWidth().Gap(14).Padding(16, 0, 36, 0).Children(func() {
			ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(12).Children(func() {
				a.catalogSegmented(c, &a.catalogState.guideTab, []catalogSegment{
					{Label: a.guides.Homestead.Title},
					{Label: a.guideRanchLabel()},
				})
				if status := a.guideHomeStatus(); status != "" {
					ui.Text(c, status).FontSize(12.5).TextColor(a.pal.muted)
				}
			})
			if a.catalogState.guideTab == 1 {
				a.guideRanchContent(c, owned, columns, cardWidth)
				return
			}
			a.guideHomesteadContent(c, owned, columns, cardWidth)
		})
	})
}

// guideRanchLabel 把牧场上限拼进 tab 文案，旧版就是这么写的。
func (a *nativeApp) guideRanchLabel() string {
	ranch := a.guides.Ranch
	if a.pets == nil {
		return ranch.Title
	}
	_, observed, _ := a.guideRanchOccupancy()
	if limit := exportedStationLimit(a.pets.PastureLimit, observed); limit > 0 {
		return fmt.Sprintf("%s（%d+1）", ranch.Title, limit)
	}
	if observed > 0 {
		return fmt.Sprintf("%s（≥%d 个产出位）", ranch.Title, observed)
	}
	return ranch.Title
}

func (a *nativeApp) guideHomeStatus() string {
	if a.pets == nil {
		return ""
	}
	parts := []string{}
	if a.pets.HomeLV > 0 {
		parts = append(parts, fmt.Sprintf("家园 Lv.%d", a.pets.HomeLV))
	}
	limit := 0
	used := -1
	if a.pets.HomeStationedCount >= 0 && a.pets.HomeLaborLimit > 0 {
		used = a.pets.HomeStationedCount
	}
	if limit == 0 {
		if l := exportedStationLimit(a.pets.HomeLaborLimit, 0); l > 0 {
			limit = l
		} else if l := exportedStationLimit(a.pets.HomeStationedLimit, 0); l > 0 {
			limit = l
		}
	}
	if limit > 0 {
		if used >= 0 {
			parts = append(parts, fmt.Sprintf("驻扎 %d/%d", used, limit))
		} else {
			parts = append(parts, fmt.Sprintf("驻扎上限 %d 只", limit))
		}
	}
	return strings.Join(parts, " · ")
}

func exportedStationLimit(value, minimum int) int {
	if value > 0 && value >= minimum {
		return value
	}
	return 0
}

// guideOwnedCounts 统计每种奇波在仓库里的个体数，用来挂「已有 N」。
func (a *nativeApp) guideOwnedCounts() map[int]int {
	out := map[int]int{}
	if a.pets == nil {
		return out
	}
	for _, pet := range a.pets.Pets {
		out[pet.PetID]++
	}
	return out
}

// guideRanchOccupancy 读牧场记录：产出位数量、观察到的最大位次、采集位是否已驻。
func (a *nativeApp) guideRanchOccupancy() (used int, observed int, collector bool) {
	if a.pets == nil || len(a.pets.Ranches) == 0 {
		return 0, 0, false
	}
	ranch := a.pets.Ranches[0]
	used = len(ranch.ProductPets)
	observed = used
	for _, slot := range ranch.ProductPets {
		if slot.Slot > observed {
			observed = slot.Slot
		}
	}
	collector = ranch.HarvestPetGUID != "" && ranch.HarvestPetGUID != "0"
	return
}

func (a *nativeApp) guideOverview(c *ui.Context, title string, paragraphs, pills []string) {
	ui.Column(c).FillWidth().Border(1, a.pal.line).Radius(16).Background(a.pal.paper).
		Padding(16, 18).Gap(8).Children(func() {
		ui.Text(c, title).FontSize(18).Bold()
		for _, text := range paragraphs {
			if strings.TrimSpace(text) == "" {
				continue
			}
			ui.Text(c, text).FontSize(12).TextColor(a.pal.muted).LineHeight(1.55)
		}
		if len(pills) > 0 {
			ui.Row(c).FillWidth().Gap(6).Margin(2, 0, 0, 0).Children(func() {
				for _, text := range pills {
					ui.Text(c, text).FontSize(12).Bold().TextColor(a.pal.accent).
						Padding(4, 10).Radius(999).Background(a.pal.accentSoft)
				}
			})
		}
	})
}

// guideGrid 按固定列数排卡片，最后一行补空位撑住宽度。
func (a *nativeApp) guideGrid(c *ui.Context, cards []func(*ui.Context), columns int, cardWidth float32) {
	ui.Column(c).FillWidth().Gap(guideGridGap).Children(func() {
		for i := 0; i < len(cards); i += columns {
			ui.Row(c).FillWidth().Gap(guideGridGap).AlignItems(ui.Stretch).Children(func() {
				end := i + columns
				if end > len(cards) {
					end = len(cards)
				}
				for _, card := range cards[i:end] {
					card := card
					ui.Box(c).Width(cardWidth).Children(func() { card(c) })
				}
				for fill := end; fill < i+columns; fill++ {
					ui.Box(c).Width(cardWidth)
				}
			})
		}
	})
}

func (a *nativeApp) guideCard(c *ui.Context, collector bool, body func()) {
	border := a.pal.line
	background := a.pal.paper
	if collector {
		border = mixColor(a.pal.accent, a.pal.line, 0.42)
		background = mixColor(a.pal.accentSoft, a.pal.paper, 0.32)
	}
	ui.Column(c).FillWidth().Border(1, border).Radius(14).Background(background).
		Padding(14, 16).Gap(10).Children(body)
}

func mixColor(over, under ui.Color, weight float32) ui.Color {
	blend := func(a, b uint8) uint8 { return uint8(float32(a)*weight + float32(b)*(1-weight)) }
	return ui.RGBA(blend(over.R, under.R), blend(over.G, under.G), blend(over.B, under.B), 1)
}

func (a *nativeApp) guideCardHead(c *ui.Context, title, note, badge string, accentBadge bool) {
	ui.Row(c).FillWidth().AlignItems(ui.Center).Justify(ui.SpaceBetween).Gap(8).Children(func() {
		ui.Row(c).AlignItems(ui.End).Gap(8).Clip().Children(func() {
			ui.Text(c, title).FontSize(15).Bold().NoWrap()
			if note != "" {
				ui.Text(c, note).FontSize(15).Bold().TextColor(a.pal.accent).NoWrap()
			}
		})
		if badge != "" {
			a.guideBadge(c, badge, accentBadge)
		}
	})
}

func (a *nativeApp) guideBadge(c *ui.Context, text string, accent bool) {
	background := a.pal.surface
	color := a.pal.muted
	if accent {
		background = a.pal.accentSoft
		color = a.pal.accent
	}
	ui.Text(c, text).FontSize(11).Bold().TextColor(color).NoWrap().
		Padding(2, 8).Radius(999).Background(background)
}

func (a *nativeApp) guideKibos(c *ui.Context, ids []string, owned map[int]int) {
	ui.Row(c).FillWidth().Wrap().Gap(6).Children(func() {
		for _, id := range ids {
			a.guideKibo(c, id, owned)
		}
	})
}

// guideKibo 是一颗物种按钮：立绘 + 名字 + 绿色「已有 N」，点开图鉴详情。
func (a *nativeApp) guideKibo(c *ui.Context, id string, owned map[int]int) {
	item := a.catalogItemByID(id)
	if item == nil {
		return
	}
	count := owned[item.PetIDValue()]
	button := ui.ButtonBase(c).Padding(4, 9, 4, 5).Radius(10).Border(1, a.pal.line).
		Background(a.pal.surface).AlignItems(ui.Center).Gap(6).Children(func() {
		a.image(c, nativeCatalogArtPath(*item), 28, 28, nativeInitial(item.Name))
		ui.Text(c, item.Name).FontSize(12.5).Bold().NoWrap()
		if count > 0 {
			ui.Text(c, fmt.Sprintf("已有 %d", count)).FontSize(10.5).Bold().NoWrap().
				TextColor(ui.Hex("#2f6b47")).Padding(1, 5).Radius(5).Background(ui.Hex("#e4f0e8"))
		}
	})
	if button.Hovered() {
		button.BorderColor(a.pal.accent).Background(a.pal.accentSoft)
	}
	if button.Clicked() {
		a.catalogState.selected = id
		a.catalogState.detailOpen = true
	}
}

// PetIDValue 把图鉴 id 转成数字，用来查仓库持有数。
func (item nativeCatalogItem) PetIDValue() int {
	value, _ := strconv.Atoi(item.ID)
	return value
}

func (a *nativeApp) guideReason(c *ui.Context, text string) {
	if text == "" {
		return
	}
	ui.Text(c, text).FontSize(12.5).TextColor(a.pal.muted).LineHeight(1.55)
}

func (a *nativeApp) guideMetrics(c *ui.Context, rows [][2]string) {
	ui.Column(c).FillWidth().Background(a.pal.surface).Radius(9).Padding(8, 10).Gap(4).Children(func() {
		for _, row := range rows {
			ui.Row(c).FillWidth().AlignItems(ui.Baseline).Gap(8).Children(func() {
				ui.Box(c).Width(56).Children(func() {
					ui.Text(c, row[0]).FontSize(11.5).TextColor(a.pal.muted).NoWrap()
				})
				ui.Text(c, row[1]).FontSize(12).Grow(1).NoWrap().Ellipsis(row[1])
			})
		}
	})
}

// ---------------------------------------------------------------- 牧场 tab

func (a *nativeApp) guideRanchContent(c *ui.Context, owned map[int]int, columns int, cardWidth float32) {
	ranch := a.guides.Ranch
	used, observed, collectorUsed := a.guideRanchOccupancy()
	limit := 0
	if a.pets != nil {
		limit = exportedStationLimit(a.pets.PastureLimit, observed)
	}
	slots := limit
	if slots == 0 {
		slots = observed
	}
	if slots == 0 {
		slots = len(ranch.Groups) * 3
	}
	plan := a.guideRanchPlan(ranch.Groups, slots)

	hasRanch := a.pets != nil && len(a.pets.Ranches) > 0
	capacity := ""
	switch {
	case limit > 0 && hasRanch:
		capacity = fmt.Sprintf("产出位已驻扎 %d/%d 只", used, limit)
	case limit > 0:
		capacity = fmt.Sprintf("产出位上限 %d 只", limit)
	case hasRanch:
		capacity = fmt.Sprintf("产出位已驻扎 %d 只 · 上限未导出", used)
		if observed > 0 {
			capacity += fmt.Sprintf("（至少 %d 位）", observed)
		}
	default:
		capacity = "载入牧场记录后显示驻扎数量，当前为基础参考配置。"
	}
	productCount := 0
	seen := map[string]bool{}
	for _, allocation := range plan {
		if allocation.Count == 0 {
			continue
		}
		for _, product := range allocation.Products {
			if !seen[product.Name] {
				seen[product.Name] = true
				productCount++
			}
		}
	}
	pills := []string{fmt.Sprintf("%d 个基础位 · 覆盖 %d 种产物", planBase(plan), productCount)}
	if flex := planFlex(plan); flex > 0 {
		pills = append(pills, fmt.Sprintf("%d 个弹性位 · 默认分给奶、蛋、原石、蜜汁", flex))
	}
	pills = append(pills, "日产按图鉴基础产量计算")

	collectorBadge := "全牧场提效"
	if hasRanch {
		collectorBadge = fmt.Sprintf("采集位 %d/1", boolToInt(collectorUsed))
	}

	a.guideOverview(c, a.guideRanchLabel(), []string{capacity}, pills)

	// 采集位在 main 里是 guide-content 的直接子卡，横跨整行；只有排班卡进网格。
	a.guideCard(c, true, func() {
		a.guideCardHead(c, ranch.Collector.Title, "", collectorBadge, true)
		a.guideKibos(c, ranch.Collector.Kibos, owned)
		a.guideReason(c, ranch.Collector.Reason)
	})
	cards := make([]func(*ui.Context), 0, len(plan))
	for _, allocation := range plan {
		allocation := allocation
		cards = append(cards, func(cc *ui.Context) {
			badge := fmt.Sprintf("%d 只", allocation.Count)
			if allocation.Extra > 0 {
				badge = fmt.Sprintf("%d 只（含弹性 +%d）", allocation.Count, allocation.Extra)
			}
			a.guideCard(cc, false, func() {
				a.guideCardHead(cc, allocation.Group.Name, "", badge, false)
				a.guideKibos(cc, allocation.Group.Kibos, owned)
				a.guideMetrics(cc, [][2]string{
					{"单只日产", guideDailyText(allocation.Products, 1)},
					{"合计日产", guideDailyText(allocation.Products, allocation.Count)},
				})
				a.guideReason(cc, allocation.Group.Reason)
			})
		})
	}
	a.guideGrid(c, cards, columns, cardWidth)
}

type guideRanchAllocation struct {
	Group    nativeRanchGroup
	Count    int
	Extra    int
	Products []nativeCatalogRanch
}

func (a *nativeApp) guideRanchPlan(groups []nativeRanchGroup, slots int) []guideRanchAllocation {
	base := slots
	if max := len(groups) * 3; base > max {
		base = max
	}
	flex := slots - base
	allocations := make([]guideRanchAllocation, len(groups))
	for i, group := range groups {
		count := base / len(groups)
		if i < base%len(groups) {
			count++
		}
		var products []nativeCatalogRanch
		for _, id := range group.Kibos {
			if item := a.catalogItemByID(id); item != nil && len(item.Ranch) > 0 {
				products = item.Ranch
				break
			}
		}
		allocations[i] = guideRanchAllocation{Group: group, Count: count, Products: products}
	}
	flexIndexes := []int{}
	for i, allocation := range allocations {
		if allocation.Group.Flex {
			flexIndexes = append(flexIndexes, i)
		}
	}
	if len(flexIndexes) > 0 {
		for i := 0; i < flex; i++ {
			index := flexIndexes[i%len(flexIndexes)]
			allocations[index].Count++
			allocations[index].Extra++
		}
	}
	return allocations
}

func planBase(plan []guideRanchAllocation) int {
	base := 0
	for _, allocation := range plan {
		base += allocation.Count - allocation.Extra
	}
	return base
}

func planFlex(plan []guideRanchAllocation) int {
	flex := 0
	for _, allocation := range plan {
		flex += allocation.Extra
	}
	return flex
}

func guideDailyText(products []nativeCatalogRanch, factor int) string {
	if len(products) == 0 {
		return "暂无数据"
	}
	parts := make([]string, 0, len(products))
	for _, product := range products {
		parts = append(parts, fmt.Sprintf("%s %s", product.Name, trimNumber(product.ExpectedPerDay*float64(factor))))
	}
	return strings.Join(parts, " · ")
}

func boolToInt(value bool) int {
	if value {
		return 1
	}
	return 0
}

// ------------------------------------------------------------- 劳作 tab

func (a *nativeApp) guideHomesteadContent(c *ui.Context, owned map[int]int, columns int, cardWidth float32) {
	guide := a.guides.Homestead
	hasInventory := a.pets != nil && len(a.pets.Pets) > 0
	paragraph := "载入「我的奇波」数据后，可按工种评分和对口天赋推荐仓库个体。"
	if hasInventory {
		paragraph = "优先用存档配表换算基础效果，缺项用内置参考表。总效率计入该场景适用的天赋，未计入心得、建筑加成和配方取整。返料和饱腹单列。"
	}
	paragraphs := []string{paragraph}
	if !hasInventory {
		paragraphs = append(paragraphs, guide.Summary)
	}
	a.guideOverview(c, guide.Title, paragraphs, nil)

	cards := make([]func(*ui.Context), 0, len(guide.Jobs))
	for _, job := range guide.Jobs {
		job := job
		cards = append(cards, func(cc *ui.Context) {
			a.guideJobCard(cc, job, owned, hasInventory)
		})
	}
	a.guideGrid(c, cards, columns, cardWidth)
}

func (a *nativeApp) guideJobCard(c *ui.Context, job nativeHomesteadJob, owned map[int]int, hasInventory bool) {
	a.guideCard(c, false, func() {
		a.guideCardHead(c, job.Job, job.DeploymentNote, "评分 "+job.Range, false)
		if hasInventory {
			a.guideCandidates(c, job)
			a.guideJobReference(c, job, owned)
			return
		}
		a.guideKibos(c, job.Kibos, owned)
		a.guideReason(c, job.Reason)
	})
}

// guideJobReference 是旧版的「物种参考」details，默认收起。
func (a *nativeApp) guideJobReference(c *ui.Context, job nativeHomesteadJob, owned map[int]int) {
	key := job.Job + "|reference"
	open := a.catalogState.guideOpen != nil && a.catalogState.guideOpen[key]
	arrow := "▸"
	if open {
		arrow = "▾"
	}
	head := ui.ButtonBase(c).Padding(0).Background(ui.Transparent).Justify(ui.Start).Children(func() {
		ui.Text(c, arrow+" 物种参考").FontSize(12.5).TextColor(a.pal.muted)
	})
	if head.Clicked() {
		if a.catalogState.guideOpen == nil {
			a.catalogState.guideOpen = map[string]bool{}
		}
		a.catalogState.guideOpen[key] = !open
	}
	if open {
		ui.Column(c).FillWidth().Gap(7).Margin(7, 0, 0, 0).Children(func() {
			a.guideKibos(c, job.Kibos, owned)
			a.guideReason(c, job.Reason)
		})
	}
}

// guideCandidates 选出当前产出场景下效率最高的 3 只，并允许切换场景。
func (a *nativeApp) guideCandidates(c *ui.Context, job nativeHomesteadJob) {
	candidates := a.guideJobCandidates(job)
	if len(candidates) == 0 {
		a.guideReason(c, "仓库暂无该工种的个体。")
		return
	}
	targets := job.OutputTargets
	target := targets[0]
	if a.catalogState.guideTarget != nil {
		if id, ok := a.catalogState.guideTarget[job.LaborID]; ok {
			for _, candidate := range targets {
				if candidate.ID == id {
					target = candidate
					break
				}
			}
		}
	}
	// 当前选中的场景放在第一个，排序后取前 3。
	render := func(active nativeOutputTarget) {
		ranked := make([]guideCandidateOutput, 0, len(candidates))
		for _, candidate := range candidates {
			output := a.guideOutput(candidate, active.ID, active.Field)
			ranked = append(ranked, guideCandidateOutput{Candidate: candidate, Output: output})
		}
		sort.SliceStable(ranked, func(i, j int) bool {
			left, right := ranked[i].Output.Total, ranked[j].Output.Total
			if math.IsNaN(left) {
				left = -1
			}
			if math.IsNaN(right) {
				right = -1
			}
			return left > right
		})
		limit := 3
		if len(ranked) < limit {
			limit = len(ranked)
		}
		ui.Column(c).FillWidth().Gap(5).Children(func() {
			for _, row := range ranked[:limit] {
				a.guideCandidateRow(c, row)
			}
		})
	}

	if len(targets) == 1 {
		label := targets[0].Label
		if targets[0].Field == "AccessoryTimeReduct" {
			label += " · 锻造先锋单列，叠加规则待核"
		}
		ui.Column(c).FillWidth().Gap(6).Children(func() {
			ui.Text(c, label).FontSize(12.5).TextColor(a.pal.muted)
			render(targets[0])
		})
		return
	}

	labels := make([]string, 0, len(targets))
	for _, target := range targets {
		labels = append(labels, target.Label)
	}
	current := target.Label
	before := current
	ui.Column(c).FillWidth().Gap(6).Children(func() {
		ui.Row(c).FillWidth().Children(func() {
			ui.Select(c, &current, labels).FontSize(12.5)
		})
		render(target)
	})
	if current != before {
		for _, candidate := range targets {
			if candidate.Label == current {
				if a.catalogState.guideTarget == nil {
					a.catalogState.guideTarget = map[int]int{}
				}
				a.catalogState.guideTarget[job.LaborID] = candidate.ID
				break
			}
		}
	}
}

type guideCandidate struct {
	Pet     nativePet
	Grade   int
	Talents []guideTalent
}

type guideTalent struct {
	ID      int
	Name    string
	Level   int
	LaborID int
	Effect  *guideTalentEffect
}

type guideTalentEffect struct {
	Kind    string
	Label   string
	Percent float64
}

type guideOutput struct {
	Base     float64
	Total    float64
	Label    string
	RateInfo string
	HasBase  bool
	HasTotal bool
}

type guideCandidateOutput struct {
	Candidate guideCandidate
	Output    guideOutput
}

var guidePercentPattern = regexp.MustCompile(`(\d+(?:\.\d+)?)\s*[%％]`)

// guideTalentEffect 从天赋描述里认效果，旧版同样只认百分比与关键词。
func parseGuideTalentEffect(desc string) *guideTalentEffect {
	match := guidePercentPattern.FindStringSubmatch(desc)
	if match == nil {
		return nil
	}
	percent, err := strconv.ParseFloat(match[1], 64)
	if err != nil {
		return nil
	}
	kind := ""
	label := ""
	switch {
	case strings.Contains(desc, "返还"):
		kind, label = "refund", "返料"
	case strings.Contains(desc, "双倍产物") || (strings.Contains(desc, "产物") && strings.Contains(desc, "翻倍")):
		kind, label = "double", "双倍"
	case strings.Contains(desc, "饱腹值消耗"):
		kind, label = "satiety", "饱腹消耗 −"
	case strings.Contains(desc, "所需时间") || strings.Contains(desc, "间隔时间"):
		kind, label = "time", "耗时 −"
	}
	if kind == "" {
		return nil
	}
	return &guideTalentEffect{Kind: kind, Label: label, Percent: percent}
}

func (a *nativeApp) guideJobCandidates(job nativeHomesteadJob) []guideCandidate {
	if a.pets == nil {
		return nil
	}
	out := []guideCandidate{}
	for _, pet := range a.pets.Pets {
		grade := 0
		for _, labor := range pet.Labor {
			if labor.LaborID == job.LaborID {
				grade = labor.LaborGrade
				break
			}
		}
		if grade <= 0 {
			continue
		}
		talents := []guideTalent{}
		for _, raw := range pet.TalentIDs {
			talent, ok := a.pets.HomeTalents[strconv.FormatInt(raw, 10)]
			if !ok || talent.Level <= 0 {
				continue
			}
			laborID := talentPrefixToLabor[int(raw)/10000]
			if laborID != job.LaborID {
				continue
			}
			talents = append(talents, guideTalent{
				ID:      int(raw),
				Name:    talent.Name,
				Level:   talent.Level,
				LaborID: laborID,
				Effect:  parseGuideTalentEffect(talent.Desc),
			})
		}
		sort.SliceStable(talents, func(i, j int) bool { return talents[i].Level > talents[j].Level })
		out = append(out, guideCandidate{Pet: pet, Grade: grade, Talents: talents})
	}
	sort.SliceStable(out, func(i, j int) bool {
		left, right := out[i], out[j]
		if left.Grade != right.Grade {
			return left.Grade > right.Grade
		}
		leftEffect := hasGuideEffect(left.Talents)
		rightEffect := hasGuideEffect(right.Talents)
		if leftEffect != rightEffect {
			return leftEffect
		}
		if left.Pet.Grade != right.Pet.Grade {
			return left.Pet.Grade > right.Pet.Grade
		}
		if left.Pet.BoxIndex != right.Pet.BoxIndex {
			return left.Pet.BoxIndex < right.Pet.BoxIndex
		}
		return left.Pet.BoxSlot < right.Pet.BoxSlot
	})
	return out
}

func hasGuideEffect(talents []guideTalent) bool {
	for _, talent := range talents {
		if talent.Effect != nil {
			return true
		}
	}
	return false
}

// guideOutput 复刻旧版的效率换算：评分减免 × 对口天赋，双倍按期望叠乘。
func (a *nativeApp) guideOutput(candidate guideCandidate, target int, field string) guideOutput {
	out := guideOutput{}
	raw := -1
	source := ""
	if a.pets != nil {
		if byField, ok := a.pets.LaborEfficiency[strconv.Itoa(candidate.Grade)]; ok {
			if value, ok := byField[field]; ok && value >= 0 && value < 10000 {
				raw = value
				source = "存档配表"
			}
		}
	}
	if raw < 0 && a.outputRates != nil {
		if values, ok := a.outputRates.BasisPointsByScore[field]; ok && candidate.Grade > 0 && candidate.Grade <= len(values) {
			raw = values[candidate.Grade-1]
			source = "内置参考表"
		}
	}
	hasRate := raw >= 0
	if hasRate {
		out.RateInfo = fmt.Sprintf("%s = %d · %.2f%%（%s）", field, raw, float64(raw)/100, source)
	}
	if field != "maturity" && !hasRate {
		return out
	}
	scoreEffect := float64(raw) / 10000
	if field == "SeedRecycle" || field == "SeedHarvest" {
		out.Total = scoreEffect
		out.HasTotal = true
		if field == "SeedRecycle" {
			out.Label = "省种概率 +"
		} else {
			out.Label = "获种概率 +"
		}
		return out
	}

	timeReduction := 0.0
	doubleChance := 0.0
	divisor := 10000
	if target >= 10000 {
		divisor = 100
	}
	for _, talent := range candidate.Talents {
		if talent.Effect == nil || target != talent.ID/divisor {
			continue
		}
		rate := talent.Effect.Percent / 100
		if talent.Effect.Kind == "time" && rate < 1 && rate > timeReduction {
			timeReduction = rate
		}
		if talent.Effect.Kind == "double" && rate <= 1 && rate > doubleChance {
			doubleChance = rate
		}
	}
	if field == "maturity" {
		if timeReduction >= 1 {
			return out
		}
		out.Total = 1/(1-timeReduction) - 1
		out.HasTotal = true
		out.Label = "成熟阶段 +"
		return out
	}
	baseTime := 1 - scoreEffect
	if baseTime <= 0 {
		return out
	}
	remaining := baseTime
	switch field {
	case "WaterTimeReduct":
		remaining = baseTime - timeReduction
	case "AccessoryTimeReduct":
		remaining = baseTime
	default:
		remaining = baseTime * (1 - timeReduction)
	}
	out.Base = 1/baseTime - 1
	out.HasBase = true
	if remaining > 0 {
		out.Total = (1+doubleChance)/remaining - 1
		out.HasTotal = true
	}
	out.Label = "总效率 +"
	return out
}

func (a *nativeApp) guideCandidateRow(c *ui.Context, row guideCandidateOutput) {
	candidate := row.Candidate
	pet := candidate.Pet
	name := strings.TrimSpace(pet.Name)
	item := a.catalogItemByID(strconv.Itoa(pet.PetID))
	if name == "" && item != nil {
		name = item.Name
	}
	if name == "" {
		name = fmt.Sprintf("物种 %d", pet.PetID)
	}
	house := strings.TrimSpace(pet.BoxName)
	if house == "" && pet.BoxIndex > 0 {
		house = fmt.Sprintf("奇波小屋%d号", pet.BoxIndex)
	}
	location := house
	if location == "" {
		location = "未放入小屋"
	}
	if pet.BoxSlot > 0 {
		location += fmt.Sprintf(" · %d 号位", pet.BoxSlot)
	}
	building := ""
	if a.pets != nil {
		building = a.pets.BuildNames[strconv.FormatInt(pet.WorkBuildID, 10)]
	}
	if building == "" {
		if pet.RanchBlockID > 0 {
			building = "牧场"
		} else if pet.WorkBuildID > 0 || pet.InHomeHub {
			building = "劳作"
		}
	}
	if building != "" {
		location += " · " + building
	}
	species := ""
	if item != nil && item.Name != name {
		species = item.Name
	}
	if species != "" {
		location = species + " · " + location
	}

	totalText := "效果待核"
	if row.Output.HasTotal {
		totalText = fmt.Sprintf("%s%.2f%%", row.Output.Label, row.Output.Total*100)
	}
	scoreText := fmt.Sprintf("评分 %d", candidate.Grade)
	if row.Output.HasBase {
		scoreText += fmt.Sprintf(" · 基础 +%d%%", int(math.Floor(row.Output.Base*100+1e-7)))
	}

	button := ui.ButtonBase(c).FillWidth().Padding(7, 9).Radius(9).Background(a.pal.surface).
		Border(1, ui.Transparent).AlignItems(ui.Start).Gap(7).Children(func() {
		ui.Box(c).Width(32).Height(34).Children(func() {
			if item != nil {
				a.image(c, nativeCatalogArtPath(*item), 32, 34, nativeInitial(name))
			}
		})
		ui.Column(c).Grow(1).Gap(3).Children(func() {
			ui.Row(c).FillWidth().AlignItems(ui.End).Justify(ui.SpaceBetween).Gap(7).Children(func() {
				ui.Text(c, name).FontSize(13).Bold().Grow(1).Ellipsis(name)
				ui.Column(c).Gap(0).AlignItems(ui.End).Children(func() {
					ui.Text(c, totalText).FontSize(13).Bold().NoWrap()
					ui.Text(c, scoreText).FontSize(11).TextColor(a.pal.muted).NoWrap()
				})
			})
			ui.Text(c, location).FontSize(11.5).TextColor(a.pal.muted).NoWrap().Ellipsis(location)
			if len(candidate.Talents) > 0 {
				ui.Row(c).FillWidth().Wrap().Gap(4).Children(func() {
					for _, talent := range candidate.Talents {
						text := fmt.Sprintf("%s Lv.%d", talent.Name, talent.Level)
						if talent.Effect != nil {
							text += fmt.Sprintf(" · %s %g%%", talent.Effect.Label, talent.Effect.Percent)
						}
						ui.Text(c, text).FontSize(10.5).Bold().TextColor(ui.Hex("#2f6b47")).NoWrap().
							Padding(1, 5).Radius(5).Background(ui.Hex("#e4f0e8"))
					}
				})
			}
		})
	})
	if button.Hovered() {
		button.BorderColor(a.pal.accent).Background(a.pal.accentSoft)
	}
	if button.Clicked() {
		a.jumpToPetGUID(pet.GUID)
	}
}

// jumpToPetGUID 跳回「我的奇波」，先清掉会把这只藏起来的筛选。
func (a *nativeApp) jumpToPetGUID(guid string) {
	if guid == "" {
		return
	}
	a.petsState.tab = 0
	a.petsState.query = ""
	a.petsState.assignment = ""
	a.petsState.release = ""
	a.petsState.box = ""
	a.petsState.filter = newFilterState()
	a.petsState.detailOpen = true
	a.petsState.selected = guid
	a.setPage(nativePagePets)
}
