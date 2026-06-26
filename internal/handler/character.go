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

type characterHandler struct {
	maple   *maple.Client
	session *session.Manager
}

// ── 選單鍵盤 ─────────────────────────────────────────────────────────────────

// charMenuKeyboard 完整角色查詢選單，對應官方 API 分類
func charMenuKeyboard() *tele.ReplyMarkup {
	m := &tele.ReplyMarkup{}
	m.Inline(
		// ── 角色基本 ──
		m.Row(m.Data("📋 基本資訊", "char_basic"), m.Data("📊 綜合能力值", "char_stat")),
		m.Row(m.Data("🔢 極限屬性", "char_hyperstat"), m.Data("🧭 性向資訊", "char_propensity")),
		m.Row(m.Data("🎯 內在能力", "char_ability"), m.Data("👥 名聲", "char_popularity")),
		// ── 裝備 ──
		m.Row(m.Data("🎽 裝備道具", "char_equip"), m.Data("💰 現金道具", "char_cashequip")),
		m.Row(m.Data("🔮 符文裝備", "char_symbol"), m.Data("✨ 套裝效果", "char_seteffect")),
		m.Row(m.Data("💇 髮型膚色", "char_beauty")),
		// ── 技能 ──
		m.Row(m.Data("🔗 連結技能", "char_linkskill"), m.Data("💠 V矩陣", "char_vmatrix")),
		m.Row(m.Data("⬡ HEXA矩陣", "char_hexamatrix"), m.Data("📈 HEXA能力值", "char_hexastat")),
		m.Row(m.Data("🏯 武陵道場", "char_dojang")),
		// ── 聯盟 ──
		m.Row(m.Data("🔷 聯盟", "char_union"), m.Data("⚡ 突擊隊", "char_union_raider")),
		m.Row(m.Data("🏺 聯盟神器", "char_union_artifact"), m.Data("🏆 聯盟冠軍", "char_union_champion")),
		// ── 操作 ──
		m.Row(m.Data("🔍 查詢其他角色", "char_search_new")),
	)
	return m
}

func backBtn() *tele.ReplyMarkup {
	m := &tele.ReplyMarkup{}
	m.Inline(m.Row(m.Data("⬅️ 返回選單", "char_menu_back")))
	return m
}

// ── 啟動時一次性註冊所有 callbacks ───────────────────────────────────────────

func (h *characterHandler) registerCallbacks(b *tele.Bot) {
	b.Handle("\fchar_menu_back", h.cbMenuBack)
	// 角色基本
	b.Handle("\fchar_basic", h.cbBasic)
	b.Handle("\fchar_stat", h.cbStat)
	b.Handle("\fchar_hyperstat", h.cbHyperStat)
	b.Handle("\fchar_propensity", h.cbPropensity)
	b.Handle("\fchar_ability", h.cbAbility)
	b.Handle("\fchar_popularity", h.cbPopularity)
	// 裝備
	b.Handle("\fchar_equip", h.cbEquip)
	b.Handle("\fchar_cashequip", h.cbCashEquip)
	b.Handle("\fchar_symbol", h.cbSymbol)
	b.Handle("\fchar_seteffect", h.cbSetEffect)
	b.Handle("\fchar_beauty", h.cbBeauty)
	// 技能
	b.Handle("\fchar_linkskill", h.cbLinkSkill)
	b.Handle("\fchar_vmatrix", h.cbVMatrix)
	b.Handle("\fchar_hexamatrix", h.cbHexaMatrix)
	b.Handle("\fchar_hexastat", h.cbHexaStat)
	// 其他
	b.Handle("\fchar_dojang", h.cbDojang)
	// 聯盟（從角色選單進入）
	b.Handle("\fchar_union", h.cbUnion)
	b.Handle("\fchar_union_raider", h.cbUnionRaider)
	b.Handle("\fchar_union_artifact", h.cbUnionArtifact)
	b.Handle("\fchar_union_champion", h.cbUnionChampion)
	// 操作
	b.Handle("\fchar_search_new", h.cbSearchNew)
}

