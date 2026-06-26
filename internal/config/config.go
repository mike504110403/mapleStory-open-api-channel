package config

import (
	"fmt"

	"github.com/caarlos0/env/v11"
	"github.com/joho/godotenv"
)

// Config 集中管理所有環境變數設定。
// 欄位標籤說明：
//   - env:"KEY"        對應的環境變數名稱
//   - envDefault:"val" 未設定時的預設值
//   - required:"true"  必填，未設定時 Parse 直接回傳錯誤
type Config struct {
	Telegram   TelegramConfig   `envPrefix:"TELEGRAM_"`
	MapleStory MapleStoryConfig `envPrefix:"MAPLESTORY_"`
}

// TelegramConfig 存放 Telegram 相關設定
type TelegramConfig struct {
	// BotToken 由 @BotFather 核發，必填
	BotToken string `env:"BOT_TOKEN,required"`
	// WebhookURL 設定後啟用 Webhook 模式，否則使用 Long Polling
	WebhookURL string `env:"WEBHOOK_URL"`
	// WebhookPort Webhook 監聽埠
	WebhookPort string `env:"WEBHOOK_PORT" envDefault:"8443"`
}

// MapleStoryConfig 存放 MapleStory Open API 相關設定（待開發）
type MapleStoryConfig struct {
	// APIKey 由 MapleStory 開發者中心取得
	APIKey string `env:"API_KEY"`
	// BaseURL Open API 基底網址
	BaseURL string `env:"BASE_URL" envDefault:"https://open.api.nexon.com"`
}

// Load 先載入 .env 檔（若存在），再用 caarlos0/env 將環境變數
// 透過 struct tag 自動解析至 Config，環境變數優先於 .env 檔。
func Load() (*Config, error) {
	// .env 不存在時靜默略過，支援純環境變數的容器部署
	_ = godotenv.Load()

	cfg := &Config{}
	if err := env.Parse(cfg); err != nil {
		return nil, fmt.Errorf("config.Load: 解析環境變數失敗: %w", err)
	}

	return cfg, nil
}

// UseWebhook 判斷是否啟用 Webhook 模式
func (c *Config) UseWebhook() bool {
	return c.Telegram.WebhookURL != ""
}
