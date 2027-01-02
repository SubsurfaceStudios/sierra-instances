package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/SubsurfaceStudios/sierra-common/config"
	"github.com/SubsurfaceStudios/sierra-common/database"
	"github.com/SubsurfaceStudios/sierra-instances/internal/api/routes"
	"gorm.io/gorm"
)

func main() {
	// load config
	config := config.GetConfig()

	// get server
	server, router := getServer(config)

	// make placeholder variable referring to database
	var db *gorm.DB = nil

	// register initial health routes
	// NOTE: we use a pointer to a pointer here so that the health route can be
	// set up before the database connection is established, so we start providing
	// liveliness / readiness info as soon as possible
	routes.RegisterHealthRoutes(router, &db)

	// begin serving initial routes in goroutine
	go serve(server)

	config.SetDefault("database_driver", "postgres")
	driver := config.GetString("database_driver")
	dsn := config.GetString("database_url")

	if dsn == "" {
		log.Fatal("unable to connect to database: database_url not specified")
	}

	// establish actual db connection
	db, err := database.Connect(driver, dsn)

	// failure to establish db connection is fatal
	if err != nil {
		panic(fmt.Errorf("unable to connect to database: %w", err))
	}

	// wait for interrupt
	quit := make(chan os.Signal, 1)
	// kill (no param) default send syscall.SIGTERM
	// kill -2 is syscall.SIGINT
	// kill -9 is sigcall is syscall.SIGKILL but cannot be
	// caught, so it doesn't need to be handled
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	// wait for signal
	<-quit
	log.Println("Shutting down...")

	// The context is used to inform the server it has 5 seconds
	// to finish the request it is currently handling
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := server.Shutdown(ctx); err != nil {
		log.Println("Server forced to shutdown: ", err)
	}

	log.Println("Server exiting")
}

func serve(server *http.Server) {
	if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatalf("listen: %s\n", err)
	}
}
