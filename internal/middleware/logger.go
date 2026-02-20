package middleware

import (
	"log/slog"
	"time"

	"github.com/gin-gonic/gin"
)

// RequestLogger возвращает middleware для Gin
func RequestLogger() gin.HandlerFunc {
	return func(c *gin.Context) {
		// 1. ЗАПУСК ТАЙМЕРА
		start := time.Now()
		path := c.Request.URL.Path
		raw := c.Request.URL.RawQuery

		// 2. ПЕРЕДАЕМ УПРАВЛЕНИЕ ДАЛЬШЕ (В ТВОЙ ХЕНДЛЕР)
		c.Next()

		// 3. ПОСЛЕ ВЫПОЛНЕНИЯ ЗАПРОСА
		// Собираем данные
		latency := time.Since(start)
		clientIP := c.ClientIP()
		method := c.Request.Method
		statusCode := c.Writer.Status()

		// (Опционально) Если есть Query Params, добавляем их к пути
		if raw != "" {
			path = path + "?" + raw
		}

		// 4. ОПРЕДЕЛЯЕМ УРОВЕНЬ ЛОГИРОВАНИЯ
		// 5xx - Ошибка сервера (ERROR)
		// 4xx - Ошибка клиента (WARN)
		// 2xx/3xx - Успех (INFO)
		var level slog.Level
		switch {
		case statusCode >= 500:
			level = slog.LevelError
		case statusCode >= 400:
			level = slog.LevelWarn
		default:
			level = slog.LevelInfo
		}

		// 5. ПИШЕМ ЛОГ (Атрибуты для поиска в Kibana/Loki)
		// Используем LogAttrs, так как это наиболее производительный способ в slog
		slog.LogAttrs(c.Request.Context(), level, "http request",
			slog.Int("status", statusCode),
			slog.String("method", method),
			slog.String("path", path),
			slog.Duration("latency", latency),
			slog.String("ip", clientIP),
			slog.String("user_agent", c.Request.UserAgent()),
			// Если была ошибка в c.Errors (Gin хранит их), можно добавить
			slog.String("error_message", c.Errors.String()),
		)
	}
}