// ── 進入點 ──────────────────────────────────────────────────────────────────

func (h *characterHandler) start(c tele.Context) error {
	h.session.SetState(c.Sender().ID, session.StateAwaitCharName)
	return c.Send("🧙 <b>角色查詢</b>\n\n請輸入角色名稱：", tele.ModeHTML)
}

func (h *characterHandler) receiveCharName(c tele.Context) error {
	charName := strings.TrimSpace(c.Text())
	h.session.Reset(c.Sender().ID)
	_ = c.Send("🔍 查詢中，請稍候...")
	return h.lookupAndShowMenu(c, charName)
}

func (h *characterHandler) lookupAndShowMenu(c tele.Context, charName string) error {
	ctx := context.Background()
	charID, err := h.maple.GetOCID(ctx, charName)
	if err != nil {
		return c.Send(fmt.Sprintf("❌ 找不到角色「%s」，請確認名稱是否正確。", charName), mainKeyboard)
	}
	basic, err := h.maple.GetCharacterBasic(ctx, charID.OCID)
	if err != nil {
		return c.Send("❌ 查詢角色基本資訊失敗，請稍後再試。", mainKeyboard)
	}
	h.session.SetCharacter(c.Sender().ID, charID.OCID, basic.CharacterName)

	if basic.CharacterImage != "" {
		_ = c.Send(&tele.Photo{File: tele.FromURL(basic.CharacterImage)})
	}
	return c.Send(charMenuText(basic), charMenuKeyboard(), tele.ModeHTML)
}

// ── 共用工具 ─────────────────────────────────────────────────────────────────

func (h *characterHandler) getSession(c tele.Context) (string, string, bool) {
	_ = c.Respond()
	s := h.session.Get(c.Sender().ID)
	if s.CurrentOCID == "" {
		_ = c.Edit("⚠️ 查詢已過期，請重新搜尋角色。")
		return "", "", false
	}
	return s.CurrentOCID, s.CurrentCharName, true
}

// ── 角色基本 Callbacks ────────────────────────────────────────────────────────

func (h *characterHandler) cbMenuBack(c tele.Context) error {
	_ = c.Respond()
	s := h.session.Get(c.Sender().ID)
	if s.CurrentOCID == "" {
		return c.Edit("⚠️ 查詢已過期，請重新搜尋角色。")
	}
	ctx := context.Background()
	basic, err := h.maple.GetCharacterBasic(ctx, s.CurrentOCID)
	if err != nil {
		return c.Edit("❌ 重新載入失敗，請稍後再試。")
	}
	return c.Edit(charMenuText(basic), charMenuKeyboard(), tele.ModeHTML)
}

func (h *characterHandler) cbBasic(c tele.Context) error {
	ocid, name, ok := h.getSession(c)
	if !ok {
		return nil
	}
	ctx := context.Background()
	basic, err := h.maple.GetCharacterBasic(ctx, ocid)
	if err != nil {
		return c.Edit("❌ 查詢失敗，請稍後再試。")
	}
	guild := basic.CharacterGuildName
	if guild == "" {
		guild = "（無公會）"
	}
	_ = name
	msg := fmt.Sprintf(
		"📋 <b>%s 基本資訊</b>\n\n"+
			"🌏 世界：<b>%s</b>\n"+
			"⚔️ 職業：<b>%s</b>（%s 轉）\n"+
			"⭐ 等級：<b>Lv.%d</b>（%s%%）\n"+
			"🏰 公會：%s\n"+
			"🚹 性別：%s\n"+
			"📅 創角日：%s",
		basic.CharacterName, basic.WorldName,
		basic.CharacterClass, basic.CharacterClassLevel,
		basic.CharacterLevel, basic.CharacterExpRate,
		guild, basic.CharacterGender,
		fmtDate(basic.CharacterDateCreate),
	)
	return c.Edit(msg, backBtn(), tele.ModeHTML)
}

