package logging

import (
	"log/slog"
	"os"
)

// New 创建应用统一使用的结构化 Logger。
func New() *slog.Logger {
	handler := slog.NewJSONHandler(
		os.Stdout,
		&slog.HandlerOptions{
			Level: slog.LevelInfo,
		},
	)

	return slog.New(handler)
}
