package log

import (
	"os"

	"github.com/ABA-Developer/go-logger"
)

type ClientLogger struct {
	Log *logger.LoggerSync
}

func NewSyncClientLogger() *ClientLogger {
	appEnv := os.Getenv("APP_ENV")

	lg := logger.NewSync(appEnv, false)
	lg.SetWriteFilesEnable("logs/client", "log")
	lg.ChangeFileRoutine(0, 0)
	lg.SetDefaultStyle()

	return &ClientLogger{Log: lg}
}