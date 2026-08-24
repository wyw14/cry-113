package main

import (
	"context"
	"errors"
	"flag"
	"log"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"

	"github.com/wyw14/lngberth/internal/api"
)

func main() {
	address := flag.String("address", "127.0.0.1:21213", "listen address")
	data := flag.String("data", filepath.Join("data", "runtime"), "data directory")
	web := flag.String("web", "web", "web directory")
	flag.Parse()
	application, err := api.NewApplication(*data, *web)
	if err != nil {
		log.Fatal(err)
	}
	if err := application.Validate(); err != nil {
		log.Fatal(err)
	}
	server := &http.Server{Addr: *address, Handler: application.Server.Handler(), ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 15 * time.Second, WriteTimeout: 15 * time.Second, IdleTimeout: 60 * time.Second}
	serveErrors := make(chan error, 1)
	go func() {
		err := server.ListenAndServe()
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			serveErrors <- err
		}
		close(serveErrors)
	}()
	signals := make(chan os.Signal, 1)
	signal.Notify(signals, os.Interrupt, syscall.SIGTERM)
	select {
	case err := <-serveErrors:
		if err != nil {
			log.Fatal(err)
		}
	case <-signals:
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := server.Shutdown(ctx); err != nil {
			log.Fatal(err)
		}
	}
}
