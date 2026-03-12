package server

import (
	"log/slog"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/sikozonpc/ecom/internal/config"
)

// Application holds all dependencies wired together for the HTTP server.
type Application struct {
	Config config.Config
	Logger *slog.Logger
	DB     *pgx.Conn
}

// NewApplication constructs an Application with all required dependencies.
func NewApplication(cfg config.Config, logger *slog.Logger, db *pgx.Conn) *Application {
	return &Application{
		Config: cfg,
		Logger: logger,
		DB:     db,
	}
}

// Run starts the HTTP server and blocks until it returns an error.
func (app *Application) Run(h http.Handler) error {
	srv := &http.Server{
		Addr:         app.Config.Addr,
		Handler:      h,
		WriteTimeout: time.Second * 30,
		ReadTimeout:  time.Second * 10,
		IdleTimeout:  time.Minute,
	}

	app.Logger.Info("server started", "addr", app.Config.Addr)
	return srv.ListenAndServe()
}
