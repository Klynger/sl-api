package main

import (
	"context"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gorilla/sessions"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	gormlogger "gorm.io/gorm/logger"

	"sl-api/api/routes"
	"sl-api/config"
	serverUtil "sl-api/util/server"
	validatorUtil "sl-api/util/validator"
)

const fmtDBString = "host=%s user=%s password=%s dbname=%s port=%d sslmode=disable"

// shutdownGrace is how long requests in progress get to finish. Cloud Run kills
// the container 10 seconds after asking it to stop, so this stays below that.
const shutdownGrace = 8 * time.Second

// @title			Shopping list API
// @version		1.0
// @description	An API to interact with the shopping list application
// @basePath		/v1
func main() {
	conf := config.New()
	validator := validatorUtil.New()

	var logLevel gormlogger.LogLevel
	if conf.DB.Debug {
		logLevel = gormlogger.Info
	} else {
		logLevel = gormlogger.Error
	}

	dbString := fmt.Sprintf(fmtDBString, conf.DB.Host, conf.DB.Username, conf.DB.Password, conf.DB.DBName, conf.DB.Port)
	db, err := gorm.Open(postgres.Open(dbString), &gorm.Config{Logger: gormlogger.Default.LogMode(logLevel)})

	if err != nil {
		log.Fatal("DB connection start failure")
	}

	authStore := sessions.NewCookieStore([]byte(conf.StoreSessions.AuthSecret))
	// Set the store's options so the per-request session refresh in RequireAuth
	// matches login: in debug the cookie is non-Secure so it works over plain HTTP.
	authStore.Options = &sessions.Options{
		Path:     "/",
		MaxAge:   conf.StoreSessions.AuthMaxAgeSecs,
		HttpOnly: !conf.Server.Debug,
		Secure:   !conf.Server.Debug,
	}

	handlers := router.New(db, validator, authStore, conf.Server.Debug, conf.StoreSessions.AuthMaxAgeSecs)
	s := &http.Server{
		Addr:         fmt.Sprintf(":%d", conf.Server.Port),
		Handler:      handlers,
		ReadTimeout:  conf.Server.TimeoutRead,
		WriteTimeout: conf.Server.TimeoutWrite,
		IdleTimeout:  conf.Server.TimeoutIdle,
	}

	// Both Kubernetes and Cloud Run ask a container to stop with SIGTERM. Ctrl+C
	// sends the other one.
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGTERM, os.Interrupt)
	defer stop()

	listener, err := net.Listen("tcp", s.Addr)
	if err != nil {
		log.Fatalf("Server startup failed: %v", err)
	}

	log.Println("Starting server ", s.Addr)
	if err := serverUtil.Run(ctx, s, listener, shutdownGrace); err != nil {
		log.Fatalf("Server stopped with an error: %v", err)
	}
	log.Println("Server stopped")
}
