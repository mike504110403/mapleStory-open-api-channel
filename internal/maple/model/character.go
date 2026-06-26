package model

// ── 辨識器 ──────────────────────────────────────────────────────────────────

// CharacterID OCID 查詢回應
type CharacterID struct {
	OCID string `json:"ocid"`
}

// ── 基本 ─────────────────────────────────────────────────────────────────────

// CharacterBasic 角色基本資訊
type CharacterBasic struct {
	Date                 string `json:"date"`
	CharacterName        string `json:"character_name"`
	WorldName            string `json:"world_name"`
	CharacterGender      string `json:"character_gender"`
	CharacterClass       string `json:"character_class"`
	CharacterClassLevel  string `json:"character_class_level"`
	CharacterLevel       int64  `json:"character_level"`
	CharacterExp         int64  `json:"character_exp"`
	CharacterExpRate     string `json:"character_exp_rate"`
	CharacterGuildName   string `json:"character_guild_name"`
	CharacterImage       string `json:"character_image"`
	CharacterDateCreate  string `json:"character_date_create"`
	AccessFlag           string `json:"access_flag"`
	LiberationQuestClear string `json:"liberation_quest_clear"`
}

// CharacterPopularity 角色名聲資訊
type CharacterPopularity struct {
	Date       string `json:"date"`
	Popularity int64  `json:"popularity"`
}

// ── 能力值 ───────────────────────────────────────────────────────────────────

// CharacterStat 角色綜合能力值
type CharacterStat struct {
	Date           string      `json:"date"`
	CharacterClass string      `json:"character_class"`
	FinalStat      []StatEntry `json:"final_stat"`
	RemainAP       int         `json:"remain_ap"`
}

type StatEntry struct {
	StatName  string `json:"stat_name"`
	StatValue string `json:"stat_value"`
}

// CharacterHyperStat 極限屬性資訊
type CharacterHyperStat struct {
	Date                          string              `json:"date"`
	CharacterClass                string              `json:"character_class"`
	UsePresetNo                   string              `json:"use_preset_no"`
	UseAvailableHyperStat         int                 `json:"use_available_hyper_stat"`
	HyperStatPreset1              []HyperStatEntry    `json:"hyper_stat_preset_1"`
	HyperStatPreset1RemainPoint   int                 `json:"hyper_stat_preset_1_remain_point"`
	HyperStatPreset2              []HyperStatEntry    `json:"hyper_stat_preset_2"`
	HyperStatPreset2RemainPoint   int                 `json:"hyper_stat_preset_2_remain_point"`
	HyperStatPreset3              []HyperStatEntry    `json:"hyper_stat_preset_3"`
	HyperStatPreset3RemainPoint   int                 `json:"hyper_stat_preset_3_remain_point"`
}

type HyperStatEntry struct {
	StatType     string `json:"stat_type"`
	StatPoint    *int64 `json:"stat_point"`
	StatLevel    int64  `json:"stat_level"`
	StatIncrease string `json:"stat_increase"`
}

// CharacterPropensity 性向資訊
type CharacterPropensity struct {
	Date              string `json:"date"`
	CharismaLevel     int    `json:"charisma_level"`
	SensibilityLevel  int    `json:"sensibility_level"`
	InsightLevel      int    `json:"insight_level"`
	WillingnessLevel  int    `json:"willingness_level"`
	HandicraftLevel   int    `json:"handicraft_level"`
	CharmLevel        int    `json:"charm_level"`
}

// CharacterAbility 內在能力
type CharacterAbility struct {
	Date           string          `json:"date"`
	AbilityGrade   string          `json:"ability_grade"`
	AbilityInfo    []AbilityEntry  `json:"ability_info"`
	RemainFame     int64           `json:"remain_fame"`
	PresetNo       *int            `json:"preset_no"`
	AbilityPreset1 *AbilityPreset  `json:"ability_preset_1"`
	AbilityPreset2 *AbilityPreset  `json:"ability_preset_2"`
	AbilityPreset3 *AbilityPreset  `json:"ability_preset_3"`
}

type AbilityEntry struct {
	AbilityNo    string `json:"ability_no"`
	AbilityGrade string `json:"ability_grade"`
	AbilityValue string `json:"ability_value"`
}

type AbilityPreset struct {
	AbilityPresetGrade string         `json:"ability_preset_grade"`
	AbilityInfo        []AbilityEntry `json:"ability_info"`
}

// ── 裝備 ─────────────────────────────────────────────────────────────────────

