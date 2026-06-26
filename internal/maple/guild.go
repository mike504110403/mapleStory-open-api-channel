package maple

import (
	"context"

	"github.com/mike/maplestory-tg-bot/internal/maple/model"
)

// GetGuildID 依公會名稱與世界取得 oguild_id
func (c *Client) GetGuildID(ctx context.Context, guildName, worldName string) (*model.GuildID, error) {
	var result model.GuildID
	err := c.get(ctx, "/guild/id", map[string]string{
		"guild_name": guildName,
		"world_name": worldName,
	}, &result)
	if err != nil {
		return nil, err
	}
	return &result, nil
}

// GetGuildBasic 取得公會基本資訊
func (c *Client) GetGuildBasic(ctx context.Context, oguildID string) (*model.GuildBasic, error) {
	var result model.GuildBasic
	err := c.get(ctx, "/guild/basic", map[string]string{
		"oguild_id": oguildID,
	}, &result)
	if err != nil {
		return nil, err
	}
	return &result, nil
}
