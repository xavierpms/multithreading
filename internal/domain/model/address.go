package model

type Address struct {
	CEP          string `json:"cep"`
	State        string `json:"state,omitempty"`
	City         string `json:"city,omitempty"`
	Neighborhood string `json:"neighborhood,omitempty"`
	Street       string `json:"street,omitempty"`
	Source       string `json:"source"`
}
