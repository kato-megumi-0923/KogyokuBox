package app

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"strings"

	"kogyokubox/assets"
)

// nativeInventory is the part of the game export the native pages need.
// New exports wrap it in an "inventory" field, old exports are flat.
type nativeInventory struct {
	PlayerName         string                      `json:"player_name"`
	HomeLV             int                         `json:"home_lv"`
	ItemCount          int                         `json:"item_count"`
	SeedWarehouseCount int                         `json:"seed_warehouse_count"`
	Items              []nativeInventoryItem       `json:"items"`
	SeedWarehouse      []nativeInventoryItem       `json:"seed_warehouse"`
	ItemDetails        map[string]nativeItemDetail `json:"item_details"`
	Farmlands          *nativeFarmlands            `json:"farmlands"`
	Trees              []nativeFruitTree           `json:"trees"`
}

// nativeFruitTree 是插件采到的已种植果树；旧快照没有这个字段时为空。
type nativeFruitTree struct {
	GUID            int64             `json:"guid"`
	BuildID         int64             `json:"build_id"`
	SeedID          int64             `json:"seed_id"`
	Name            string            `json:"name"`
	Star            int               `json:"star"`
	StarExp         int               `json:"star_exp"`
	State           int               `json:"state"`
	StateStartTime  int64             `json:"state_start_time"`
	StateFinishTime int64             `json:"state_finish_time"`
	WaterNum        int               `json:"water_num"`
	WaterMax        int               `json:"water_max"`
	Harvest         []nativeFruitItem `json:"harvest"`
	HarvestCount    int               `json:"harvest_count"`
}

type nativeFruitItem struct {
	ID    int64  `json:"id"`
	Name  string `json:"name"`
	Count int    `json:"count"`
}

type nativeFarmlands struct {
	Normal  int `json:"normal"`
	Fertile int `json:"fertile"`
}

type nativeInventoryItem struct {
	ID                 int64   `json:"id"`
	Name               string  `json:"name"`
	Count              float64 `json:"count"`
	BagCount           float64 `json:"bag_count"`
	SeedWarehouseCount float64 `json:"seed_warehouse_count"`
	BagType            int     `json:"bag_type"`
	ItemType           int     `json:"item_type"`
	Rarity             int     `json:"rarity"`
}

type nativeItemDetail struct {
	Desc        string `json:"desc"`
	Icon        string `json:"icon"`
	Name        string `json:"name"`
	SpecialDesc string `json:"special_desc"`
	SubType     int    `json:"sub_type"`
}

type nativeStorageRow struct {
	Item     nativeInventoryItem
	FromSeed bool
	Group    string
	Usage    string
	Count    float64
}

type nativeCrafting struct {
	Source           string            `json:"source"`
	DataVersion      string            `json:"dataVersion"`
	FetchedAt        string            `json:"fetchedAt"`
	Count            int               `json:"count"`
	MissingMaterials []string          `json:"missingMaterials"`
	Items            []nativeCraftItem `json:"items"`
}

type nativeCraftItem struct {
	ID              string           `json:"id"`
	Name            string           `json:"name"`
	OutputID        string           `json:"outputId"`
	Tier            string           `json:"tier"`
	Category        string           `json:"category"`
	Facilities      []string         `json:"facilities"`
	Duration        float64          `json:"duration"`
	CurrentDuration float64          `json:"currentDuration"`
	OutputQty       float64          `json:"outputQty"`
	Materials       []nativeMaterial `json:"materials"`
	SellPrice       *float64         `json:"sellPrice"`
	Image           string           `json:"image"`
}

type nativeMaterial struct {
	Name     string  `json:"name"`
	Quantity float64 `json:"quantity"`
}

type nativeCraftInfo struct {
	Rounds  float64
	HasInfo bool
}

type nativeCatalog struct {
	Version string              `json:"version"`
	Source  string              `json:"source"`
	Items   []nativeCatalogItem `json:"items"`
}

type nativeCatalogLabor struct {
	ID   string  `json:"id"`
	Name string  `json:"name"`
	Min  float64 `json:"min"`
	Max  float64 `json:"max"`
}