func (h *characterHandler) cbStat(c tele.Context) error {
	ocid, name, ok := h.getSession(c)
	if !ok {
		return nil
	}
	ctx := context.Background()
	stat, err := h.maple.GetCharacterStat(ctx, ocid)
	if err != nil {
		return c.Edit("❌ 查詢綜合能力值失敗，請稍後再試。")
	}
	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("📊 <b>%s 綜合能力值</b>", name))
	for _, e := range stat.FinalStat {
		if e.StatValue == "0" || e.StatValue == "0.00" || e.StatValue == "" {
			continue
		}
		sb.WriteString(fmt.Sprintf("\n　• %s　<b>%s</b>", e.StatName, e.StatValue))
	}
	if stat.RemainAP > 0 {
		sb.WriteString(fmt.Sprintf("\n\n⚠️ 剩餘 AP：<b>%d</b>", stat.RemainAP))
	}
	return c.Edit(sb.String(), backBtn(), tele.ModeHTML)
}

func (h *characterHandler) cbHyperStat(c tele.Context) error {
	ocid, name, ok := h.getSession(c)
	if !ok {
		return nil
	}
	ctx := context.Background()
	hs, err := h.maple.GetCharacterHyperStat(ctx, ocid)
	if err != nil {
		return c.Edit("❌ 查詢極限屬性失敗，請稍後再試。")
	}
	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("🔢 <b>%s 極限屬性</b>　<i>（預設 %s，剩餘點數：%d）</i>",
		name, hs.UsePresetNo, hs.HyperStatPreset1RemainPoint))
	for _, e := range hs.HyperStatPreset1 {
		if e.StatLevel > 0 {
			inc := e.StatIncrease
			if inc == "" {
				inc = ""
			} else {
				inc = "　<i>" + inc + "</i>"
			}
			sb.WriteString(fmt.Sprintf("\n　• <b>%s</b>　Lv.%d%s", e.StatType, e.StatLevel, inc))
		}
	}
	return c.Edit(sb.String(), backBtn(), tele.ModeHTML)
}

func (h *characterHandler) cbPropensity(c tele.Context) error {
	ocid, name, ok := h.getSession(c)
	if !ok {
		return nil
	}
	ctx := context.Background()
	p, err := h.maple.GetCharacterPropensity(ctx, ocid)
	if err != nil {
		return c.Edit("❌ 查詢性向失敗，請稍後再試。")
	}
	msg := fmt.Sprintf(
		"🧭 <b>%s 性向資訊</b>\n\n"+
			"　• 領導力　Lv.<b>%d</b>\n"+
			"　• 感性　　Lv.<b>%d</b>\n"+
			"　• 洞察力　Lv.<b>%d</b>\n"+
			"　• 意志　　Lv.<b>%d</b>\n"+
			"　• 手藝　　Lv.<b>%d</b>\n"+
			"　• 魅力　　Lv.<b>%d</b>",
		name,
		p.CharismaLevel, p.SensibilityLevel, p.InsightLevel,
		p.WillingnessLevel, p.HandicraftLevel, p.CharmLevel,
	)
	return c.Edit(msg, backBtn(), tele.ModeHTML)
}

func (h *characterHandler) cbAbility(c tele.Context) error {
	ocid, name, ok := h.getSession(c)
	if !ok {
		return nil
	}
	ctx := context.Background()
	ability, err := h.maple.GetCharacterAbility(ctx, ocid)
	if err != nil {
		return c.Edit("❌ 查詢內在能力失敗，請稍後再試。")
	}
	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("🎯 <b>%s 內在能力</b>\n評級：%s\n\n", name, ability.AbilityGrade))
	for i, info := range ability.AbilityInfo {
		sb.WriteString(fmt.Sprintf("%d. [%s] %s\n", i+1, info.AbilityGrade, info.AbilityValue))
	}
	if ability.RemainFame > 0 {
		sb.WriteString(fmt.Sprintf("\n💎 剩餘名聲：%d", ability.RemainFame))
	}
	return c.Edit(sb.String(), backBtn(), tele.ModeHTML)
}