// CharacterItemEquipment 已裝備道具（不含現金道具）
type CharacterItemEquipment struct {
	Date                  string      `json:"date"`
	CharacterGender       string      `json:"character_gender"`
	CharacterClass        string      `json:"character_class"`
	PresetNo              *int        `json:"preset_no"`
	ItemEquipment         []ItemSlot  `json:"item_equipment"`
	ItemEquipmentPreset1  []ItemSlot  `json:"item_equipment_preset_1"`
	ItemEquipmentPreset2  []ItemSlot  `json:"item_equipment_preset_2"`
	ItemEquipmentPreset3  []ItemSlot  `json:"item_equipment_preset_3"`
	Title                 *ItemTitle  `json:"title"`
	MedalShape            *MedalShape `json:"medal_shape"`
	DragonEquipment       []ItemSlot  `json:"dragon_equipment"`
	MechanicEquipment     []ItemSlot  `json:"mechanic_equipment"`
}

type ItemSlot struct {
	ItemEquipmentPart   string     `json:"item_equipment_part"`
	ItemEquipmentSlot   string     `json:"item_equipment_slot"`
	ItemName            string     `json:"item_name"`
	ItemIcon            string     `json:"item_icon"`
	ItemDescription     string     `json:"item_description"`
	ItemShapeName       string     `json:"item_shape_name"`
	ItemShapeIcon       string     `json:"item_shape_icon"`
	ItemGender          string     `json:"item_gender"`
	ItemTotalOption     ItemOption `json:"item_total_option"`
	ItemBaseOption      ItemOption `json:"item_base_option"`
	ItemAddOption       ItemOption `json:"item_add_option"`
	ItemExceptionalOption ItemOption `json:"item_exceptional_option"`
	ItemEtcOption       ItemOption `json:"item_etc_option"`
	ItemStarforceOption ItemOption `json:"item_starforce_option"`
	// 潛在能力
	PotentialOptionFlag             *string `json:"potential_option_flag"`
	AdditionalPotentialOptionFlag   *string `json:"additional_potential_option_flag"`
	PotentialOptionGrade            *string `json:"potential_option_grade"`
	AdditionalPotentialOptionGrade  *string `json:"additional_potential_option_grade"`
	PotentialOption1                *string `json:"potential_option_1"`
	PotentialOption2                *string `json:"potential_option_2"`
	PotentialOption3                *string `json:"potential_option_3"`
	AdditionalPotentialOption1      *string `json:"additional_potential_option_1"`
	AdditionalPotentialOption2      *string `json:"additional_potential_option_2"`
	AdditionalPotentialOption3      *string `json:"additional_potential_option_3"`
	// 強化 / 特殊欄位
	EquipmentLevelIncrease int64  `json:"equipment_level_increase"`
	// Starforce 在 API 回傳為字串，例如 "17"
	Starforce              string `json:"starforce"`
	StarforceScrollFlag    string `json:"starforce_scroll_flag"`
	SoulName               *string `json:"soul_name"`
	SoulOption             *string `json:"soul_option"`
	ScrollUpgrade          string `json:"scroll_upgrade"`
	ScrollResilienceCount  string `json:"scroll_resilience_count"`
	ScrollUpgradeableCount string `json:"scroll_upgradeable_count"`
	CuttableCount          string `json:"cuttable_count"`
	GoldenHammerFlag       string `json:"golden_hammer_flag"`
	SpecialRingLevel       int64  `json:"special_ring_level"`
	GrowthExp              int64  `json:"growth_exp"`
	GrowthLevel            int64  `json:"growth_level"`
	DateExpire             *string `json:"date_expire"`
	FreestyleFlag          *string `json:"freestyle_flag"`
}

type ItemOption struct {
	STR                   string `json:"str"`
	DEX                   string `json:"dex"`
	INT                   string `json:"int"`
	LUK                   string `json:"luk"`
	MaxHP                 string `json:"max_hp"`
	MaxMP                 string `json:"max_mp"`
	MaxHPRate             string `json:"max_hp_rate"`
	MaxMPRate             string `json:"max_mp_rate"`
	AttackPower           string `json:"attack_power"`
	MagicPower            string `json:"magic_power"`
	Armor                 string `json:"armor"`
	Speed                 string `json:"speed"`
	Jump                  string `json:"jump"`
	BossDamage            string `json:"boss_damage"`
	IgnoreMonsterArmor    string `json:"ignore_monster_armor"`
	AllStat               string `json:"all_stat"`
	Damage                string `json:"damage"`
	EquipmentLevelDecrease int64 `json:"equipment_level_decrease"`
}

type ItemTitle struct {
	TitleName            string  `json:"title_name"`
	TitleIcon            string  `json:"title_icon"`
	TitleDescription     string  `json:"title_description"`
	DateExpire           *string `json:"date_expire"`
	DateOptionExpire     *string `json:"date_option_expire"`
	TitleShapeName       *string `json:"title_shape_name"`
	TitleShapeIcon       *string `json:"title_shape_icon"`
	TitleShapeDescription *string `json:"title_shape_description"`
}

