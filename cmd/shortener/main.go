package main

import (
	"fmt"
	"log"
	"net/http"
	"shortener/internal/handler"
	"shortener/internal/repository"
	"shortener/internal/router"
	"shortener/internal/service"
)

func main() {
	port := ":8080"
	baseURL := fmt.Sprintf("http://localhost%s", port)
	store := repository.NewStore()
	shortener := service.NewShortener(store)
	routerHandler := handler.NewHandler(shortener, baseURL)
	r := router.NewRouter(routerHandler)
	r.MountHandlers()
	err := http.ListenAndServe(port, r.Router)
	if err != nil {
		log.Fatalf("server error: %v", err)
	}
}