func (h *characterHandler) cbPopularity(c tele.Context) error {
	ocid, name, ok := h.getSession(c)
	if !ok {
		return nil
	}
	ctx := context.Background()
	pop, err := h.maple.GetCharacterPopularity(ctx, ocid)
	if err != nil {
		return c.Edit("❌ 查詢名聲失敗，請稍後再試。")
	}
	return c.Edit(fmt.Sprintf("👥 <b>%s 名聲</b>\n\n人氣（名聲）：<b>%d</b>", name, pop.Popularity),
		backBtn(), tele.ModeHTML)
}

// ── 裝備 Callbacks ────────────────────────────────────────────────────────────

func (h *characterHandler) cbEquip(c tele.Context) error {
	ocid, name, ok := h.getSession(c)
	if !ok {
		return nil
	}
	ctx := context.Background()
	equip, err := h.maple.GetCharacterItemEquipment(ctx, ocid)
	if err != nil {
		return c.Edit("❌ 查詢裝備道具失敗，請稍後再試。")
	}
	slotOrder := []string{
		"帽子", "上衣", "下衣", "套裝", "手套", "披風", "鞋子", "肩膀",
		"臉部裝飾", "眼睛裝飾", "耳環", "戒指", "徽章", "勳章",
		"武器", "副手武器", "心臟",
	}
	slotMap := make(map[string]model.ItemSlot)
	for _, item := range equip.ItemEquipment {
		slotMap[item.ItemEquipmentPart] = item
	}
	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("🎽 <b>%s 裝備道具</b>", name))
	shown := make(map[string]bool)
	for _, slot := range slotOrder {
		if item, ok2 := slotMap[slot]; ok2 {
			sb.WriteString("\n" + htmlItemLine(slot, item))
			shown[slot] = true
		}
	}
	for _, item := range equip.ItemEquipment {
		if !shown[item.ItemEquipmentPart] {
			sb.WriteString("\n" + htmlItemLine(item.ItemEquipmentPart, item))
		}
	}
	return c.Edit(sb.String(), backBtn(), tele.ModeHTML)
}

func (h *characterHandler) cbCashEquip(c tele.Context) error {
	ocid, name, ok := h.getSession(c)
	if !ok {
		return nil
	}
	ctx := context.Background()
	cash, err := h.maple.GetCharacterCashItemEquipment(ctx, ocid)
	if err != nil {
		return c.Edit("❌ 查詢現金道具失敗，請稍後再試。")
	}

	// 合併 base + 三組 preset 的所有道具一起顯示
	all := append(cash.CashItemEquipmentBase,
		append(cash.CashItemEquipmentPreset1,
			append(cash.CashItemEquipmentPreset2, cash.CashItemEquipmentPreset3...)...)...)

	if len(all) == 0 {
		return c.Edit(fmt.Sprintf("💰 <b>%s 現金道具</b>\n\n目前無裝備現金道具。", name), backBtn(), tele.ModeHTML)
	}
	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("💰 <b>%s 現金道具</b>", name))
	for _, item := range all {
		sb.WriteString(fmt.Sprintf("\n　• <i>%s</i>　<b>%s</b>", item.CashItemEquipmentPart, item.CashItemName))
		// 顯示有效期（若有）
		if item.DateOptionExpire != "" {
			sb.WriteString(fmt.Sprintf("　<i>到期：%s</i>", fmtDate(item.DateOptionExpire)))
		} else if item.DateExpire != "" {
			sb.WriteString(fmt.Sprintf("　<i>到期：%s</i>", fmtDate(item.DateExpire)))
		}
		// 顯示能力加成（若有）
		if len(item.CashItemOption) > 0 {
			var opts []string
			for _, opt := range item.CashItemOption {
				opts = append(opts, opt.OptionType+" +"+opt.OptionValue)
			}
			sb.WriteString(fmt.Sprintf("\n　　<i>%s</i>", strings.Join(opts, "　")))
		}
	}
	return c.Edit(sb.String(), backBtn(), tele.ModeHTML)
}

