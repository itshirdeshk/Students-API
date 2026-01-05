package main

import (
	"context"
	"fmt"
	"log"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/itshirdeshk/students-api/internal/config"
	"github.com/itshirdeshk/students-api/internal/http/handlers/student"
	"github.com/itshirdeshk/students-api/internal/storage/sqlite"
)

func main() {
	// load config
	cfg := config.MustLoad()
	// database setup
	storage, err := sqlite.New(cfg)
	if err != nil {
		log.Fatal("failed to connect to the database: ", err.Error())
	}

	slog.Info("Storage initialized", slog.String("ENV", fmt.Sprint(cfg.Env)))

	// setup router
	router := http.NewServeMux()
	router.HandleFunc("POST /api/students", student.New(storage))
	router.HandleFunc("GET /api/students", student.GetAllStudents(storage))
	router.HandleFunc("GET /api/students/{id}", student.GetByID(storage))

	// setup server
	server := http.Server{
		Addr:    cfg.Addr,
		Handler: router,
	}

	slog.Info("Server started at", slog.String("address:", cfg.Addr))

	done := make(chan os.Signal, 1)

	signal.Notify(done, os.Interrupt, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		err := server.ListenAndServe()
		if err != nil {
			log.Fatal("failed to start the server ", err.Error())
		}
	}()

	<-done

	slog.Info("shutting down server...")

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if error := server.Shutdown(ctx); error != nil {
		slog.Error("failed to shut down server", slog.String("error", error.Error()))
	}

	slog.Info("server shutdown successfully")
}
