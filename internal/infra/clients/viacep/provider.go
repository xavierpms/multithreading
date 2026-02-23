package viacep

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
	CEP        string `json:"cep"`
	Logradouro string `json:"logradouro"`
	Bairro     string `json:"bairro"`
	Localidade string `json:"localidade"`
	UF         string `json:"uf"`
	Erro       bool   `json:"erro"`
}

func NewProvider(httpClient *http.Client) *Provider {
	if httpClient == nil {
		httpClient = http.DefaultClient
	}

	return &Provider{httpClient: httpClient}
}

func (p *Provider) FindByCEP(ctx context.Context, cep string) (*model.Address, error) {
	url := "https://viacep.com.br/ws/" + cep + "/json/"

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
		return nil, fmt.Errorf("ViaCEP retornou status %d", resp.StatusCode)
	}

	var payload response
	if err := json.NewDecoder(resp.Body).Decode(&payload); err != nil {
		return nil, err
	}

	if payload.Erro {
		return nil, fmt.Errorf("ViaCEP não encontrou o CEP informado")
	}

	return &model.Address{
		CEP:          payload.CEP,
		State:        payload.UF,
		City:         payload.Localidade,
		Neighborhood: payload.Bairro,
		Street:       payload.Logradouro,
		Source:       "viacep",
	}, nil
}