func (h *characterHandler) cbSymbol(c tele.Context) error {
	ocid, name, ok := h.getSession(c)
	if !ok {
		return nil
	}
	ctx := context.Background()
	sym, err := h.maple.GetCharacterSymbolEquipment(ctx, ocid)
	if err != nil {
		return c.Edit("❌ 查詢符文裝備失敗，請稍後再試。")
	}
	if len(sym.Symbol) == 0 {
		return c.Edit(fmt.Sprintf("🔮 <b>%s 符文裝備</b>\n\n目前無符文裝備。", name), backBtn(), tele.ModeHTML)
	}
	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("🔮 <b>%s 符文裝備</b>", name))
	for _, s := range sym.Symbol {
		sb.WriteString(fmt.Sprintf(
			"\n　• <b>%s</b>　Lv.<b>%d</b>　<i>%d / %d</i>",
			s.SymbolName, s.SymbolLevel, s.SymbolGrowthCount, s.SymbolRequireGrowthCount,
		))
	}
	return c.Edit(sb.String(), backBtn(), tele.ModeHTML)
}

func (h *characterHandler) cbSetEffect(c tele.Context) error {
	ocid, name, ok := h.getSession(c)
	if !ok {
		return nil
	}
	ctx := context.Background()
	se, err := h.maple.GetCharacterSetEffect(ctx, ocid)
	if err != nil {
		return c.Edit("❌ 查詢套裝效果失敗，請稍後再試。")
	}
	if len(se.SetEffect) == 0 {
		return c.Edit(fmt.Sprintf("✨ <b>%s 套裝效果</b>\n\n目前無套裝效果。", name), backBtn(), tele.ModeHTML)
	}
	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("✨ <b>%s 套裝效果</b>", name))
	for _, set := range se.SetEffect {
		sb.WriteString(fmt.Sprintf("\n\n▸ <b>%s</b>　<i>%d 件</i>", set.SetName, set.TotalSetCount))
		for _, info := range set.SetEffectInfo {
			if int64(info.SetCount) <= set.TotalSetCount {
				sb.WriteString(fmt.Sprintf("\n　　%d件：%s", info.SetCount, info.SetOption))
			}
		}
	}
	return c.Edit(sb.String(), backBtn(), tele.ModeHTML)
}

func (h *characterHandler) cbBeauty(c tele.Context) error {
	ocid, name, ok := h.getSession(c)
	if !ok {
		return nil
	}
	ctx := context.Background()
	beauty, err := h.maple.GetCharacterBeautyEquipment(ctx, ocid)
	if err != nil {
		return c.Edit("❌ 查詢髮型膚色失敗，請稍後再試。")
	}
	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("💇 <b>%s 髮型、臉型與膚色</b>\n\n", name))
	if beauty.CharacterHair != nil {
		sb.WriteString(fmt.Sprintf("💇 髮型：%s\n", beauty.CharacterHair.HairName))
	}
	if beauty.CharacterFace != nil {
		sb.WriteString(fmt.Sprintf("😊 臉型：%s\n", beauty.CharacterFace.FaceName))
	}
	if beauty.CharacterSkinName != "" {
		sb.WriteString(fmt.Sprintf("🎨 膚色：%s\n", beauty.CharacterSkinName))
	}
	return c.Edit(sb.String(), backBtn(), tele.ModeHTML)
}

// ── 技能 Callbacks ────────────────────────────────────────────────────────────

