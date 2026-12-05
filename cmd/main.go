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
	"github.com/your-org/ai-scaffolding-project/internal/adapter/controller"
	biz "github.com/your-org/ai-scaffolding-project/internal/application/mymoduleA"
	"github.com/your-org/ai-scaffolding-project/internal/common/commoninit"
	infra "github.com/your-org/ai-scaffolding-project/internal/infra/mymoduleA"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	if err := config.InitConfig(); err != nil {
		log.Fatal(err)
	}
	if err := config.InitDynamicConfig(); err != nil {
		log.Fatal(err)
	}
	if err := commoninit.Run(ctx); err != nil {
		log.Fatal(err)
	}

	applicationConfig := config.Current()
	repository := infra.NewMemoryOrderRepository()
	createOrder := biz.NewCreateOrderService(repository)
	router := controller.NewRouter(controller.NewCreateOrderController(createOrder))
	server := &http.Server{Addr: applicationConfig.HTTPAddress, Handler: router}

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
