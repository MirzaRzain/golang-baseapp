package db

import (
	"database/sql"

	"golang-redis/internal/config"

	"github.com/pkg/errors"
)

func NewDatabase(config *config.Config) (db *sql.DB, err error) {
	switch config.DB.MigratorDriver {
	case "postgreesql":
		// db, err = NewPostgresql(config)
	case "mysql":
		db, err = NewMysql(config)
	default:
		err = errors.Wrapf(errors.New("invalid datasources driver"), "db: driver=%s", config.DB.MigratorDriver)
	}

	return
}