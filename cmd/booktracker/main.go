package main

import (
	"github.com/terlyne/go-booktracker/internal/app"
)

func main() {
	app := app.Init()
	defer func() {
		app.Shutdown()
	}()

	if err := app.Server.Start(); err != nil {
		app.Logger.Error("failed to start server", "error", err)
	}
}
