package log

import (
	"os"

	"github.com/ABA-Developer/go-logger"
)

type Logger struct {
	Log *logger.LoggerSync
}

func NewSyncLogger() *Logger {
	appEnv := os.Getenv("APP_ENV")

	lg := logger.NewSync(appEnv, false)
	lg.SetWriteFilesEnable("logs/api", "log")
	lg.ChangeFileRoutine(0, 0)
	lg.SetDefaultStyle()

	return &Logger{Log: lg}
}