type MedalShape struct {
	MedalShapeName               string `json:"medal_shape_name"`
	MedalShapeIcon               string `json:"medal_shape_icon"`
	MedalShapeDescription        string `json:"medal_shape_description"`
	MedalShapeChangedName        string `json:"medal_shape_changed_name"`
	MedalShapeChangedIcon        string `json:"medal_shape_changed_icon"`
	MedalShapeChangedDescription string `json:"medal_shape_changed_description"`
}

// CharacterCashItemEquipment 已裝備現金道具
type CharacterCashItemEquipment struct {
	Date                              string         `json:"date"`
	CharacterGender                   string         `json:"character_gender"`
	CharacterClass                    string         `json:"character_class"`
	CharacterLookMode                 string         `json:"character_look_mode"`
	PresetNo                          *int           `json:"preset_no"`
	// 目前裝備的現金道具（base 為非 preset 槽位）
	CashItemEquipmentBase             []CashItemSlot `json:"cash_item_equipment_base"`
	CashItemEquipmentPreset1          []CashItemSlot `json:"cash_item_equipment_preset_1"`
	CashItemEquipmentPreset2          []CashItemSlot `json:"cash_item_equipment_preset_2"`
	CashItemEquipmentPreset3          []CashItemSlot `json:"cash_item_equipment_preset_3"`
	AdditionalCashItemEquipmentBase   []CashItemSlot `json:"additional_cash_item_equipment_base"`
}

type CashItemSlot struct {
	CashItemEquipmentPart string          `json:"cash_item_equipment_part"`
	CashItemEquipmentSlot string          `json:"cash_item_equipment_slot"`
	CashItemName          string          `json:"cash_item_name"`
	CashItemIcon          string          `json:"cash_item_icon"`
	CashItemDescription   string          `json:"cash_item_description"`
	CashItemOption        []CashItemOption `json:"cash_item_option"`
	DateExpire            string          `json:"date_expire"`
	DateOptionExpire      string          `json:"date_option_expire"`
	CashItemLabel         string          `json:"cash_item_label"`
	FreestyleFlag         string          `json:"freestyle_flag"`
}

type CashItemOption struct {
	OptionType  string `json:"option_type"`
	OptionValue string `json:"option_value"`
}

// CharacterSymbolEquipment 已裝備符文資訊
type CharacterSymbolEquipment struct {
	Date           string        `json:"date"`
	CharacterClass string        `json:"character_class"`
	Symbol         []SymbolEntry `json:"symbol"`
}

type SymbolEntry struct {
	SymbolName                string `json:"symbol_name"`
	SymbolIcon                string `json:"symbol_icon"`
	SymbolForce               string `json:"symbol_force"`
	SymbolLevel               int64  `json:"symbol_level"`
	SymbolStr                 string `json:"symbol_str"`
	SymbolDex                 string `json:"symbol_dex"`
	SymbolInt                 string `json:"symbol_int"`
	SymbolLuk                 string `json:"symbol_luk"`
	SymbolHp                  string `json:"symbol_hp"`
	SymbolDropRate            string `json:"symbol_drop_rate"`
	SymbolMesoRate            string `json:"symbol_meso_rate"`
	SymbolExpRate             string `json:"symbol_exp_rate"`
	SymbolGrowthCount         int64  `json:"symbol_growth_count"`
	SymbolRequireGrowthCount  int64  `json:"symbol_require_growth_count"`
}

// CharacterSetEffect 套裝效果
type CharacterSetEffect struct {
	Date      string      `json:"date"`
	SetEffect []SetEffect `json:"set_effect"`
}

type SetEffect struct {
	SetName       string          `json:"set_name"`
	TotalSetCount int64           `json:"total_set_count"`
	SetEffectInfo []SetEffectInfo `json:"set_effect_info"`
	SetOptionFull []SetEffectInfo `json:"set_option_full"`
}

type SetEffectInfo struct {
	SetCount  int    `json:"set_count"`
	SetOption string `json:"set_option"`
}

// CharacterBeautyEquipment 髮型、臉型與膚色資訊
type CharacterBeautyEquipment struct {
	Date              string      `json:"date"`
	CharacterGender   string      `json:"character_gender"`
	CharacterClass    string      `json:"character_class"`
	CharacterHair     *BeautyItem `json:"character_hair"`
	CharacterFace     *BeautyItem `json:"character_face"`
	CharacterSkinName string      `json:"character_skin_name"`
}

type BeautyItem struct {
	HairName string `json:"hair_name"`
	FaceName string `json:"face_name"`
	BaseColor string `json:"base_color"`
	MixColor  string `json:"mix_color"`
	MixRate   string `json:"mix_rate"`
}