type nativeCatalogRanch struct {
	ID             string  `json:"id"`
	Name           string  `json:"name"`
	ExpectedPerDay float64 `json:"expectedPerDay"`
}

type nativeCatalogMount struct {
	Min float64 `json:"min"`
	Max float64 `json:"max"`
}

type nativeCatalogItem struct {
	ID             string                `json:"id"`
	Name           string                `json:"name"`
	Number         string                `json:"number"`
	Art            string                `json:"art"`
	Facets         map[string][]string   `json:"facets"`
	Labor          []nativeCatalogLabor  `json:"labor"`
	Ranch          []nativeCatalogRanch  `json:"ranch"`
	Mount          *nativeCatalogMount   `json:"mount"`
	WildLevel      string                `json:"wildLevel"`
	CaptureRegions []nativeCatalogRegion `json:"captureRegions"`
}

// nativeCatalogRegion 是图鉴里的捕捉地区（截图在本地数据里通常为空）。
type nativeCatalogRegion struct {
	Name       string             `json:"name"`
	MapURL     string             `json:"mapUrl"`
	Locations  []string           `json:"locations"`
	Screenshot *nativeRegionImage `json:"screenshot"`
}

type nativeRegionImage struct {
	File    string `json:"file"`
	Caption string `json:"caption"`
}

// nativeEvolutionStep 是 evolutions.json 里的一环：进化后的 id 与达成条件。
type nativeEvolutionStep struct {
	ID       string `json:"id"`
	Level    int    `json:"level"`
	Material string `json:"material"`
}

type nativeEvolutions struct {
	Source string                  `json:"source"`
	Chains [][]nativeEvolutionStep `json:"chains"`
}

// nativeTeamSlot 是推荐队伍里的一个位置：角色 + 奇波 id + 可替换奇波。
type nativeTeamSlot struct {
	Character    string   `json:"character"`
	Position     string   `json:"position"`
	Kibo         string   `json:"kibo"`
	Alternatives []string `json:"alternatives"`
}

type nativeTeam struct {
	Name   string           `json:"name"`
	Mode   string           `json:"mode"`
	Scope  string           `json:"scope"`
	Source string           `json:"source"`
	Slots  []nativeTeamSlot `json:"slots"`
}

// nativeCapturePoint 是 capture-points.json 里的一个候选点位，map 是地图像素坐标。
type nativeCapturePoint struct {
	ID         string    `json:"id"`
	Position   []float64 `json:"position"`
	Type       string    `json:"type"`
	Appearance string    `json:"appearance"`
	Map        []float64 `json:"map"`
}

// nativeCaptureGroup 是一张地图上的点位集合，同一只奇波会按地区分成多组。
type nativeCaptureGroup struct {
	Name   string               `json:"name"`
	MapID  string               `json:"mapId"`
	Points []nativeCapturePoint `json:"points"`
}

// nativeCaptureGroups 保留 JSON 里的分组顺序，旧版是按文件顺序逐个渲染的。
type nativeCaptureGroups []nativeCaptureGroup

func (g *nativeCaptureGroups) UnmarshalJSON(data []byte) error {
	dec := json.NewDecoder(bytes.NewReader(data))
	token, err := dec.Token()
	if err != nil {
		return err
	}
	if delim, ok := token.(json.Delim); !ok || delim != '{' {
		return fmt.Errorf("capture groups: expected object")
	}
	for dec.More() {
		key, err := dec.Token()
		if err != nil {
			return err
		}
		var group nativeCaptureGroup
		if err := dec.Decode(&group); err != nil {
			return err
		}
		if group.Name == "" {
			group.Name = key.(string)
		}
		*g = append(*g, group)
	}
	_, err = dec.Token()
	return err
}

type nativeMapLandmark struct {
	ID       string    `json:"id"`
	Type     string    `json:"type"`
	Landmark string    `json:"landmark"`
	Icon     string    `json:"icon"`
	Map      []float64 `json:"map"`
}

type nativeMapLandmarkSet struct {
	Points []nativeMapLandmark `json:"points"`
}