func (h *characterHandler) cbLinkSkill(c tele.Context) error {
	ocid, name, ok := h.getSession(c)
	if !ok {
		return nil
	}
	ctx := context.Background()
	ls, err := h.maple.GetCharacterLinkSkill(ctx, ocid)
	if err != nil {
		return c.Edit("❌ 查詢連結技能失敗，請稍後再試。")
	}
	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("🔗 <b>%s 連結技能</b>", name))
	for _, skill := range ls.CharacterLinkSkill {
		sb.WriteString(fmt.Sprintf("\n　• <b>%s</b>　Lv.%d", skill.SkillName, skill.SkillLevel))
		if skill.SkillEffect != "" {
			sb.WriteString(fmt.Sprintf("\n　　<i>%s</i>", skill.SkillEffect))
		}
	}
	if ls.CharacterOwnedLinkSkill != nil {
		sb.WriteString(fmt.Sprintf(
			"\n\n🎖 <b>我的連結技能</b>：<b>%s</b>　Lv.%d\n　<i>%s</i>",
			ls.CharacterOwnedLinkSkill.SkillName,
			ls.CharacterOwnedLinkSkill.SkillLevel,
			ls.CharacterOwnedLinkSkill.SkillEffect,
		))
	}
	return c.Edit(sb.String(), backBtn(), tele.ModeHTML)
}

func (h *characterHandler) cbVMatrix(c tele.Context) error {
	ocid, name, ok := h.getSession(c)
	if !ok {
		return nil
	}
	ctx := context.Background()
	vm, err := h.maple.GetCharacterVMatrix(ctx, ocid)
	if err != nil {
		return c.Edit("❌ 查詢 V矩陣失敗，請稍後再試。")
	}

	// 依類型分組
	groups := map[string][]model.VCoreEntry{}
	typeOrder := []string{"技能核心", "強化核心"}
	for _, core := range vm.CharacterVCoreEquipment {
		if core.VCoreName == "" {
			continue
		}
		t := core.VCoreType
		if t == "" || t == "(Unknown)" {
			t = "其他核心"
		}
		groups[t] = append(groups[t], core)
		// 收集未知類型到 typeOrder
		found := false
		for _, k := range typeOrder {
			if k == t {
				found = true
				break
			}
		}
		if !found {
			typeOrder = append(typeOrder, t)
		}
	}

	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("💠 <b>%s V矩陣</b>　<i>剩餘升級點：%d</i>",
		name, vm.CharacterVMatrixRemainSlotUpgradePoint))

	for _, typ := range typeOrder {
		cores, ok2 := groups[typ]
		if !ok2 {
			continue
		}
		sb.WriteString(fmt.Sprintf("\n\n<b>【%s】</b>", typ))
		for _, core := range cores {
			// v_core_skill_* 有值才附加（技能核心專用）
			var skills []string
			if core.VCoreSkill1 != nil && *core.VCoreSkill1 != "" {
				skills = append(skills, *core.VCoreSkill1)
			}
			if core.VCoreSkill2 != nil && *core.VCoreSkill2 != "" {
				skills = append(skills, *core.VCoreSkill2)
			}
			if core.VCoreSkill3 != nil && *core.VCoreSkill3 != "" {
				skills = append(skills, *core.VCoreSkill3)
			}
			line := fmt.Sprintf("\n　• <b>%s</b>　Lv.%d", core.VCoreName, core.VCoreLevel)
			if len(skills) > 0 {
				line += "　<i>" + strings.Join(skills, " ／ ") + "</i>"
			}
			sb.WriteString(line)
		}
	}
	return c.Edit(sb.String(), backBtn(), tele.ModeHTML)
}

