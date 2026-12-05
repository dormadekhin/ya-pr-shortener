package main

import (
	"errors"
	"flag"
	"log"
	"net/http"
	"os"
	"shortener/internal/config"
	"shortener/internal/handler"
	"shortener/internal/repository"
	"shortener/internal/router"
	"shortener/internal/service"
)

func main() {
	conf := config.Conf{}
	if err := conf.Init(os.Args[1:]); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			os.Exit(0)
		}
		log.Fatalf("error parse arguments: %v", err)
	}
	store := repository.NewStore()
	shortener := service.NewShortener(store)
	routerHandler := handler.NewHandler(shortener, conf.ShortenerURL)
	d := router.NewDispatcher(routerHandler)
	d.MountHandlers()
	err := http.ListenAndServe(conf.ServerAddress, d.Mux)
	if err != nil {
		log.Fatalf("server error: %v", err)
	}
}
