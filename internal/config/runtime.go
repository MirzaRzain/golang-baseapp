package config

import (
	"os"
	"strconv"
	"time"

	"github.com/iancoleman/strcase"
)

type RuntimeConfig struct {
	Name                    string       	`json:"name"`
	Host                    string        	`json:"host"`
	Port                    int           	`json:"port"`
	ShutdownTimeoutDuration time.Duration  	`json:"shutdown_timeout_duration"`
	ShutdownWaitDuration    time.Duration 	`json:"shutdown_wait_duration"`
	RateLimitRequests       int        		`json:"rate_limit_requests"`
	RateLimitDuration       time.Duration   `json:"rate_limit_duration"`
}

func NewRuntimeConfig() *RuntimeConfig {
	r := RuntimeConfig{}

	r.Name 						= os.Getenv("APP_NAME")
	r.Host 						= os.Getenv("APP_HOST")
	r.Port 						= ParseInt(8080, os.Getenv("APP_PORT"))
	r.ShutdownTimeoutDuration 	= 200 * time.Millisecond
	r.ShutdownWaitDuration 		= 200 * time.Millisecond
	r.Name 						= strcase.ToSnake(r.Name)
	r.RateLimitRequests 		= ParseInt(1000, os.Getenv("APP_RATE_LIMIT_REQUESTS"))
	r.RateLimitDuration			= ParseDuration(time.Minute, os.Getenv("APP_RATE_LIMIT_DURATION"))
	
	return &r

}

func ParseInt(i int, s string) int {
	if s == "" {
		return i
	}

	o, e := strconv.Atoi(s)
	if e != nil || o <= 0 {
		return i
	}

	return o
}


func ParseDuration(d time.Duration, s string) time.Duration {
	if s == "" {
		return d
	}

	o, e := time.ParseDuration(s)
	if e != nil || o <= 0 {
		return d
	}

	return o
}