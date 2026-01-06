package server

import (
	"context"
	"fmt"
	"golang-redis/internal/module"
	"time"

	"github.com/gofiber/fiber/v2"
)

func StartHTTPServer(ctx context.Context, m *module.Module, ) {
	var (
		cfg = m.GetRuntimeConfig()
		log = m.GetLogger()
	)

	app := fiber.New(fiber.Config{
		DisableStartupMessage: true,
		BodyLimit: 				10 * 1024 * 1024,
		ErrorHandler: func(c *fiber.Ctx, err error) error {
			return errorHandler(c, err, log)
		},
	})

	go func() {
		<-ctx.Done()

		log.Info().Msgf("shutting down REST HTTP server")

		<-time.After(cfg.ShutdownWaitDuration)

		if err := app.Shutdown(); err != nil {
			log.Err(err).Msgf("graceful shutdown http server: %v", err)
		}
	}()

	log.Info().Msgf("serving REST HTTP server %v", cfg)

	if err := app.Listen(fmt.Sprintf("%s:%d", cfg.Host, cfg.Port)); err != nil {
		log.Err(err).Msgf("starting http server: %v", err)
	}
}