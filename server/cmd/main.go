package main

import (
	"chalo/internal/api"
	"chalo/internal/bootstrap"
	"chalo/internal/infrastructure"
	"chalo/pkg/appconfig"
	"chalo/pkg/applog"
	"context"
	"flag"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
)

// Flags
var (
	isDev       bool
	envFilePath string
)

var app *appconfig.App
var appCtx context.Context
var appCancel context.CancelFunc

func main() {
	flag.BoolVar(&isDev, "dev", false, "Run in development mode")
	flag.StringVar(&envFilePath, "env", ".env", "Environment file name")
	flag.Parse()

	// Context with cancellation
	appCtx, appCancel = context.WithCancel(context.Background())
	defer appCancel()

	app = initApp()

	apiServer := initDependencies()

	startServer(apiServer)

	waitForShutdown()
}

func initLogger(config *appconfig.Config) applog.Logger {
	logConfig := &applog.Config{
		Level:      config.Log.Level,
		TimeFormat: time.RFC3339,
		Console:    true,
	}
	return applog.NewLogger(logConfig)
}

func initApp() *appconfig.App {
	config := appconfig.LoadConfig(envFilePath, isDev)
	logger := initLogger(config)
	return appconfig.NewApp(config, logger)
}

func initDependencies() *api.API {
	// Init Infrastructure
	infra := bootstrap.InitInfrastructure(appCtx, app)

	// Add health check endpoint
	go monitorInfraHealth(infra)

	// Register cleanups for shutdown
	app.RegisterCleanup(infra.Cleanup)

	// Init API
	apiServer := bootstrap.InitAPI(app, infra)

	// Log all routes
	if isDev {
		apiServer.LogRoutes()
	}

	return apiServer
}

func monitorInfraHealth(infra *infrastructure.Infrastructure) {
	ticker := time.NewTicker(2 * time.Minute)
	defer ticker.Stop()

	for {
		select {
		case <-appCtx.Done():
			return
		case <-ticker.C:
			healthCtx, cancel := context.WithTimeout(appCtx, 30*time.Second)
			if err := infra.Health(healthCtx); err != nil {
				app.Logger.Error().Err(err).Msg("infrastructure health check failed")
			}
			cancel()
		}
	}
}

func startServer(apiServer *api.API) {
	app.Server = &http.Server{
		Addr:        app.Config.Server.Addr,
		Handler:     apiServer.Router,
		BaseContext: func(net.Listener) context.Context { return appCtx },
	}

	go func() {
		if err := app.Server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			app.Logger.Error().Err(err).Msg("server error occurred")
			appCancel() // Signal shutdown on server error
		}
	}()

	app.Logger.Info().Str("addr", app.Config.Server.Addr).Msg("server started")
}

func waitForShutdown() {
	sig := make(chan os.Signal, 1)
	signal.Notify(sig, syscall.SIGHUP, syscall.SIGINT, syscall.SIGTERM, syscall.SIGQUIT)
	defer signal.Stop(sig)

	// Wait for either a signal or context cancellation
	select {
	case <-sig:
		app.Logger.Info().Msg("received shutdown signal")
	case <-appCtx.Done():
		app.Logger.Info().Msg("server context cancelled")
	}

	app.Logger.Info().Msg("shutting down server...")

	// Gracefully stop HTTP server first so inflight requests can finish
	shutdownCtx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	if err := app.Server.Shutdown(shutdownCtx); err != nil {
		app.Logger.Error().Err(err).Msg("failed to shutdown server gracefully")
		// Force shutdown if graceful shutdown fails
		if err := app.Server.Close(); err != nil {
			app.Logger.Error().Err(err).Msg("failed to force close server")
		}
	}

	// Now cancel app context to stop background goroutines
	appCancel()

	// Run cleanup functions with a dedicated timeout context (not pre-cancelled)
	cleanupCtx, cleanupCancel := context.WithTimeout(context.Background(), time.Minute)
	defer cleanupCancel()
	for _, cleanup := range app.Cleanups {
		if err := cleanup(cleanupCtx); err != nil {
			app.Logger.Error().Err(err).Msg("failed to cleanup")
		}
	}

	app.Logger.Info().Msg("server exited gracefully")
}
