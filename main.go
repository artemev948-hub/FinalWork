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

	"FinalWork/pkg/api"
	"FinalWork/pkg/config"
	"FinalWork/pkg/db"
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	if err := db.Init(cfg.DBFile); err != nil {
		return err
	}
	defer func() {
		if err := db.Close(); err != nil {
			log.Print(err)
		}
	}()

	api.Init(cfg)
	http.Handle("/", http.FileServer(http.Dir("./web")))
	addr := ":" + cfg.Port
	if cfg.AllowTestToken {
		addr = "127.0.0.1:" + cfg.Port
	}
	server := &http.Server{Addr: addr}

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)
	defer signal.Stop(stop)

	serverErr := make(chan error, 1)
	go func() {
		serverErr <- server.ListenAndServe()
	}()

	select {
	case err := <-serverErr:
		if !errors.Is(err, http.ErrServerClosed) {
			return err
		}
	case <-stop:
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := server.Shutdown(ctx); err != nil {
			if closeErr := server.Close(); closeErr != nil {
				log.Print(closeErr)
			}
			return err
		}
	}
	return nil
}
