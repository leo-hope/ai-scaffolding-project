package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/your-org/ai-scaffolding-project/config"
	"github.com/your-org/ai-scaffolding-project/internal/bootstrap"
	"github.com/your-org/ai-scaffolding-project/internal/common/commoninit"
	applog "github.com/your-org/ai-scaffolding-project/internal/common/log"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	if err := config.InitConfig(); err != nil {
		log.Fatal(err)
	}
	applicationConfig := config.Current()
	closeLog, err := applog.Init(applicationConfig.Environment, applicationConfig.Log)
	if err != nil {
		log.Fatal(err)
	}
	defer func() {
		if err := closeLog(); err != nil {
			log.Printf("log close failed: %v", err)
		}
	}()
	if err := config.InitDynamicConfig(); err != nil {
		log.Fatal(err)
	}
	if err := commoninit.Run(ctx); err != nil {
		log.Fatal(err)
	}

	application, err := bootstrap.New(ctx, applicationConfig.Database)
	if err != nil {
		log.Fatal(err)
	}
	defer func() {
		if err := application.Close(); err != nil {
			log.Printf("MySQL close failed: %v", err)
		}
	}()
	server := &http.Server{Addr: applicationConfig.HTTPAddress, Handler: application.Handler}

	serveError := make(chan error, 1)
	go func() {
		log.Printf("%s started in %s; HTTP listening on %s", applicationConfig.ServiceName, applicationConfig.Environment, applicationConfig.HTTPAddress)
		if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			serveError <- err
		}
	}()

	select {
	case <-ctx.Done():
		shutdownContext, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := server.Shutdown(shutdownContext); err != nil {
			log.Printf("HTTP shutdown failed: %v", err)
		}
		log.Printf("%s stopped", applicationConfig.ServiceName)
	case err := <-serveError:
		log.Fatal(err)
	}
}
