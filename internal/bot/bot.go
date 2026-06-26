package bot

import (
	"fmt"
	"log/slog"
	"time"

	"github.com/mike/maplestory-tg-bot/internal/config"
	"github.com/mike/maplestory-tg-bot/internal/handler"
	"github.com/mike/maplestory-tg-bot/internal/maple"
	"github.com/mike/maplestory-tg-bot/internal/middleware"
	tele "gopkg.in/telebot.v3"
)

// Bot 封裝 telebot.Bot 與相關依賴
type Bot struct {
	tele    *tele.Bot
	cfg     *config.Config
	handler *handler.Handler
}

// New 依據設定建立並初始化 Bot 實例
func New(cfg *config.Config) (*Bot, error) {
	settings, err := buildSettings(cfg)
	if err != nil {
		return nil, fmt.Errorf("bot.New: %w", err)
	}

	teleBot, err := tele.NewBot(settings)
	if err != nil {
		return nil, fmt.Errorf("bot.New: 建立 telebot 失敗: %w", err)
	}

	mapleClient := maple.NewClient(cfg.MapleStory.APIKey)

	b := &Bot{
		tele:    teleBot,
		cfg:     cfg,
		handler: handler.New(mapleClient),
	}

	b.applyMiddleware()
	b.handler.Register(teleBot)

	return b, nil
}

// Start 啟動 bot（blocking）
func (b *Bot) Start() {
	if b.cfg.UseWebhook() {
		slog.Info("Bot 以 Webhook 模式啟動", "url", b.cfg.Telegram.WebhookURL)
	} else {
		slog.Info("Bot 以 Long Polling 模式啟動")
	}
	b.tele.Start()
}

// Stop 優雅停止 bot
func (b *Bot) Stop() {
	slog.Info("正在停止 Bot...")
	b.tele.Stop()
}

// applyMiddleware 依序掛載 middleware
func (b *Bot) applyMiddleware() {
	b.tele.Use(middleware.Recovery)
	b.tele.Use(middleware.Logger)
}

// buildSettings 依設定選擇 Poller 或 Webhook
func buildSettings(cfg *config.Config) (tele.Settings, error) {
	settings := tele.Settings{
		Token:  cfg.Telegram.BotToken,
		Poller: &tele.LongPoller{Timeout: 10 * time.Second},
	}

	if cfg.UseWebhook() {
		webhook := &tele.Webhook{
			Listen:   "0.0.0.0:" + cfg.Telegram.WebhookPort,
			Endpoint: &tele.WebhookEndpoint{PublicURL: cfg.Telegram.WebhookURL},
		}
		settings.Poller = webhook
	}

	return settings, nil
}
