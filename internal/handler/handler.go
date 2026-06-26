package handler

import (
	"time"

	"github.com/mike/maplestory-tg-bot/internal/maple"
	"github.com/mike/maplestory-tg-bot/internal/session"
	tele "gopkg.in/telebot.v3"
)

// mainKeyboard 固定顯示在輸入框上方的常駐按鈕列
var mainKeyboard = &tele.ReplyMarkup{
	ResizeKeyboard: true,
}

var (
	btnCharacter = mainKeyboard.Text("🧙 角色查詢")
	btnUnion     = mainKeyboard.Text("🔷 聯盟查詢")
	btnGuild     = mainKeyboard.Text("⚔️ 公會查詢")
	btnHelp      = mainKeyboard.Text("❓ 說明")
)

func init() {
	mainKeyboard.Reply(
		mainKeyboard.Row(btnCharacter, btnUnion),
		mainKeyboard.Row(btnGuild, btnHelp),
	)
}

// Handler 聚合所有 Telegram 指令與回呼的處理器
type Handler struct {
	maple   *maple.Client
	session *session.Manager
	char    *characterHandler
	union   *unionHandler
	guild   *guildHandler
}

// New 建立 Handler，注入 maple client 與 session manager
func New(mapleClient *maple.Client) *Handler {
	sm := session.NewManager(30 * time.Minute)
	h := &Handler{
		maple:   mapleClient,
		session: sm,
	}
	h.char = &characterHandler{maple: mapleClient, session: sm}
	h.union = &unionHandler{maple: mapleClient, session: sm}
	h.guild = &guildHandler{maple: mapleClient, session: sm}
	return h
}

// Register 將所有指令與按鈕文字對應到處理函式
func (h *Handler) Register(b *tele.Bot) {
	b.Handle("/start", h.handleStart)
	b.Handle("/help", h.handleHelp)

	b.Handle(&btnCharacter, h.char.start)
	b.Handle(&btnUnion, h.union.start)
	b.Handle(&btnGuild, h.guild.start)
	b.Handle(&btnHelp, h.handleHelp)

	// 一次性註冊所有角色查詢的 inline callback
	h.char.registerCallbacks(b)
	// 一次性註冊所有聯盟查詢的 inline callback
	h.union.registerCallbacks(b)

	// 純文字依 session 狀態路由
	b.Handle(tele.OnText, h.routeText)
}

func (h *Handler) handleStart(c tele.Context) error {
	h.session.Reset(c.Sender().ID)
	msg := "👋 嗨，<b>" + c.Sender().FirstName + "</b>！\n\n" +
		"歡迎使用 <b>楓之谷台灣查詢機器人</b> 🍁\n\n" +
		"請使用下方按鈕選擇查詢項目。"
	return c.Send(msg, mainKeyboard, tele.ModeHTML)
}

func (h *Handler) handleHelp(c tele.Context) error {
	help := "📖 <b>功能說明</b>\n\n" +
		"🧙 <b>角色查詢</b> — 輸入角色名稱，查詢等級、職業、人氣、能力值\n" +
		"🔷 <b>聯盟查詢</b> — 輸入角色名稱，查詢聯盟等級與等級突擊隊\n" +
		"⚔️ <b>公會查詢</b> — 輸入公會名稱與世界，查詢公會資訊\n\n" +
		"<i>資料來源：MapleStory Taiwan Open API</i>"
	return c.Send(help, mainKeyboard, tele.ModeHTML)
}

// routeText 依使用者目前 session 狀態分派文字訊息
func (h *Handler) routeText(c tele.Context) error {
	s := h.session.Get(c.Sender().ID)
	switch s.State {
	case session.StateAwaitCharName:
		return h.char.receiveCharName(c)
	case session.StateAwaitUnionChar:
		return h.union.receiveCharName(c)
	case session.StateAwaitGuildName:
		return h.guild.receiveGuildName(c)
	case session.StateAwaitGuildWorld:
		return h.guild.receiveGuildWorld(c)
	default:
		return c.Send("請使用下方按鈕選擇功能。", mainKeyboard)
	}
}
