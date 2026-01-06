package constant

import (
	"errors"
	"net/http"

	"github.com/gofiber/fiber/v2"
)

var (
	ErrPasswordIncorrect  = errors.New("kata sandi salah")
	ErrAccountNotFound    = errors.New("akun tidak ditemukan")
	ErrEmailAlreadyExists = errors.New("email sudah terdaftar")
	ErrAccountInactive              = errors.New("akun tidak aktif")
)

// error server
var (
	ErrRequestTimeout = fiber.NewError(http.StatusRequestTimeout, "Request Timeout. Server membutuhkan waktu terlalu lama untuk merespon.")
	ErrUnknownSource = fiber.NewError(http.StatusInternalServerError, "Terjadi kesalahan, silakan coba lagi nanti.")
)