package usecase

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/xavierpms/multithreading/internal/domain/model"
	"github.com/xavierpms/multithreading/internal/domain/ports"
	cepshared "github.com/xavierpms/multithreading/internal/shared/cep"
)

var ErrProviderTimeout = errors.New("Timeout: provedores não responderam a tempo")

type FindFastestCEPUseCase struct {
	providers []ports.CEPProvider
	timeout   time.Duration
}

func NewFindFastestCEPUseCase(timeout time.Duration, providers ...ports.CEPProvider) *FindFastestCEPUseCase {
	return &FindFastestCEPUseCase{
		providers: providers,
		timeout:   timeout,
	}
}

type providerResult struct {
	address *model.Address
	err     error
}

func (u *FindFastestCEPUseCase) Execute(ctx context.Context, cepInput string) (*model.Address, error) {
	if len(u.providers) == 0 {
		return nil, errors.New("Nenhum provedor configurado")
	}

	normalizedCEP, err := cepshared.Normalize(cepInput)
	if err != nil {
		return nil, err
	}

	ctxWithTimeout, cancel := context.WithTimeout(ctx, u.timeout)
	defer cancel()

	results := make(chan providerResult, len(u.providers))
	for _, provider := range u.providers {
		currentProvider := provider
		go func() {
			address, providerErr := currentProvider.FindByCEP(ctxWithTimeout, normalizedCEP)
			results <- providerResult{address: address, err: providerErr}
		}()
	}

	providerErrors := make([]string, 0, len(u.providers))

	for i := 0; i < len(u.providers); i++ {
		select {
		case <-ctxWithTimeout.Done():
			if len(providerErrors) > 0 {
				return nil, fmt.Errorf("Erro ao buscar CEP: %s", strings.Join(providerErrors, "; "))
			}
			return nil, ErrProviderTimeout
		case result := <-results:
			if result.err == nil {
				cancel()
				return result.address, nil
			}
			providerErrors = append(providerErrors, result.err.Error())
		}
	}

	return nil, fmt.Errorf("Erro ao buscar CEP: %s", strings.Join(providerErrors, "; "))
}
