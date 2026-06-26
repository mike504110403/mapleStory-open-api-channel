package handler

import (
	"context"
	"fmt"
	"strings"

	"github.com/mike/maplestory-tg-bot/internal/maple"
	"github.com/mike/maplestory-tg-bot/internal/session"
	tele "gopkg.in/telebot.v3"
)

type guildHandler struct {
	maple   *maple.Client
	session *session.Manager
}

// start 使用者點選「公會查詢」按鈕
func (h *guildHandler) start(c tele.Context) error {
	h.session.SetState(c.Sender().ID, session.StateAwaitGuildName)
	return c.Send("⚔️ <b>公會查詢</b>\n\n請輸入公會名稱：", tele.ModeHTML)
}

// receiveGuildName Step 1：收到公會名稱，詢問世界
func (h *guildHandler) receiveGuildName(c tele.Context) error {
	guildName := strings.TrimSpace(c.Text())
	userID := c.Sender().ID

	h.session.SetTemp(userID, "guild_name", guildName)
	h.session.SetState(userID, session.StateAwaitGuildWorld)

	worldMenu := &tele.ReplyMarkup{ResizeKeyboard: true, OneTimeKeyboard: true}
	worldMenu.Reply(
		worldMenu.Row(
			worldMenu.Text("楓葉"),
			worldMenu.Text("鑄劍"),
			worldMenu.Text("翠翎"),
		),
		worldMenu.Row(
			worldMenu.Text("銀冕"),
			worldMenu.Text("諾瓦"),
			worldMenu.Text("阿卡迪亞"),
		),
		worldMenu.Row(worldMenu.Text("❌ 取消")),
	)
	return c.Send("請選擇或輸入世界名稱：", worldMenu)
}

// receiveGuildWorld Step 2：收到世界名稱，查詢公會
func (h *guildHandler) receiveGuildWorld(c tele.Context) error {
	worldName := strings.TrimSpace(c.Text())
	userID := c.Sender().ID

	if worldName == "❌ 取消" {
		h.session.Reset(userID)
		return c.Send("已取消。", mainKeyboard)
	}

	guildName := h.session.GetTemp(userID, "guild_name")
	h.session.Reset(userID)

	_ = c.Send("🔍 查詢中，請稍候...")
	ctx := context.Background()

	guildID, err := h.maple.GetGuildID(ctx, guildName, worldName)
	if err != nil {
		return c.Send(fmt.Sprintf("❌ 找不到「%s」伺服器中的「%s」公會，請確認名稱是否正確。", worldName, guildName), mainKeyboard)
	}

	guild, err := h.maple.GetGuildBasic(ctx, guildID.OGuildID)
	if err != nil {
		return c.Send("❌ 查詢公會資訊失敗，請稍後再試。", mainKeyboard)
	}

	var sb strings.Builder
	sb.WriteString(fmt.Sprintf(
		"⚔️ <b>%s</b>　<i>%s</i>\n\n"+
			"　• 公會等級：<b>%d</b>\n"+
			"　• 公會聲望：<b>%d</b>\n"+
			"　• 公會大師：<b>%s</b>\n"+
			"　• 成員人數：<b>%d 人</b>",
		guild.GuildName, guild.WorldName,
		guild.GuildLevel,
		guild.GuildFame,
		guild.GuildMasterName,
		guild.GuildMemberCount,
	))

	// 成員列表（前 20）
	if len(guild.GuildMember) > 0 {
		limit := len(guild.GuildMember)
		if limit > 20 {
			limit = 20
		}
		sb.WriteString("\n\n👥 <b>成員列表</b>")
		for i, member := range guild.GuildMember[:limit] {
			sb.WriteString(fmt.Sprintf("\n　%d. %s", i+1, member))
		}
		if len(guild.GuildMember) > 20 {
			sb.WriteString(fmt.Sprintf("\n　<i>（共 %d 名成員）</i>", len(guild.GuildMember)))
		}
	}

	// 公會技能（已學）
	if len(guild.GuildSkill) > 0 {
		sb.WriteString("\n\n📖 <b>公會技能</b>")
		for _, sk := range guild.GuildSkill {
			if sk.SkillLevel > 0 {
				sb.WriteString(fmt.Sprintf("\n　• <b>%s</b>　Lv.%d", sk.SkillName, sk.SkillLevel))
				if sk.SkillEffect != "" {
					sb.WriteString(fmt.Sprintf("\n　　<i>%s</i>", sk.SkillEffect))
				}
			}
		}
	}

	// 貴族技能（已學）
	if len(guild.GuildNoblesse) > 0 {
		sb.WriteString("\n\n👑 <b>貴族技能</b>")
		for _, sk := range guild.GuildNoblesse {
			if sk.SkillLevel > 0 {
				sb.WriteString(fmt.Sprintf("\n　• <b>%s</b>　Lv.%d", sk.SkillName, sk.SkillLevel))
				if sk.SkillEffect != "" {
					sb.WriteString(fmt.Sprintf("\n　　<i>%s</i>", sk.SkillEffect))
				}
			}
		}
	}

	return c.Send(sb.String(), mainKeyboard, tele.ModeHTML)
}