// ── 技能 ─────────────────────────────────────────────────────────────────────

// CharacterLinkSkill 連結技能資訊
type CharacterLinkSkill struct {
	Date                         string          `json:"date"`
	CharacterClass               string          `json:"character_class"`
	CharacterLinkSkill           []LinkSkillInfo `json:"character_link_skill"`
	CharacterLinkSkillPreset1    []LinkSkillInfo `json:"character_link_skill_preset_1"`
	CharacterLinkSkillPreset2    []LinkSkillInfo `json:"character_link_skill_preset_2"`
	CharacterLinkSkillPreset3    []LinkSkillInfo `json:"character_link_skill_preset_3"`
	CharacterOwnedLinkSkill      *LinkSkillInfo  `json:"character_owned_link_skill"`
	CharacterOwnedLinkSkillPreset1 *LinkSkillInfo `json:"character_owned_link_skill_preset_1"`
	CharacterOwnedLinkSkillPreset2 *LinkSkillInfo `json:"character_owned_link_skill_preset_2"`
	CharacterOwnedLinkSkillPreset3 *LinkSkillInfo `json:"character_owned_link_skill_preset_3"`
}

type LinkSkillInfo struct {
	SkillName        string  `json:"skill_name"`
	SkillDescription string  `json:"skill_description"`
	SkillLevel       int64   `json:"skill_level"`
	SkillEffect      string  `json:"skill_effect"`
	SkillEffectNext  *string `json:"skill_effect_next"`
	SkillIcon        string  `json:"skill_icon"`
}

// CharacterVMatrix V矩陣資訊
type CharacterVMatrix struct {
	Date                                 string         `json:"date"`
	CharacterClass                       string         `json:"character_class"`
	CharacterVCoreEquipment              []VCoreEntry   `json:"character_v_core_equipment"`
	CharacterVMatrixRemainSlotUpgradePoint int           `json:"character_v_matrix_remain_slot_upgrade_point"`
}

type VCoreEntry struct {
	SlotID      string  `json:"slot_id"`
	SlotLevel   int64   `json:"slot_level"`
	VCoreName   string  `json:"v_core_name"`
	VCoreType   string  `json:"v_core_type"`
	VCoreLevel  int64   `json:"v_core_level"`
	// API 可能回傳 null，使用指標型別避免解析失敗
	VCoreSkill1 *string `json:"v_core_skill_1"`
	VCoreSkill2 *string `json:"v_core_skill_2"`
	VCoreSkill3 *string `json:"v_core_skill_3"`
}

// CharacterHexaMatrix HEXA矩陣資訊
type CharacterHexaMatrix struct {
	Date                     string          `json:"date"`
	CharacterHexaCoreEquipment []HexaCoreEntry `json:"character_hexa_core_equipment"`
}

type HexaCoreEntry struct {
	HexaCoreName  string              `json:"hexa_core_name"`
	HexaCoreLevel int64               `json:"hexa_core_level"`
	HexaCoreType  string              `json:"hexa_core_type"`
	LinkedSkill   []HexaLinkedSkill   `json:"linked_skill"`
}

type HexaLinkedSkill struct {
	HexaSkillID string `json:"hexa_skill_id"`
}

// CharacterHexaMatrixStat HEXA 能力值資訊
type CharacterHexaMatrixStat struct {
	Date                  string             `json:"date"`
	CharacterClass        string             `json:"character_class"`
	CharacterHexaStatCore []HexaStatCoreEntry `json:"character_hexa_stat_core"`
	CharacterHexaStatCore2 []HexaStatCoreEntry `json:"character_hexa_stat_core_2"`
	CharacterHexaStatCore3 []HexaStatCoreEntry `json:"character_hexa_stat_core_3"`
}

type HexaStatCoreEntry struct {
	SlotID        string `json:"slot_id"`
	MainStatName  string `json:"main_stat_name"`
	SubStatName1  string `json:"sub_stat_name_1"`
	SubStatName2  string `json:"sub_stat_name_2"`
	MainStatLevel int64  `json:"main_stat_level"`
	SubStatLevel1 int64  `json:"sub_stat_level_1"`
	SubStatLevel2 int64  `json:"sub_stat_level_2"`
	StatGrade     int64  `json:"stat_grade"`
}

// ── 武陵道場 ──────────────────────────────────────────────────────────────────

// CharacterDojang 武陵道場最高記錄
type CharacterDojang struct {
	Date             string `json:"date"`
	CharacterClass   string `json:"character_class"`
	WorldName        string `json:"world_name"`
	DojangBestFloor  int    `json:"dojang_best_floor"`
	DateDojangRecord string `json:"date_dojang_record"`
	DojangBestTime   int    `json:"dojang_best_time"`
}
