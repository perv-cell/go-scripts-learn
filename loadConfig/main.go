package main

import (
	"fmt"
	"log/slog"
	"os"
	"scripts-for-learn/loadConfig/logger"
	"scripts-for-learn/loadConfig/prettylogger"
)

func main() {

	options := prettylogger.PrettySlogOptions{
		SlogOpts: slog.HandlerOptions{
			Level: slog.LevelDebug,
		},
	}

	myHandler := prettylogger.NewPrettyHandler(os.Stdin, options)
	log := slog.New(myHandler)
	log.Info("Info")
	log.Debug("Info", slog.Int("count level", 4))
	log.Warn("Info", slog.String("dengare", "warn!"))
	log.Error("Info", logger.Error(fmt.Errorf("custom error")))
}
