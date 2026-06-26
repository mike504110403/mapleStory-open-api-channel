package maple

import (
	"context"

	"github.com/mike/maplestory-tg-bot/internal/maple/model"
)

func (c *Client) GetUnion(ctx context.Context, ocid string) (*model.Union, error) {
	var r model.Union
	return &r, c.get(ctx, "/user/union", map[string]string{"ocid": ocid}, &r)
}

func (c *Client) GetUnionRaider(ctx context.Context, ocid string) (*model.UnionRaider, error) {
	var r model.UnionRaider
	return &r, c.get(ctx, "/user/union-raider", map[string]string{"ocid": ocid}, &r)
}

func (c *Client) GetUnionArtifact(ctx context.Context, ocid string) (*model.UnionArtifact, error) {
	var r model.UnionArtifact
	return &r, c.get(ctx, "/user/union-artifact", map[string]string{"ocid": ocid}, &r)
}

func (c *Client) GetUnionChampion(ctx context.Context, ocid string) (*model.UnionChampion, error) {
	var r model.UnionChampion
	return &r, c.get(ctx, "/user/union-champion", map[string]string{"ocid": ocid}, &r)
}
