package config

import (
	"context"
	"os"
	"os/signal"
	"syscall"
)

func NewRuntimeContext() (ctx context.Context, cancel context.CancelFunc){
	ctx, cancel = signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM,syscall.SIGINT)
	return
}