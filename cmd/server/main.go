package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/Kor1992/biblio/internal/config"
	"github.com/Kor1992/biblio/internal/logger"
	"github.com/Kor1992/biblio/internal/repository/postgres"
	"github.com/Kor1992/biblio/internal/service"
	"github.com/Kor1992/biblio/internal/transport/http/handler"
	"github.com/Kor1992/biblio/internal/transport/http/middleware"

	_ "net/http/pprof"

	"github.com/jackc/pgx/v5/pgxpool"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("error download config: %v", err)
	}

	logger := logger.New(cfg.LogLevel)

	ctx := context.Background()
	dbPool, err := pgxpool.New(ctx, cfg.DatabaseURL)
	if err != nil {
		logger.Error("Ошибка подключения к БД", "error", err)
		log.Fatal(err)
	}
	defer dbPool.Close()

	if err := dbPool.Ping(ctx); err != nil {
		logger.Error("БД недоступна", "error", err)
		log.Fatal(err)
	}

	logger.Info("Подключение к БД установлено")

	repo := postgres.NewBookRepo(dbPool)
	service := service.NewBookService(repo)
	h := handler.NewBookHandler(service)

	mux := http.NewServeMux()
	mux.HandleFunc("GET /books", h.List)
	mux.HandleFunc("GET /books/{id}", h.Get)
	mux.HandleFunc("POST /books", h.Create)
	mux.HandleFunc("PUT /books/{id}", h.Update)
	mux.HandleFunc("DELETE /books/{id}", h.Delete)
	mux.HandleFunc("PATCH /books/{id}/status", h.SetStatus)
	mux.Handle("/debug/pprof/", http.DefaultServeMux)

	handler := middleware.LoggingHandler(logger,
		middleware.Recovery(logger,
			middleware.RequireJSON(mux),
		),
	)

	srv := &http.Server{
		Addr:    ":" + cfg.Port,
		Handler: handler,
	}
	go func() {
		logger.Info("Сервер запущен", "port", cfg.Port)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Error("Ошибка сервера", "error", err)
		}
	}()
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	logger.Info("Выключение сервера...")

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		logger.Error("Принудительное завершение", "error", err)
	}

	logger.Info("Сервер остановлен корректно")
}
