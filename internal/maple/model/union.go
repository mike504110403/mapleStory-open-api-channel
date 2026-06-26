package model

// Union 聯盟基本資訊
type Union struct {
	Date                string `json:"date"`
	UnionLevel          int    `json:"union_level"`
	UnionGrade          string `json:"union_grade"`
	UnionArtifactLevel  int    `json:"union_artifact_level"`
	UnionArtifactExp    int    `json:"union_artifact_exp"`
	UnionArtifactPoint  int    `json:"union_artifact_point"`
}

// UnionRaider 聯盟突擊隊資訊
type UnionRaider struct {
	Date              string           `json:"date"`
	UnionRaiderStat   []string         `json:"union_raider_stat"`
	UnionOccupiedStat []string         `json:"union_occupied_stat"`
	UnionInnerStat    []UnionInnerStat `json:"union_inner_stat"`
	UnionBlock        []UnionBlock     `json:"union_block"`
	UnionBlockCount   int              `json:"union_block_count"`
	UsePresetNo       int              `json:"use_preset_no"`
}

type UnionInnerStat struct {
	StatFieldID     string `json:"stat_field_id"`
	StatFieldEffect string `json:"stat_field_effect"`
}

type UnionBlock struct {
	BlockType           string           `json:"block_type"`
	BlockClass          string           `json:"block_class"`
	BlockLevel          string           `json:"block_level"`
	BlockControlPoint   UnionBlockPoint  `json:"block_control_point"`
	BlockPosition       []UnionBlockPoint `json:"block_position"`
}

type UnionBlockPoint struct {
	X int `json:"x"`
	Y int `json:"y"`
}

// UnionArtifact 聯盟神器資訊
type UnionArtifact struct {
	Date                    string                 `json:"date"`
	UnionArtifactEffect     []UnionArtifactEffect  `json:"union_artifact_effect"`
	UnionArtifactCrystal    []UnionArtifactCrystal `json:"union_artifact_crystal"`
	UnionArtifactRemainAP   *int                   `json:"union_artifact_remain_ap"`
}

type UnionArtifactEffect struct {
	Name  string `json:"name"`
	Level int    `json:"level"`
}

type UnionArtifactCrystal struct {
	Name              string `json:"name"`
	ValidityFlag      string `json:"validity_flag"`
	DateExpire        string `json:"date_expire"`
	Level             int    `json:"level"`
	CrystalOptionName1 string `json:"crystal_option_name_1"`
	CrystalOptionName2 string `json:"crystal_option_name_2"`
	CrystalOptionName3 string `json:"crystal_option_name_3"`
}

// UnionChampion 聯盟冠軍資訊
type UnionChampion struct {
	Date                  string               `json:"date"`
	UnionChampion         []UnionChampionInfo  `json:"union_champion"`
	ChampionBadgeTotalInfo []UnionBadgeInfo    `json:"champion_badge_total_info"`
}

type UnionChampionInfo struct {
	ChampionName       string           `json:"champion_name"`
	ChampionSlot       int              `json:"champion_slot"`
	ChampionGrade      string           `json:"champion_grade"`
	ChampionClass      string           `json:"champion_class"`
	ChampionBadgeInfo  []UnionBadgeInfo `json:"champion_badge_info"`
}

type UnionBadgeInfo struct {
	Stat string `json:"stat"`
}
