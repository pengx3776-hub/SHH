package main

import (
	"context"
	"database/sql"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/pengx3776-hub/SHH/backend/internal/migrations"
	appserver "github.com/pengx3776-hub/SHH/backend/internal/server"
	"github.com/pengx3776-hub/SHH/backend/internal/marketplace"
)

func main() {
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		log.Fatal("DATABASE_URL is required")
	}
	addr := os.Getenv("HTTP_ADDR")
	if addr == "" {
		addr = ":8080"
	}

	db, err := sql.Open("pgx", dsn)
	if err != nil { log.Fatalf("open database: %v", err) }
	defer db.Close()

	startupCtx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	if err := db.PingContext(startupCtx); err != nil {
		log.Fatalf("connect database: %v", err)
	}
	if err := (migrations.Runner{DB: db}).Apply(startupCtx); err != nil {
		log.Fatalf("apply database migrations: %v", err)
	}

	if err := marketplace.InitMerchantReviewModule(startupCtx, db); err != nil {
		log.Fatalf("initialize merchant review: %v", err)
	}

	srv := &http.Server{
		Addr: addr,
		Handler: appserver.NewHandler(db),
		ReadHeaderTimeout: 5*time.Second,
		ReadTimeout: 15*time.Second,
		WriteTimeout: 30*time.Second,
		IdleTimeout: 60*time.Second,
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	go func() {
		log.Printf("SHH API listening on %s", addr)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("HTTP server: %v", err)
		}
	}()
	<-ctx.Done()
	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer shutdownCancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Printf("graceful shutdown: %v", err)
	}
}
