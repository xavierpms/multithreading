package brasilapi

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/xavierpms/multithreading/internal/domain/model"
)

type Provider struct {
	httpClient *http.Client
}

type response struct {
	CEP          string `json:"cep"`
	State        string `json:"state"`
	City         string `json:"city"`
	Neighborhood string `json:"neighborhood"`
	Street       string `json:"street"`
}

func NewProvider(httpClient *http.Client) *Provider {
	if httpClient == nil {
		httpClient = http.DefaultClient
	}

	return &Provider{httpClient: httpClient}
}

func (p *Provider) FindByCEP(ctx context.Context, cep string) (*model.Address, error) {
	url := "https://brasilapi.com.br/api/cep/v1/" + cep

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}

	resp, err := p.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("BrasilAPI retornou status %d", resp.StatusCode)
	}

	var payload response
	if err := json.NewDecoder(resp.Body).Decode(&payload); err != nil {
		return nil, err
	}

	return &model.Address{
		CEP:          payload.CEP,
		State:        payload.State,
		City:         payload.City,
		Neighborhood: payload.Neighborhood,
		Street:       payload.Street,
		Source:       "BrasilAPI",
	}, nil
}
