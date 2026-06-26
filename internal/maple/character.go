package maple

import (
	"context"

	"github.com/mike/maplestory-tg-bot/internal/maple/model"
)

func (c *Client) GetOCID(ctx context.Context, characterName string) (*model.CharacterID, error) {
	var r model.CharacterID
	return &r, c.get(ctx, "/id", map[string]string{"character_name": characterName}, &r)
}

func (c *Client) GetCharacterBasic(ctx context.Context, ocid string) (*model.CharacterBasic, error) {
	var r model.CharacterBasic
	return &r, c.get(ctx, "/character/basic", map[string]string{"ocid": ocid}, &r)
}

func (c *Client) GetCharacterPopularity(ctx context.Context, ocid string) (*model.CharacterPopularity, error) {
	var r model.CharacterPopularity
	return &r, c.get(ctx, "/character/popularity", map[string]string{"ocid": ocid}, &r)
}

func (c *Client) GetCharacterStat(ctx context.Context, ocid string) (*model.CharacterStat, error) {
	var r model.CharacterStat
	return &r, c.get(ctx, "/character/stat", map[string]string{"ocid": ocid}, &r)
}

func (c *Client) GetCharacterHyperStat(ctx context.Context, ocid string) (*model.CharacterHyperStat, error) {
	var r model.CharacterHyperStat
	return &r, c.get(ctx, "/character/hyper-stat", map[string]string{"ocid": ocid}, &r)
}

func (c *Client) GetCharacterPropensity(ctx context.Context, ocid string) (*model.CharacterPropensity, error) {
	var r model.CharacterPropensity
	return &r, c.get(ctx, "/character/propensity", map[string]string{"ocid": ocid}, &r)
}

func (c *Client) GetCharacterAbility(ctx context.Context, ocid string) (*model.CharacterAbility, error) {
	var r model.CharacterAbility
	return &r, c.get(ctx, "/character/ability", map[string]string{"ocid": ocid}, &r)
}

func (c *Client) GetCharacterItemEquipment(ctx context.Context, ocid string) (*model.CharacterItemEquipment, error) {
	var r model.CharacterItemEquipment
	return &r, c.get(ctx, "/character/item-equipment", map[string]string{"ocid": ocid}, &r)
}

func (c *Client) GetCharacterCashItemEquipment(ctx context.Context, ocid string) (*model.CharacterCashItemEquipment, error) {
	var r model.CharacterCashItemEquipment
	return &r, c.get(ctx, "/character/cashitem-equipment", map[string]string{"ocid": ocid}, &r)
}

func (c *Client) GetCharacterSymbolEquipment(ctx context.Context, ocid string) (*model.CharacterSymbolEquipment, error) {
	var r model.CharacterSymbolEquipment
	return &r, c.get(ctx, "/character/symbol-equipment", map[string]string{"ocid": ocid}, &r)
}

func (c *Client) GetCharacterSetEffect(ctx context.Context, ocid string) (*model.CharacterSetEffect, error) {
	var r model.CharacterSetEffect
	return &r, c.get(ctx, "/character/set-effect", map[string]string{"ocid": ocid}, &r)
}

func (c *Client) GetCharacterBeautyEquipment(ctx context.Context, ocid string) (*model.CharacterBeautyEquipment, error) {
	var r model.CharacterBeautyEquipment
	return &r, c.get(ctx, "/character/beauty-equipment", map[string]string{"ocid": ocid}, &r)
}

func (c *Client) GetCharacterLinkSkill(ctx context.Context, ocid string) (*model.CharacterLinkSkill, error) {
	var r model.CharacterLinkSkill
	return &r, c.get(ctx, "/character/link-skill", map[string]string{"ocid": ocid}, &r)
}

func (c *Client) GetCharacterVMatrix(ctx context.Context, ocid string) (*model.CharacterVMatrix, error) {
	var r model.CharacterVMatrix
	return &r, c.get(ctx, "/character/vmatrix", map[string]string{"ocid": ocid}, &r)
}

func (c *Client) GetCharacterHexaMatrix(ctx context.Context, ocid string) (*model.CharacterHexaMatrix, error) {
	var r model.CharacterHexaMatrix
	return &r, c.get(ctx, "/character/hexamatrix", map[string]string{"ocid": ocid}, &r)
}

func (c *Client) GetCharacterHexaMatrixStat(ctx context.Context, ocid string) (*model.CharacterHexaMatrixStat, error) {
	var r model.CharacterHexaMatrixStat
	return &r, c.get(ctx, "/character/hexamatrix-stat", map[string]string{"ocid": ocid}, &r)
}

func (c *Client) GetCharacterDojang(ctx context.Context, ocid string) (*model.CharacterDojang, error) {
	var r model.CharacterDojang
	return &r, c.get(ctx, "/character/dojang", map[string]string{"ocid": ocid}, &r)
}
