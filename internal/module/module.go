package module

import (
	"database/sql"
	"golang-redis/internal/config"
	"golang-redis/internal/log"

	"github.com/rs/zerolog"
)

type Module struct {
	db 				*sql.DB
	log 			*zerolog.Logger
	logger			*log.Logger
	clientLogger  	*log.ClientLogger
	runtimeConfig 	*config.RuntimeConfig
}

func NewModule(db *sql.DB,log *zerolog.Logger, logger *log.Logger, clientLogger *log.ClientLogger, runtimeConfig *config.RuntimeConfig) *Module{
	return &Module{
		db: 			db,
		log:			log,
		logger: 		logger,
		clientLogger: 	clientLogger,
		runtimeConfig: 	runtimeConfig,
	}
}

func (m *Module) GetDB() *sql.DB{
	return m.db
}

func (m *Module) GetLogger() *zerolog.Logger {
	return m.log
}

func (m *Module) GetLoggerFile() *log.Logger {
	return m.logger
}

func (m *Module) GetClientLoggerFile() *log.ClientLogger {
	return m.clientLogger
}

func (m *Module) GetRuntimeConfig() *config.RuntimeConfig {
	return m.runtimeConfig
}
