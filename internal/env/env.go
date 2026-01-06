package env

import (
	"log"
	"os"
	"strconv"
)

func MustGetEnv(k string) (v string) {
	v, ok := os.LookupEnv(k)
	if !ok{
		log.Fatalf("fatal err: %s environment variable not set.\n", k)
	}

	return
}

func GetString(key, fallback string) string{
	val, ok := os.LookupEnv(key)
	if !ok{
		return fallback
	}

	return val
}

func GetInt(key string, fallback int) int{
	valStr, ok := os.LookupEnv(key)
	if !ok{
		return fallback
	}

	valIntm, err := strconv.Atoi(valStr)
	if err != nil {
		return fallback
	}

	return valIntm
}