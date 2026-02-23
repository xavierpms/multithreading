package main

import (
	"log"
	"net/http"
	"time"

	"github.com/go-chi/chi"
	"github.com/go-chi/chi/middleware"
	"github.com/xavierpms/multithreading/internal/application/usecase"
	"github.com/xavierpms/multithreading/internal/infra/clients/brasilapi"
	"github.com/xavierpms/multithreading/internal/infra/clients/viacep"
	"github.com/xavierpms/multithreading/internal/infra/webserver/handlers"
)

func main() {
	httpClient := &http.Client{Timeout: time.Second}
	findFastestCEP := usecase.NewFindFastestCEPUseCase(
		time.Second,
		brasilapi.NewProvider(httpClient),
		viacep.NewProvider(httpClient),
	)

	cepHandler := handlers.NewCEPHandler(findFastestCEP)

	router := chi.NewRouter()
	router.Use(middleware.Logger)
	router.Use(middleware.Recoverer)
	router.Get("/{cep}", cepHandler.BuscaCepHandler)

	log.Println("Servidor iniciado!")
	http.ListenAndServe(":8000", router)
}
