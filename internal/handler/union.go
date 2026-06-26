package handler

import (
	"context"
	"fmt"
	"strings"

	"github.com/mike/maplestory-tg-bot/internal/maple"
	"github.com/mike/maplestory-tg-bot/internal/maple/model"
	"github.com/mike/maplestory-tg-bot/internal/session"
	tele "gopkg.in/telebot.v3"
)

type unionHandler struct {
	maple   *maple.Client
	session *session.Manager
}

// unionMenuKeyboard 聯盟查詢 inline 選單
func unionMenuKeyboard() *tele.ReplyMarkup {
	m := &tele.ReplyMarkup{}
	m.Inline(
		m.Row(m.Data("🔷 聯盟基本", "union_basic"), m.Data("⚡ 突擊隊", "union_raider")),
		m.Row(m.Data("🏺 聯盟神器", "union_artifact"), m.Data("🏆 聯盟冠軍", "union_champion")),
		m.Row(m.Data("🔍 查詢其他角色", "union_search_new")),
	)
	return m
}

// unionBackBtn 返回聯盟選單的按鈕
func unionBackBtn() *tele.ReplyMarkup {
	m := &tele.ReplyMarkup{}
	m.Inline(m.Row(m.Data("⬅️ 返回聯盟選單", "union_menu_back")))
	return m
}

// unionMenuText 聯盟選單訊息
func unionMenuText(charName string, u *model.Union) string {
	return fmt.Sprintf(
		"🔷 <b>%s 聯盟資訊</b>\n"+
			"等級：<b>%d</b>　評級：<b>%s</b>\n"+
			"神器等級：<b>%d</b>　神器 AP：<b>%d</b>\n\n"+
			"請選擇查詢項目：",
		charName,
		u.UnionLevel, u.UnionGrade,
		u.UnionArtifactLevel, u.UnionArtifactPoint,
	)
}

// start 使用者點選「聯盟查詢」按鈕
func (h *unionHandler) start(c tele.Context) error {
	h.session.SetState(c.Sender().ID, session.StateAwaitUnionChar)
	return c.Send("🔷 <b>聯盟查詢</b>\n\n請輸入角色名稱：", tele.ModeHTML)
}

// receiveCharName 收到角色名稱後取 OCID，顯示聯盟選單
func (h *unionHandler) receiveCharName(c tele.Context) error {
	charName := strings.TrimSpace(c.Text())
	userID := c.Sender().ID
	h.session.Reset(userID)

	_ = c.Send("🔍 查詢中，請稍候...")
	ctx := context.Background()

	charID, err := h.maple.GetOCID(ctx, charName)
	if err != nil {
		return c.Send(fmt.Sprintf("❌ 找不到角色「%s」，請確認名稱是否正確。", charName), mainKeyboard)
	}

	h.session.SetCharacter(userID, charID.OCID, charName)

	union, err := h.maple.GetUnion(ctx, charID.OCID)
	if err != nil {
		return c.Send("❌ 查詢聯盟資訊失敗，請稍後再試。", mainKeyboard)
	}

	return c.Send(unionMenuText(charName, union), unionMenuKeyboard(), tele.ModeHTML)
}

// registerCallbacks 一次性註冊所有聯盟 inline callback
func (h *unionHandler) registerCallbacks(b *tele.Bot) {
	b.Handle("\funion_menu_back", h.cbMenuBack)
	b.Handle("\funion_basic", h.cbBasic)
	b.Handle("\funion_raider", h.cbRaider)
	b.Handle("\funion_artifact", h.cbArtifact)
	b.Handle("\funion_champion", h.cbChampion)
	b.Handle("\funion_search_new", h.cbSearchNew)
}

// getSession 從 session 取得 ocid / charName，若已過期回傳 false
func (h *unionHandler) getSession(c tele.Context) (ocid, charName string, ok bool) {
	_ = c.Respond()
	s := h.session.Get(c.Sender().ID)
	if s.CurrentOCID == "" {
		_ = c.Edit("⚠️ 查詢已過期，請重新搜尋角色。")
		return "", "", false
	}
	return s.CurrentOCID, s.CurrentCharName, true
}

// cbMenuBack 返回聯盟選單
func (h *unionHandler) cbMenuBack(c tele.Context) error {
	_ = c.Respond()
	s := h.session.Get(c.Sender().ID)
	if s.CurrentOCID == "" {
		return c.Edit("⚠️ 查詢已過期，請重新搜尋角色。")
	}
	ctx := context.Background()
	union, err := h.maple.GetUnion(ctx, s.CurrentOCID)
	if err != nil {
		return c.Edit("❌ 重新載入失敗，請稍後再試。")
	}
	return c.Edit(unionMenuText(s.CurrentCharName, union), unionMenuKeyboard(), tele.ModeHTML)
}

