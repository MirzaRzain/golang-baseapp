package main

import (
	"golang-redis/api/server"
	"golang-redis/internal/config"
	"golang-redis/internal/db"
	logFile "golang-redis/internal/log"
	"golang-redis/internal/module"
	"golang-redis/internal/utils"

	"log"
	"os"
	"time"

	"github.com/joho/godotenv"
)

func main() {
	var err error

	if os.Getenv("APP_ENV") == "" {
		err = godotenv.Load(".env")
		if err != nil{
			log.Fatalf("Error load env file :%s", err.Error())
		}
	}

	setDefaultTimezone()

	ctx, cancel := config.NewRuntimeContext()
	defer func(){
		cancel()

		if err != nil {
			log.Printf("found error : %s", err.Error())
		}
	}()

	var(
		 cfg = config.NewConfig()
		 log = utils.NewLogger()
	)

	db, err := db.NewDatabase(cfg)
	if err != nil {
		log.Printf("ERROR setup database : %s", err.Error())
		return
	}

	//setup logger file
	logger := logFile.NewSyncLogger()
	clientLogger := logFile.NewSyncClientLogger()


	runtimeConfig := config.NewRuntimeConfig()

	module := module.NewModule(db, log, logger, clientLogger, runtimeConfig)

	server.StartHTTPServer(ctx, module)

}

func setDefaultTimezone() {
	loc, err := time.LoadLocation("Asia/Jakarta")
	if err != nil {
		loc = time.Now().Location()
	}

	time.Local = loc
}