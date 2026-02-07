package main

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"os/signal"
	"syscall"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/yunicot/project-service/cmd/http/handler/project"
	project2 "github.com/yunicot/project-service/internal/app/project"
	"github.com/yunicot/project-service/pkg/httpx"
)

func main() {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	cfg, err := ParseConfig()
	if err != nil {
		panic(err)
	}

	fmt.Printf("config: %+v\n", cfg)
	if err := run(ctx, cfg); err != nil {
		panic(err)
	}
}

func run(ctx context.Context, cfg Config) error {
	ctx, stop := signal.NotifyContext(ctx, syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	router := NewRouter(cfg)
	project.Register(router, project2.NewService())

	fmt.Printf("%#v", router.Routes())

	srv, httpStop := NewServer(cfg, router)
	defer httpStop()

	stopCh := make(chan error)
	go func() {
		fmt.Printf("Listening on %s\n", cfg.Server.Addr)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			fmt.Printf("http server: %v\n", err)
			stopCh <- err
		}
		stopCh <- nil
	}()

	select {
	case <-ctx.Done():
		fmt.Println("Shutting down server...")
		return nil
	case err := <-stopCh:
		return err
	}
}

func NewServer(cfg Config, handler http.Handler) (*http.Server, func()) {
	srv := &http.Server{
		Addr:           cfg.Server.Addr,
		Handler:        handler,
		ReadTimeout:    cfg.Server.Timeout,
		WriteTimeout:   cfg.Server.Timeout,
		IdleTimeout:    cfg.Server.Timeout,
		MaxHeaderBytes: http.DefaultMaxHeaderBytes,
	}

	stopFn := func() {
		if err := srv.Shutdown(context.Background()); err != nil {
			fmt.Printf("failed to shutdown http server: %v\n", err)
		}
	}

	return srv, stopFn
}

func NewRouter(cfg Config) chi.Router {
	router := chi.NewRouter()

	router.Use(middleware.AllowContentType("application/json"))
	router.Use(middleware.RequestID)
	router.Use(middleware.Timeout(cfg.Server.Timeout))
	router.Use(middleware.Logger)
	router.Use(middleware.Recoverer)

	router.Mount("/", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		httpx.WriteJSON(w, http.StatusOK, "Project Service is running")
	}))
	router.NotFound(func(w http.ResponseWriter, r *http.Request) {
		httpx.WriteJSON(w, http.StatusNotFound, "Not Found")
	})

	return router
}