type nativeFlisData struct {
	Landmarks []nativeMapLandmark            `json:"landmarks"`
	Captures  map[string]nativeCaptureGroups `json:"captures"`
}

// nativeOutputTarget 是工种卡里的一个产出场景：[id, 名称, 效率字段]。
type nativeOutputTarget struct {
	ID    int
	Label string
	Field string
}

func (t *nativeOutputTarget) UnmarshalJSON(data []byte) error {
	var raw []any
	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}
	if len(raw) < 3 {
		return fmt.Errorf("output target: want 3 fields")
	}
	if id, ok := raw[0].(float64); ok {
		t.ID = int(id)
	}
	if label, ok := raw[1].(string); ok {
		t.Label = label
	}
	if field, ok := raw[2].(string); ok {
		t.Field = field
	}
	return nil
}

type nativeHomesteadJob struct {
	Job                 string               `json:"job"`
	LaborID             int                  `json:"laborId"`
	OutputTargets       []nativeOutputTarget `json:"outputTargets"`
	DefaultOutputTarget int                  `json:"defaultOutputTarget"`
	DeploymentNote      string               `json:"deploymentNote"`
	RecommendationCount int                  `json:"recommendationCount"`
	Range               string               `json:"range"`
	Kibos               []string             `json:"kibos"`
	Reason              string               `json:"reason"`
}

type nativeHomesteadGuide struct {
	Title   string               `json:"title"`
	Summary string               `json:"summary"`
	Jobs    []nativeHomesteadJob `json:"jobs"`
}

type nativeRanchGroup struct {
	Name   string   `json:"name"`
	Flex   bool     `json:"flex"`
	Kibos  []string `json:"kibos"`
	Reason string   `json:"reason"`
}

type nativeRanchCollector struct {
	Title  string   `json:"title"`
	Kibos  []string `json:"kibos"`
	Reason string   `json:"reason"`
}

type nativeRanchGuide struct {
	Title     string               `json:"title"`
	Groups    []nativeRanchGroup   `json:"groups"`
	Collector nativeRanchCollector `json:"collector"`
}

type nativeHomesteadGuides struct {
	Ranch     nativeRanchGuide     `json:"ranch"`
	Homestead nativeHomesteadGuide `json:"homestead"`
}

// nativeOutputRates 是内置的工种效率参考表，按评分取基点。
type nativeOutputRates struct {
	Source             string           `json:"source"`
	ResourceVersion    string           `json:"resourceVersion"`
	BasisPointsByScore map[string][]int `json:"basisPointsByScore"`
}

type nativeRanchSlotState struct {
	PetGUID string `json:"pet_guid"`
	Slot    int    `json:"slot"`
}

type nativeRanchState struct {
	BlockID        int                    `json:"block_id"`
	LV             int                    `json:"lv"`
	HarvestPetGUID string                 `json:"harvest_pet_guid"`
	ProductPets    []nativeRanchSlotState `json:"product_pets"`
}

// nativeRating 是 recommendations.json 里的一种强度口径（协战 / 奇波对决）。
type nativeRating struct {
	Tier    string `json:"tier"`
	Variant string `json:"variant"`
	Scope   string `json:"scope"`
	Note    string `json:"note"`
	Source  string `json:"source"`
}

type nativeRecommendations struct {
	Ratings map[string]map[string]nativeRating `json:"ratings"`
	Teams   []nativeTeam                       `json:"teams"`
}