// cbBasic 聯盟基本資訊
func (h *unionHandler) cbBasic(c tele.Context) error {
	ocid, name, ok := h.getSession(c)
	if !ok {
		return nil
	}
	ctx := context.Background()
	union, err := h.maple.GetUnion(ctx, ocid)
	if err != nil {
		return c.Edit("❌ 查詢聯盟基本資訊失敗，請稍後再試。")
	}
	msg := fmt.Sprintf(
		"🔷 <b>%s 聯盟基本</b>\n\n"+
			"　• 聯盟等級：<b>%d</b>\n"+
			"　• 聯盟評級：<b>%s</b>\n"+
			"　• 神器等級：<b>%d</b>\n"+
			"　• 神器經驗：<b>%d</b>\n"+
			"　• 神器 AP：<b>%d</b>",
		name,
		union.UnionLevel, union.UnionGrade,
		union.UnionArtifactLevel, union.UnionArtifactExp, union.UnionArtifactPoint,
	)
	return c.Edit(msg, unionBackBtn(), tele.ModeHTML)
}

// cbRaider 聯盟突擊隊
func (h *unionHandler) cbRaider(c tele.Context) error {
	ocid, name, ok := h.getSession(c)
	if !ok {
		return nil
	}
	ctx := context.Background()
	raider, err := h.maple.GetUnionRaider(ctx, ocid)
	if err != nil {
		return c.Edit("❌ 查詢突擊隊失敗，請稍後再試。")
	}
	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("⚡ <b>%s 聯盟突擊隊</b>", name))
	if len(raider.UnionRaiderStat) > 0 {
		sb.WriteString("\n\n⚔️ <b>突擊隊加成</b>")
		for _, stat := range raider.UnionRaiderStat {
			sb.WriteString("\n　• " + stat)
		}
	}
	if len(raider.UnionOccupiedStat) > 0 {
		sb.WriteString("\n\n🗺 <b>佔領加成</b>")
		for _, stat := range raider.UnionOccupiedStat {
			sb.WriteString("\n　• " + stat)
		}
	}
	return c.Edit(sb.String(), unionBackBtn(), tele.ModeHTML)
}

// cbArtifact 聯盟神器
func (h *unionHandler) cbArtifact(c tele.Context) error {
	ocid, name, ok := h.getSession(c)
	if !ok {
		return nil
	}
	ctx := context.Background()
	art, err := h.maple.GetUnionArtifact(ctx, ocid)
	if err != nil {
		return c.Edit("❌ 查詢聯盟神器失敗，請稍後再試。")
	}
	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("🏺 <b>%s 聯盟神器</b>", name))
	if art.UnionArtifactRemainAP != nil {
		sb.WriteString(fmt.Sprintf("　<i>剩餘 AP：%d</i>", *art.UnionArtifactRemainAP))
	}
	if len(art.UnionArtifactEffect) > 0 {
		sb.WriteString("\n\n✨ <b>神器效果</b>")
		for _, e := range art.UnionArtifactEffect {
			sb.WriteString(fmt.Sprintf("\n　• Lv.<b>%d</b>　%s", e.Level, e.Name))
		}
	}
	if len(art.UnionArtifactCrystal) > 0 {
		sb.WriteString("\n\n💎 <b>神器水晶</b>")
		for _, cr := range art.UnionArtifactCrystal {
			validity := "有效"
			if cr.ValidityFlag == "0" {
				validity = "無效"
			}
			options := strings.Join(filterEmpty(cr.CrystalOptionName1, cr.CrystalOptionName2, cr.CrystalOptionName3), "、")
			sb.WriteString(fmt.Sprintf(
				"\n　• Lv.<b>%d</b>　%s　<i>%s</i>",
				cr.Level, cr.Name, validity,
			))
			if options != "" {
				sb.WriteString("\n　　" + options)
			}
		}
	}
	return c.Edit(sb.String(), unionBackBtn(), tele.ModeHTML)
}

// cbChampion 聯盟冠軍
func (h *unionHandler) cbChampion(c tele.Context) error {
	ocid, name, ok := h.getSession(c)
	if !ok {
		return nil
	}
	ctx := context.Background()
	champ, err := h.maple.GetUnionChampion(ctx, ocid)
	if err != nil {
		return c.Edit("❌ 查詢聯盟冠軍失敗，請稍後再試。")
	}
	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("🏆 <b>%s 聯盟冠軍</b>", name))
	if len(champ.ChampionBadgeTotalInfo) > 0 {
		sb.WriteString("\n\n🎖 <b>徽章效果</b>")
		for _, badge := range champ.ChampionBadgeTotalInfo {
			if badge.Stat != "" {
				sb.WriteString("\n　• " + badge.Stat)
			}
		}
	}
	if len(champ.UnionChampion) > 0 {
		sb.WriteString("\n\n👑 <b>冠軍角色</b>")
		for _, ch := range champ.UnionChampion {
			sb.WriteString(fmt.Sprintf(
				"\n　%d. <b>%s</b>　<i>%s</i>　%s",
				ch.ChampionSlot, ch.ChampionName, ch.ChampionClass, ch.ChampionGrade,
			))
		}
	}
	return c.Edit(sb.String(), unionBackBtn(), tele.ModeHTML)
}

// cbSearchNew 查詢新角色
func (h *unionHandler) cbSearchNew(c tele.Context) error {
	_ = c.Respond()
	h.session.FullReset(c.Sender().ID)
	h.session.SetState(c.Sender().ID, session.StateAwaitUnionChar)
	return c.Edit("🔍 請輸入角色名稱：")
}

// filterEmpty 過濾空字串
func filterEmpty(ss ...string) []string {
	out := ss[:0]
	for _, s := range ss {
		if s != "" {
			out = append(out, s)
		}
	}
	return out
}
