package server

import (
	"context"
	"io"
	"log/slog"

	"github.com/labstack/echo/v5"
	"github.com/labstack/echo/v5/middleware"
	"go.uber.org/zap"
)

func Route(ctx context.Context, logger *zap.Logger) *echo.Echo {
	e := echo.New()
	e.Use(middleware.RequestLoggerWithConfig(middleware.RequestLoggerConfig{
		LogURI:    true,
		LogStatus: true,
		LogValuesFunc: func(c *echo.Context, v middleware.RequestLoggerValues) error {
			logger.Info("request",
				zap.String("uri", v.URI),
				zap.Int("request_status", v.Status),
			)

			return nil
		},
	}))

	e.Logger = slog.New(slog.NewTextHandler(io.Discard, nil))

	e.GET("/hello", func(c *echo.Context) error {
		return c.String(200, "Hello world")
	})
	return e
}