type nativePetExport struct {
	TotalPets       int                  `json:"total_pets"`
	UniqueSpecies   int                  `json:"unique_species"`
	BoxCount        int                  `json:"box_count"`
	BoxLimit        int                  `json:"box_limit"`
	Boxes           []nativePetBox       `json:"boxes"`
	PetCatalogCount int                  `json:"pet_catalog_count"`
	Pets            []nativePet          `json:"pets"`
	PetCatalog      []nativePetCatalog   `json:"pet_catalog"`
	SpeciesCounts   []nativeSpeciesCount `json:"species_counts"`

	HomeLV             int                       `json:"home_lv"`
	HomeStationedCount *int                      `json:"home_stationed_count"`
	HomeStationedLimit int                       `json:"home_stationed_limit"`
	HomeLaborLimit     int                       `json:"home_labor_limit"`
	PastureLimit       int                       `json:"pasture_limit"`
	LaborEfficiency    map[string]map[string]int `json:"labor_efficiency"`
	Ranches            []nativeRanchState        `json:"ranchs"`

	SixDimNames       map[string]string             `json:"six_dim_names"`
	LaborNames        map[string]string             `json:"labor_names"`
	HomeTalents       map[string]nativePetTalent    `json:"home_talents"`
	SkillInfo         map[string]nativePetSkillInfo `json:"skill_info"`
	GeneNames         map[string]string             `json:"gene_names"`
	GeneDesc          map[string]nativePetGeneInfo  `json:"gene_desc"`
	FeatureNames      map[string]nativePetName      `json:"feature_names"`
	BuildNames        map[string]string             `json:"build_names"`
	CatchItemNames    map[string]string             `json:"catch_item_names"`
	HeroNames         map[string]nativePetHero      `json:"hero_names"`
	ComprehensionRank map[string]string             `json:"comprehension_rank_names"`
	TalentGradeNames  map[string]nativePetGradeName `json:"talent_grade_names"`
}

type nativePetBox struct {
	Index int    `json:"index"`
	Name  string `json:"name"`
	Count int    `json:"count"`
	Limit int    `json:"limit"`
}

type nativePet struct {
	GUID       string  `json:"guid"`
	PetID      int     `json:"pet_id"`
	Name       string  `json:"name"`
	Lv         int     `json:"lv"`
	Rank       int     `json:"rank"`
	Grade      float64 `json:"grade"`
	GradeRank  int     `json:"grade_rank"`
	BoxIndex   int     `json:"box_index"`
	BoxName    string  `json:"box_name"`
	BoxSlot    int     `json:"box_slot"`
	FavorLV    int     `json:"favor_lv"`
	FavorVal   float64 `json:"favor_val"`
	Speed      float64 `json:"speed"`
	MountSpeed float64 `json:"mount_speed"`
	IsLock     bool    `json:"is_lock"`
	IsFlash    bool    `json:"is_flash"`
	IsColor    bool    `json:"is_color"`
	IsSpecial  bool    `json:"is_special"`
	Color      int     `json:"color"`
	Special    int     `json:"special"`

	MutationTimes int     `json:"mutation_times"`
	MutationInfo  any     `json:"mutation_info"`
	WorkBuildID   int64   `json:"work_build_id"`
	WorkBuildGUID int64   `json:"work_build_guid"`
	WorkBlockID   int64   `json:"work_block_id"`
	ShowBuildGUID int64   `json:"show_build_guid"`
	MountRoulette int     `json:"mount_roulette_pos"`
	InHomeHub     bool    `json:"in_home_hub"`
	RanchRole     string  `json:"ranch_role"`
	RanchBlockID  int     `json:"ranch_block_id"`
	RanchSlot     int     `json:"ranch_slot"`
	FeatureID     int     `json:"feature_id"`
	PetTalentID   int     `json:"pet_talent_id"`
	HeroID        any     `json:"hero_id"`
	CatchItem     int64   `json:"catch_item"`
	CatchLV       int     `json:"catch_lv"`
	TalentIDs     []int64 `json:"talent_ids"`

	Labor         []nativePetLabor `json:"labor_info"`
	Comprehension []nativePetSix   `json:"comprehension"`
	Genes         []nativePetGene  `json:"genes"`
	Skill         []nativePetSkill `json:"skills"`

	Panel map[string]float64 `json:"panel_attrs"`
}

type nativePetLabor struct {
	LaborID      int     `json:"laborId"`
	LaborGrade   int     `json:"laborGrade"`
	SatietyVal   float64 `json:"satiety_val"`
	SatietyValue float64 `json:"satietyVal"`
}

type nativePetSix struct {
	AttrID    int     `json:"attr_id"`
	EnumID    int     `json:"enumId"`
	EnumTplID int     `json:"enumTplId"`
	Level     int     `json:"level"`
	InitLevel int     `json:"init_level"`
	Value     float64 `json:"value"`
	Panel     float64 `json:"comprehensionValue"`
	FeedFruit bool    `json:"feed_fruit"`
}

