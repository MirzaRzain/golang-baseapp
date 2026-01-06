package config

import (
	"golang-redis/internal/env"
	"time"

	"github.com/joho/godotenv"
)

type Config struct {
	Name string
	Host string
	Port int
	DB      DBConfig
}

func NewConfig() *Config {
	err := godotenv.Load()
	if err != nil{
		panic(err)
	}


	DBConfig := new(DBConfig)
	DBConfig.MigratorDriver = env.MustGetEnv("DB_MIGRATOR_DRIVER")
	DBConfig.DB_Username = env.MustGetEnv("DB_USERNAME")
	DBConfig.DB_PASSWORD = env.MustGetEnv("DB_PASSWORD")
	DBConfig.DB_NAME = env.MustGetEnv("DB_NAME")
	DBConfig.DB_HOST = env.MustGetEnv("DB_HOST")
	DBConfig.DB_PORT = env.MustGetEnv("DB_PORT")
	DBConfig.DB_SSLMODE = env.GetString("DB_SSLMODE", "disable")
	DBConfig.DB_MAX_OPEN_CONNS = env.GetInt("DB_MAX_OPEN_CONNS", 30)
	DBConfig.DB_MAX_IDLE_CONNS = env.GetInt("DB_MAX_IDLE_CONNS", 30)
	DBConfig.DB_MAX_IDLE_TIME = env.GetInt("DB_MAX_IDLE_TIME", int(15 * time.Second))
	DBConfig.DB_MAX_LIFETIME = env.GetInt("DB_MAX_LIFETIME", int(60 * time.Second))
	DBConfig.DB_MAX_CONN_WAIT_TIME = env.GetInt("DB_MAX_CONN_WAIT_TIME", int(1 * time.Second))
	DBConfig.DB_MAX_CONN_LIFETIME = env.GetInt("DB_MAX_CONN_LIFETIME", int(3600 * time.Second))
	DBConfig.DB_MAX_CONN_IDLE_TIME = env.GetInt("DB_MAX_CONN_IDLE_TIME", int(60 * time.Second))

	cfg := new(Config)
	cfg.Name = env.GetString("APP_NAME", "GO Backend Template API")
	cfg.Host = env.GetString("APP_HOST", "GO Backend Template API")
	cfg.Port = env.GetInt("APP_PORT", 8080)
	cfg.DB = *DBConfig

	return  cfg
}