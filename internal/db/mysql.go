package db

import (
	"database/sql"
	"fmt"
	"golang-redis/internal/config"
	_ "github.com/go-sql-driver/mysql"
	"log"
	"time"
)

func NewMysql(config *config.Config) (db *sql.DB, err error){
	dsn := fmt.Sprintf(
		"%s:%s@(%s:%s)/%s?parseTime=true&loc=Asia%%2FJakarta",
		config.DB.DB_Username,
		config.DB.DB_PASSWORD,
		config.DB.DB_HOST,
		config.DB.DB_PORT,
		config.DB.DB_NAME,
	)

	db, err = openSql("mysql", dsn, config)
	if err != nil {
		return
	}

	log.Printf("Successfully connected to MySQL %s:%s database: %s", config.DB.DB_HOST, config.DB.DB_PORT, config.DB.DB_NAME)

	go keepAlive(db, config.DB.MigratorDriver, config.DB.DB_NAME, 3 * time.Minute)

	return
}