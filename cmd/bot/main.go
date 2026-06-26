package main

import (
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"github.com/mike/maplestory-tg-bot/internal/bot"
	"github.com/mike/maplestory-tg-bot/internal/config"
)

func main() {
	// 結構化日誌輸出至 stdout
	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		Level: slog.LevelInfo,
	}))
	slog.SetDefault(logger)

	slog.Info("啟動 MapleStory TG Bot...")

	cfg, err := config.Load()
	if err != nil {
		slog.Error("載入設定失敗", "error", err)
		os.Exit(1)
	}

	b, err := bot.New(cfg)
	if err != nil {
		slog.Error("建立 Bot 失敗", "error", err)
		os.Exit(1)
	}

	// 接收 SIGINT / SIGTERM 優雅關機
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		<-quit
		slog.Info("收到關機訊號")
		b.Stop()
	}()

	b.Start()
	slog.Info("Bot 已停止")
}
