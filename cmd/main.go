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
	ordercontroller "github.com/your-org/ai-scaffolding-project/internal/adapter/controller/order"
	productcontroller "github.com/your-org/ai-scaffolding-project/internal/adapter/controller/product"
	orderapp "github.com/your-org/ai-scaffolding-project/internal/application/order"
	productapp "github.com/your-org/ai-scaffolding-project/internal/application/product"
	"github.com/your-org/ai-scaffolding-project/internal/common/commoninit"
	"github.com/your-org/ai-scaffolding-project/internal/infra/dal"
	"github.com/your-org/ai-scaffolding-project/internal/infra/dal/repo"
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
	db, closeMySQL, err := dal.OpenMySQL(ctx, applicationConfig.Database)
	if err != nil {
		log.Fatal(err)
	}
	defer func() {
		if err := closeMySQL(); err != nil {
			log.Printf("MySQL close failed: %v", err)
		}
	}()
	if applicationConfig.Database.AutoMigrate {
		if err := repo.AutoMigrateOrder(db); err != nil {
			log.Fatal(err)
		}
		if err := repo.AutoMigrateProduct(db); err != nil {
			log.Fatal(err)
		}
	}

	orderRepository := repo.NewGormOrderRepository(db)
	productRepository := repo.NewGormProductRepository(db)
	createOrder := orderapp.NewCreateService(orderRepository, productRepository)
	getOrder := orderapp.NewGetService(orderRepository)
	listOrders := orderapp.NewListService(orderRepository)
	updateOrder := orderapp.NewUpdateService(orderRepository, productRepository)
	products := productapp.NewService(productRepository)
	router := controller.NewRouter(
		ordercontroller.New(createOrder, getOrder, listOrders, updateOrder),
		productcontroller.New(products),
	)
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
