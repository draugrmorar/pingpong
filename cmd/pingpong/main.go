package main

import (
	"log/slog"
	"os"
	"os/signal"
	"pingpong/internal/app"
	"syscall"
)

const port = 8080

func main() {
	log := slog.New(
		slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo}),
	)
	application := app.New(log, port)
	log.Info("Starting application on port:", port)
	go application.MustRun()
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGTERM, syscall.SIGINT)
	sign := <-stop
	log.Info("Application will stopped. Got signal:", sign)
	application.Stop()
}
