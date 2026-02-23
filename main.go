package main

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"os"
	"time"

	"github.com/xavierpms/multithreading/internal/application/usecase"
	"github.com/xavierpms/multithreading/internal/infra/clients/brasilapi"
	"github.com/xavierpms/multithreading/internal/infra/clients/viacep"
	cepshared "github.com/xavierpms/multithreading/internal/shared/cep"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Informe o CEP por parâmetro.")
		os.Exit(1)
	}

	cepInput := os.Args[1]
	httpClient := &http.Client{Timeout: time.Second}

	findFastestCEP := usecase.NewFindFastestCEPUseCase(
		time.Second,
		brasilapi.NewProvider(httpClient),
		viacep.NewProvider(httpClient),
	)

	address, err := findFastestCEP.Execute(context.Background(), cepInput)
	if err != nil {
		switch {
		case errors.Is(err, cepshared.ErrInvalidCEP):
			fmt.Printf("CEP inválido. Formatos aceitos: xxxxxxxx, xx.xxx-xxx ou xxxxx-xxx\n")
		case errors.Is(err, usecase.ErrProviderTimeout):
			fmt.Println("Timeout! As APIs demoraram mais do que 1 segundo para responder.")
		default:
			fmt.Printf("Erro ao consultar CEP: %s\n", err)
		}
		os.Exit(1)
	}

	fmt.Printf("API vencedora: %s\n", address.Source)
	fmt.Printf("CEP: %s\n", address.CEP)
	fmt.Printf("Estado: %s\n", address.State)
	fmt.Printf("Cidade: %s\n", address.City)
	fmt.Printf("Bairro: %s\n", address.Neighborhood)
	fmt.Printf("Rua: %s\n", address.Street)
}
