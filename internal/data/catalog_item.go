package data

import "strconv"

// PetIDValue 把图鉴 id 转成数字，用来查仓库持有数。
func (item nativeCatalogItem) PetIDValue() int {
	value, _ := strconv.Atoi(item.ID)
	return value
}