func (h *characterHandler) cbHexaMatrix(c tele.Context) error {
	ocid, name, ok := h.getSession(c)
	if !ok {
		return nil
	}
	ctx := context.Background()
	hm, err := h.maple.GetCharacterHexaMatrix(ctx, ocid)
	if err != nil {
		return c.Edit("❌ 查詢 HEXA矩陣失敗，請稍後再試。")
	}
	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("⬡ <b>%s HEXA矩陣</b>", name))
	for _, core := range hm.CharacterHexaCoreEquipment {
		linked := make([]string, 0, len(core.LinkedSkill))
		for _, l := range core.LinkedSkill {
			linked = append(linked, l.HexaSkillID)
		}
		sb.WriteString(fmt.Sprintf(
			"\n　• <b>%s</b>　<i>[%s]</i>　Lv.%d",
			core.HexaCoreName, core.HexaCoreType, core.HexaCoreLevel,
		))
		if len(linked) > 0 {
			sb.WriteString(fmt.Sprintf("\n　　連結：%s", strings.Join(linked, "、")))
		}
	}
	return c.Edit(sb.String(), backBtn(), tele.ModeHTML)
}

func (h *characterHandler) cbHexaStat(c tele.Context) error {
	ocid, name, ok := h.getSession(c)
	if !ok {
		return nil
	}
	ctx := context.Background()
	hs, err := h.maple.GetCharacterHexaMatrixStat(ctx, ocid)
	if err != nil {
		return c.Edit("❌ 查詢 HEXA能力值失敗，請稍後再試。")
	}
	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("📈 <b>%s HEXA能力值</b>", name))
	writeSection := func(cores []model.HexaStatCoreEntry, label string) {
		if len(cores) == 0 {
			return
		}
		sb.WriteString(fmt.Sprintf("\n\n<b>%s</b>", label))
		for _, core := range cores {
			sb.WriteString(fmt.Sprintf(
				"\n　• 主：<b>%s</b> Lv.%d　副1：%s Lv.%d　副2：%s Lv.%d",
				core.MainStatName, core.MainStatLevel,
				core.SubStatName1, core.SubStatLevel1,
				core.SubStatName2, core.SubStatLevel2,
			))
		}
	}
	writeSection(hs.CharacterHexaStatCore, "HEXA屬性 I")
	writeSection(hs.CharacterHexaStatCore2, "HEXA屬性 II")
	writeSection(hs.CharacterHexaStatCore3, "HEXA屬性 III")
	return c.Edit(sb.String(), backBtn(), tele.ModeHTML)
}

func (h *characterHandler) cbDojang(c tele.Context) error {
	ocid, name, ok := h.getSession(c)
	if !ok {
		return nil
	}
	ctx := context.Background()
	dojang, err := h.maple.GetCharacterDojang(ctx, ocid)
	if err != nil {
		return c.Edit("❌ 尚無武陵道場記錄或查詢失敗。")
	}
	msg := fmt.Sprintf(
		"🏯 <b>%s 武陵道場</b>\n\n"+
			"職業：%s\n"+
			"🏆 最高層數：<b>%d 層</b>\n"+
			"⏱ 最佳時間：<b>%d 秒</b>\n"+
			"📅 記錄日期：%s",
		name, dojang.CharacterClass,
		dojang.DojangBestFloor, dojang.DojangBestTime,
		fmtDate(dojang.DateDojangRecord),
	)
	return c.Edit(msg, backBtn(), tele.ModeHTML)
}

// ── 聯盟 Callbacks（從角色選單進入）─────────────────────────────────────────

func (h *characterHandler) cbUnion(c tele.Context) error {
	ocid, name, ok := h.getSession(c)
	if !ok {
		return nil
	}
	ctx := context.Background()
	union, err := h.maple.GetUnion(ctx, ocid)
	if err != nil {
		return c.Edit("❌ 查詢聯盟失敗，請稍後再試。")
	}
	msg := fmt.Sprintf(
		"🔷 <b>%s 聯盟</b>\n\n"+
			"聯盟等級：<b>%d</b>\n"+
			"聯盟評級：%s\n"+
			"神器等級：%d　點數：%d",
		name, union.UnionLevel, union.UnionGrade,
		union.UnionArtifactLevel, union.UnionArtifactPoint,
	)
	return c.Edit(msg, backBtn(), tele.ModeHTML)
}

