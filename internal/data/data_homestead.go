package data

import ()

type nativeHomestead struct {
	Source         string                         `json:"source"`
	Version        string                         `json:"version"`
	UpdatedAt      string                         `json:"updatedAt"`
	Counts         nativeHomesteadCounts          `json:"counts"`
	MarketTags     []string                       `json:"marketTags"`
	SeedShopLimits []nativeSeedShopLimit          `json:"seedShopLimits"`
	Foods          []nativeFood                   `json:"foods"`
	Seeds          []nativeSeed                   `json:"seeds"`
	Items          map[string]nativeHomesteadItem `json:"items"`
}

type nativeSeedShopLimit struct {
	SeedName   string  `json:"seedName"`
	PackSize   float64 `json:"packSize"`
	PackLimit  float64 `json:"packLimit"`
	DailyLimit float64 `json:"dailyLimit"`
	PackPrice  float64 `json:"packPrice"`
}

type nativeSeed struct {
	ID            string              `json:"id"`
	Name          string              `json:"name"`
	Star          int                 `json:"star"`
	Fields        []string            `json:"fields"`
	GrowMinutes   float64             `json:"growMinutes"`
	NeedsWater    bool                `json:"needsWater"`
	DailyBuyLimit float64             `json:"dailyBuyLimit"`
	PackPrice     float64             `json:"packPrice"`
	Image         string              `json:"image"`
	BaseHarvest   []nativeSeedHarvest `json:"baseHarvest"`
}

type nativeSeedHarvest struct {
	ItemID string  `json:"itemId"`
	Name   string  `json:"name"`
	AvgQty float64 `json:"avgQty"`
}

type nativeHomesteadItem struct {
	ID              string             `json:"id"`
	Name            string             `json:"name"`
	Rarity          int                `json:"rarity"`
	Group           string             `json:"group"`
	SubType         string             `json:"subType"`
	SellPrice       float64            `json:"sellPrice"`
	MarketTags      []string           `json:"marketTags"`
	Sources         []string           `json:"sources"`
	ProcessDuration float64            `json:"processDuration"`
	Recipes         []nativeFoodRecipe `json:"recipes"`
	SeedSources     []nativeSeedSource `json:"seedSources"`
	Image           string             `json:"image"`
}

type nativeSeedSource struct {
	SeedID string `json:"seedId"`
}

type nativeHomesteadCounts struct {
	Foods    int `json:"foods"`
	Seeds    int `json:"seeds"`
	Items    int `json:"items"`
	Products int `json:"products"`
}

type nativeFood struct {
	ID           string             `json:"id"`
	Name         string             `json:"name"`
	Category     string             `json:"category"`
	TierLevel    int                `json:"tierLevel"`
	Rarity       int                `json:"rarity"`
	Satiety      int                `json:"satiety"`
	Effect       string             `json:"effect"`
	SellPrice    float64            `json:"sellPrice"`
	MarketTags   []string           `json:"marketTags"`
	Sources      []string           `json:"sources"`
	CookDuration float64            `json:"cookDuration"`
	Image        string             `json:"image"`
	Recipes      []nativeFoodRecipe `json:"recipes"`
}

type nativeFoodRecipe struct {
	Tier     int                     `json:"tier"`
	Quantity float64                 `json:"quantity"`
	Required []nativeFoodRequirement `json:"required"`
}

type nativeFoodRequirement struct {
	ID       string  `json:"id"`
	Name     string  `json:"name"`
	Quantity float64 `json:"quantity"`
}
