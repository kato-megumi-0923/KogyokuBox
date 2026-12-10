package app

import (
	"fmt"
	"strings"
)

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
