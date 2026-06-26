package middleware

import (
	"log/slog"
	"runtime/debug"
	"time"

	tele "gopkg.in/telebot.v3"
)

// Logger 記錄每筆收到的訊息與處理耗時
func Logger(next tele.HandlerFunc) tele.HandlerFunc {
	return func(c tele.Context) error {
		start := time.Now()

		slog.Info("收到訊息",
			"sender_id", c.Sender().ID,
			"sender", c.Sender().Username,
			"text", c.Text(),
		)

		err := next(c)

		elapsed := time.Since(start)
		if err != nil {
			slog.Error("處理訊息失敗",
				"sender_id", c.Sender().ID,
				"error", err,
				"elapsed_ms", elapsed.Milliseconds(),
			)
		} else {
			slog.Info("處理完成",
				"sender_id", c.Sender().ID,
				"elapsed_ms", elapsed.Milliseconds(),
			)
		}

		return err
	}
}

// Recovery 攔截 panic，避免整個 bot 崩潰
func Recovery(next tele.HandlerFunc) tele.HandlerFunc {
	return func(c tele.Context) (err error) {
		defer func() {
			if r := recover(); r != nil {
				slog.Error("panic 被攔截",
					"recover", r,
					"stack", string(debug.Stack()),
				)
				_ = c.Send("⚠️ 發生內部錯誤，請稍後再試。")
			}
		}()
		return next(c)
	}
}

// AutoRespond 針對非指令的純文字訊息給予提示
func AutoRespond(next tele.HandlerFunc) tele.HandlerFunc {
	return func(c tele.Context) error {
		return next(c)
	}
}
