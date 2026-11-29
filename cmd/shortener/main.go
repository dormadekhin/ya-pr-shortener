package main

import (
	"log"
	"net/http"
	"shortener/internal/config"
	"shortener/internal/handler"
	"shortener/internal/repository"
	"shortener/internal/router"
	"shortener/internal/service"
)

func main() {
	conf := config.Conf{}
	conf.Init()
	store := repository.NewStore()
	shortener := service.NewShortener(store)
	routerHandler := handler.NewHandler(shortener, conf.ShortenerURL)
	r := router.NewRouter(routerHandler)
	r.MountHandlers()
	err := http.ListenAndServe(conf.ServerAddress, r.Router)
	if err != nil {
		log.Fatalf("server error: %v", err)
	}
}
