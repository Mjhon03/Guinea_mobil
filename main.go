package main

import (
	"context"
	"os/signal"
	"syscall"

	"github.com/GuineaMobile/backend-init/app/bootstrap"
)

func main() {
	// Bootstrap general (config + logger + servidor).
	app, err := bootstrap.Initialize()
	if err != nil {
		panic(err)
	}

	// Capturamos señales del sistema para realizar graceful shutdown.
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	// Ejecutamos el servidor en una goroutine para seguir escuchando señales.
	go func() {
		if err := app.Start(); err != nil {
			app.Log.Error().Err(err).Msg("fiber server stopped with error")
			stop()
		}
	}()

	<-ctx.Done()

	// Al recibir la señal, cerramos el servidor mientras registramos cualquier error.
	if err := app.Shutdown(context.Background()); err != nil {
		app.Log.Error().Err(err).Msg("graceful shutdown failed")
	}

	app.Log.Info().Msg("service terminated")
}
