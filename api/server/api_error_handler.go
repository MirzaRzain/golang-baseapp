package server

import (
	"context"
	"fmt"
	constantium "golang-redis/constant"
	"golang-redis/internal/module"
	"os"
	"strconv"

	"github.com/gofiber/fiber/v2"
	"github.com/rs/zerolog"
)

func errorHandler(c *fiber.Ctx, err error, log *zerolog.Logger) error {
	appDebug, _:= strconv.ParseBool(os.Getenv("APP_DEBUG"))

	log.Err(err).
		Str("path", c.Path()).
		Str("method", c.Method()).
		Str("error", err.Error()).
		Msg("Internal Server Error")

	if e, ok := err.(*fiber.Error); ok {
		if e.Code == fiber.StatusRequestEntityTooLarge {
			maxMB := 10 * 1024 * 1024 / 1024 / 1024

			return  module.ResponseError(c, module.RequestErrorPayload{
				Code: 		fiber.StatusRequestEntityTooLarge,
				Message: 	fmt.Sprintf("Ukuran file melebihi batas maksimum yang diizinkan (%d mb).", maxMB),
			})
		}

		if e.Code == fiber.StatusRequestTimeout || err == context.DeadlineExceeded {
			return module.ResponseError(c, module.RequestErrorPayload{
				Code:    constantium.ErrRequestTimeout.Code,
				Message: constantium.ErrRequestTimeout.Message,
			})
		}

		return module.ResponseError(c, module.RequestErrorPayload{
			Code:    e.Code,
			Error:   err,
			Message: e.Message,
		})
	}

	if !appDebug {
		return module.ResponseError(c, module.RequestErrorPayload{
			Code:    constantium.ErrUnknownSource.Code,
			Message: constantium.ErrUnknownSource.Message,
		})
	}

	return module.ResponseError(c, module.RequestErrorPayload{
		Code:    constantium.ErrUnknownSource.Code,
		Error:   err,
		Message: constantium.ErrUnknownSource.Message,
	})
}