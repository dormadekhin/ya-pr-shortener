package main

import (
	"errors"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"shortener/internal/config"
	"shortener/internal/handler"
	"shortener/internal/logger"
	"shortener/internal/repository"
	"shortener/internal/router"
	"shortener/internal/service"
)

func main() {
	if err := run(); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			os.Exit(0)
		}
		log.Fatal(err)
	}
}

func run() error {
	lg := logger.NewLogger()
	defer lg.Sync()
	conf := config.Conf{}
	if err := conf.Init(os.Args[1:], os.Getenv); err != nil {
		return fmt.Errorf("invalid config: %w", err)
	}
	store := repository.NewStore()
	shortener := service.NewShortener(store)
	routerHandler := handler.NewHandler(shortener, conf.BaseURL)
	d := router.NewDispatcher(routerHandler)
	d.MountHandlers(lg)
	err := http.ListenAndServe(conf.ServerAddress, d.Mux)
	if err != nil {
		err = fmt.Errorf("server error: %w", err)
	}
	return err
}