func (h *characterHandler) cbUnionRaider(c tele.Context) error {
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
	return c.Edit(sb.String(), backBtn(), tele.ModeHTML)
}

func (h *characterHandler) cbUnionArtifact(c tele.Context) error {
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
	return c.Edit(sb.String(), backBtn(), tele.ModeHTML)
}

func (h *characterHandler) cbUnionChampion(c tele.Context) error {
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
	return c.Edit(sb.String(), backBtn(), tele.ModeHTML)
}

// ── 其他 ─────────────────────────────────────────────────────────────────────

func (h *characterHandler) cbSearchNew(c tele.Context) error {
	_ = c.Respond()
	h.session.SetState(c.Sender().ID, session.StateAwaitCharName)
	return c.Edit("🔍 請輸入新的角色名稱：")
}

// ── 格式化工具 ────────────────────────────────────────────────────────────────

func charMenuText(b *model.CharacterBasic) string {
	guild := b.CharacterGuildName
	if guild == "" {
		guild = "無公會"
	}
	return fmt.Sprintf(
		"🍁 <b>%s</b>　<i>%s</i>\n🌏 %s　⭐ <b>Lv.%d</b>　🏰 %s\n\n請選擇查詢項目：",
		b.CharacterName, b.CharacterClass, b.WorldName, b.CharacterLevel, guild,
	)
}

// htmlItemLine 輸出單一裝備的 HTML（部位 + 強化數 + 名稱 + 潛在能力）
func htmlItemLine(slot string, item model.ItemSlot) string {
	star := ""
	if item.Starforce != "" && item.Starforce != "0" {
		star = "✦" + item.Starforce + " "
	}
	line := fmt.Sprintf("　• <i>%s</i>　%s<b>%s</b>", slot, star, item.ItemName)

	// 潛在能力（如果有等級就顯示）
	if item.PotentialOptionGrade != nil && *item.PotentialOptionGrade != "" {
		var pots []string
		if item.PotentialOption1 != nil && *item.PotentialOption1 != "" {
			pots = append(pots, *item.PotentialOption1)
		}
		if item.PotentialOption2 != nil && *item.PotentialOption2 != "" {
			pots = append(pots, *item.PotentialOption2)
		}
		if item.PotentialOption3 != nil && *item.PotentialOption3 != "" {
			pots = append(pots, *item.PotentialOption3)
		}
		if len(pots) > 0 {
			line += fmt.Sprintf("\n　　<i>潛在[%s]：%s</i>", *item.PotentialOptionGrade, strings.Join(pots, "　"))
		}
	}
	// 追加潛在能力
	if item.AdditionalPotentialOptionGrade != nil && *item.AdditionalPotentialOptionGrade != "" {
		var apots []string
		if item.AdditionalPotentialOption1 != nil && *item.AdditionalPotentialOption1 != "" {
			apots = append(apots, *item.AdditionalPotentialOption1)
		}
		if item.AdditionalPotentialOption2 != nil && *item.AdditionalPotentialOption2 != "" {
			apots = append(apots, *item.AdditionalPotentialOption2)
		}
		if item.AdditionalPotentialOption3 != nil && *item.AdditionalPotentialOption3 != "" {
			apots = append(apots, *item.AdditionalPotentialOption3)
		}
		if len(apots) > 0 {
			line += fmt.Sprintf("\n　　<i>追加[%s]：%s</i>", *item.AdditionalPotentialOptionGrade, strings.Join(apots, "　"))
		}
	}
	return line
}

func fmtDate(s string) string {
	if len(s) >= 10 {
		return s[:10]
	}
	return s
}

func formatCharacterBasic(b *model.CharacterBasic) string {
	return charMenuText(b)
}
