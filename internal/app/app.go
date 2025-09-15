package app

import (
	"flag"
	"log"
	"log/slog"
	"os"

	"github.com/terlyne/go-booktracker/internal/config"
	"github.com/terlyne/go-booktracker/internal/database"
	"github.com/terlyne/go-booktracker/internal/database/postgresql"
	"github.com/terlyne/go-booktracker/internal/logger"
	"github.com/terlyne/go-booktracker/internal/transport/rest"
)

type Application struct {
	Config *config.Config
	Logger *logger.Logger
	DB     database.Database
	Server *rest.HTTPServer
}

func Init() *Application {
	// get config directory from flag
	var configPath string
	flag.StringVar(&configPath, "config-path", "", "A path to config")
	flag.Parse()

	if configPath == "" {
		log.Fatal("config-path flag is required")
	}

	// init config
	cfg, err := config.New(configPath)
	if err != nil {
		log.Fatalf("Failed to init config: %v", err)
	}
	log.Println("Config is initialized")

	// init logger
	logg, err := logger.New(cfg)
	if err != nil {
		log.Fatalf("Failed to init logger: %v", err)
	}
	logg.Info("Logger is initialized")

	// init db
	var db database.Database
	db, err = postgresql.Init(cfg)
	if err != nil {
		logg.Error("Failed to init database", "error", err)
		os.Exit(1)
	}
	logg.Info("Database is initialized")

	// init http server
	server := rest.Init(cfg, db)
	logg.Info("HTTP Server is initialized", slog.String("address", server.Address))

	return &Application{
		Config: cfg,
		Logger: logg,
		DB:     db,
		Server: server,
	}
}

func (a *Application) Shutdown() {
	if a.Logger != nil {
		a.Logger.Close()
	}
}