type nativePetGene struct {
	GeneID int `json:"gene_id"`
	GeneLV int `json:"gene_lv"`
	Pos    int `json:"pos"`
}

type nativePetSkill struct {
	SkillID int `json:"skill_id"`
	SkillLV int `json:"skill_lv"`
	Slot    int `json:"skill_slot"`
}

type nativePetTalent struct {
	Name  string `json:"name"`
	Level int    `json:"level"`
	Desc  string `json:"desc"`
}

type nativePetSkillInfo struct {
	Name    string `json:"name"`
	Element []int  `json:"element"`
}

type nativePetGeneInfo struct {
	Rarity int    `json:"rarity"`
	Score  int    `json:"score"`
	Desc   string `json:"desc"`
}

type nativePetName struct {
	Name string `json:"name"`
}

type nativePetHero struct {
	Name string `json:"name"`
}

type nativePetGradeName struct {
	Name  string `json:"name"`
	Range []int  `json:"range"`
}

type nativePetCatalog struct {
	PetID             int  `json:"pet_id"`
	ObtainCount       int  `json:"obtain_count"`
	StarSoulDone      bool `json:"star_soul_done"`
	StarSoulRemaining int  `json:"star_soul_remaining"`
	Status            int  `json:"status"`
}

type nativeSpeciesCount struct {
	PetID int    `json:"pet_id"`
	Name  string `json:"name"`
	Count int    `json:"count"`
}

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

func loadNativeJSON(path string, out any) error {
	raw, err := assets.ReadFile(path)
	if err != nil {
		return err
	}
	return json.Unmarshal(raw, out)
}

func loadNativeInventory(path string) (*nativeInventory, error) {
	path = strings.TrimSpace(strings.Trim(path, `"`))
	if path == "" {
		return nil, fmt.Errorf("未连接库存数据文件")
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("读取库存文件失败: %w", err)
	}
	return parseNativeInventoryRaw(raw)
}

// parseNativeInventoryRaw 解析库存 JSON；既接受 {"inventory":{...}} 外层包装，
// 也接受插件直接返回的库存对象。
func parseNativeInventoryRaw(raw []byte) (*nativeInventory, error) {
	var wrapper struct {
		Inventory json.RawMessage `json:"inventory"`
	}
	if err := json.Unmarshal(raw, &wrapper); err != nil {
		return nil, fmt.Errorf("库存 JSON 无效: %w", err)
	}
	body := raw
	if len(wrapper.Inventory) > 0 && string(wrapper.Inventory) != "null" {
		body = wrapper.Inventory
	}
	var inv nativeInventory
	if err := json.Unmarshal(body, &inv); err != nil {
		return nil, fmt.Errorf("库存 JSON 结构无效: %w", err)
	}
	if inv.ItemDetails == nil {
		inv.ItemDetails = map[string]nativeItemDetail{}
	}
	return &inv, nil
}

