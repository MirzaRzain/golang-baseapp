package module

import (
	"errors"
	constantium "golang-redis/constant"
	"net/http"

	"github.com/gofiber/fiber/v2"
)

type ResponseErrorPayload struct {
	Code    int         `json:"code"`
	Error   interface{} `json:"error,omitempty"`
	Message string      `json:"message"`
}

type RequestErrorPayload struct {
	Code    int
	Error   error
	Message string
}

func ResponseError(c *fiber.Ctx, res RequestErrorPayload) error {
	e := formatError(res.Error)
	if e != nil {
		return c.Status(http.StatusBadRequest).JSON(ResponseErrorPayload{
			Code:    http.StatusBadRequest,
			Error:   e,
			Message: res.Message,
		})
	}

	return c.Status(res.Code).JSON(ResponseErrorPayload{
		Code:    res.Code,
		Error:   res.Error,
		Message: res.Message,
	})
}

func formatError(err error) (e map[string]string){
	switch{
	case errors.Is(err, constantium.ErrPasswordIncorrect):
		e = map[string]string{"password": err.Error()}
	case errors.Is(err, constantium.ErrAccountNotFound) || errors.Is(err, constantium.ErrEmailAlreadyExists) ||
		errors.Is(err, constantium.ErrAccountInactive):
		e = map[string]string{"account": err.Error()}
	}

	return
}