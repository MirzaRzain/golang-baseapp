package db

import (
	"database/sql"
	"golang-redis/internal/config"
	"time"
)

func openSql(driver, source string, opt *config.Config) (db *sql.DB, err error){
	db, err = sql.Open(driver, source)
	if err != nil {
		return
	}

	db.SetMaxOpenConns(opt.DB.DB_MAX_OPEN_CONNS)
	db.SetMaxIdleConns(opt.DB.DB_MAX_IDLE_CONNS)
	db.SetConnMaxIdleTime(time.Duration(opt.DB.DB_MAX_CONN_IDLE_TIME))

	return 
}