func loadNativeCrafting() (*nativeCrafting, error) {
	var out nativeCrafting
	if err := loadNativeJSON("data/crafting.json", &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func loadNativeCatalog() (*nativeCatalog, error) {
	var out nativeCatalog
	if err := loadNativeJSON("data/catalog.json", &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func parseNativePetsRaw(raw []byte) (*nativePetExport, error) {
	var wrapper struct {
		PetsExport json.RawMessage `json:"pets_export"`
	}
	if err := json.Unmarshal(raw, &wrapper); err != nil {
		return nil, fmt.Errorf("奇波 JSON 无效: %w", err)
	}
	body := raw
	if len(wrapper.PetsExport) > 0 && string(wrapper.PetsExport) != "null" {
		body = wrapper.PetsExport
	}
	var out nativePetExport
	if err := json.Unmarshal(body, &out); err != nil {
		return nil, fmt.Errorf("奇波 JSON 结构无效: %w", err)
	}
	return &out, nil
}

func loadNativePets(path string) (*nativePetExport, error) {
	path = strings.TrimSpace(strings.Trim(path, `"`))
	if path == "" {
		return nil, fmt.Errorf("未连接奇波数据文件")
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("读取奇波文件失败: %w", err)
	}
	out, err := parseNativePetsRaw(raw)
	if err != nil {
		return nil, err
	}
	if info, statErr := os.Stat(path); statErr == nil {
		savePetCacheAsync(path, info.ModTime().UnixMilli(), info.Size(), raw)
	}
	return out, nil
}

// loadNativePetsWithCache 在源文件不可用时回退上次缓存的奇波快照，对齐 main 的 LoadCache 兜底。
func loadNativePetsWithCache(path string) (*nativePetExport, error) {
	out, err := loadNativePets(path)
	if err == nil {
		return out, nil
	}
	if cached, cacheErr := (PetLibrary{}).LoadCache(); cacheErr == nil && len(cached.Data) > 0 {
		if parsed, parseErr := parseNativePetsRaw(cached.Data); parseErr == nil {
			return parsed, nil
		}
	}
	return nil, err
}

func loadNativeHomestead() (*nativeHomestead, error) {
	var out nativeHomestead
	if err := loadNativeJSON("data/homestead_data.json", &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func loadNativeRecommendations() (*nativeRecommendations, error) {
	var out nativeRecommendations
	if err := loadNativeJSON("data/recommendations.json", &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func loadNativeEvolutions() (*nativeEvolutions, error) {
	var out nativeEvolutions
	if err := loadNativeJSON("data/evolutions.json", &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func loadNativeCapturePoints() (map[string]nativeCaptureGroups, error) {
	out := map[string]nativeCaptureGroups{}
	if err := loadNativeJSON("data/capture-points.json", &out); err != nil {
		return nil, err
	}
	return out, nil
}

func loadNativeMapLandmarks() (map[string]nativeMapLandmarkSet, error) {
	out := map[string]nativeMapLandmarkSet{}
	if err := loadNativeJSON("data/map-landmarks.json", &out); err != nil {
		return nil, err
	}
	return out, nil
}

func loadNativeFlisData() (*nativeFlisData, error) {
	var out nativeFlisData
	if err := loadNativeJSON("data/bwiki-flis.json", &out); err != nil {
		return nil, err
	}
	return &out, nil
}

const flisCaptureMapID = "tc-101000"

// mergeFlisCaptureGroups 用弗利斯数据替换同 ID 下旧的弗利斯分组，保留其他地图分组。
func mergeFlisCaptureGroups(base, extra nativeCaptureGroups, flisMapID string) nativeCaptureGroups {
	merged := make(nativeCaptureGroups, 0, len(base)+len(extra))
	for _, group := range base {
		if group.MapID != flisMapID {
			merged = append(merged, group)
		}
	}
	return append(merged, extra...)
}

func landmarkBaseName(name string) string {
	name = strings.TrimSuffix(name, "·星脉节点")
	name = strings.TrimSuffix(name, "·简易节点")
	return name
}

func mergeFlisLandmarks(wikiLandmarks, gameLandmarks []nativeMapLandmark) []nativeMapLandmark {
	nav := make([]nativeMapLandmark, 0, len(gameLandmarks))
	ids := map[string]bool{}
	named := map[string]bool{}
	for _, p := range gameLandmarks {
		if p.Landmark == "teleport" || p.Icon != "" {
			nav = append(nav, p)
			ids[p.ID] = true
			if p.Type != "传送点" {
				named[p.Landmark+"/"+landmarkBaseName(p.Type)] = true
			}
		}
	}
	for _, p := range wikiLandmarks {
		if ids[p.ID] || named[p.Landmark+"/"+landmarkBaseName(p.Type)] {
			continue
		}
		nav = append(nav, p)
	}
	return nav
}

func loadNativeHomesteadGuides() (*nativeHomesteadGuides, error) {
	var out nativeHomesteadGuides
	if err := loadNativeJSON("data/homestead-guides.json", &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func loadNativeOutputRates() (*nativeOutputRates, error) {
	var out nativeOutputRates
	if err := loadNativeJSON("data/labor-output-rates.json", &out); err != nil {
		return nil, err
	}
	return &out, nil
}
