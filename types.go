package main

import "time"

// Address normalizes the two APIs' response shapes.
type Address struct {
	CEP          string
	Street       string
	Neighborhood string
	City         string
	State        string
}

// Result is what each fetch goroutine sends on the results channel.
type Result struct {
	Source   string
	Address  Address
	Err      error
	Duration time.Duration
}

// brasilAPIResponse maps https://brasilapi.com.br/api/cep/v1/{cep}.
type brasilAPIResponse struct {
	Cep          string `json:"cep"`
	State        string `json:"state"`
	City         string `json:"city"`
	Neighborhood string `json:"neighborhood"`
	Street       string `json:"street"`
	Service      string `json:"service"`
}

// viaCEPResponse maps http://viacep.com.br/ws/{cep}/json/.
// erro is skipped since its type is inconsistent. Empty Cep means not found.
type viaCEPResponse struct {
	Cep         string `json:"cep"`
	Logradouro  string `json:"logradouro"`
	Complemento string `json:"complemento"`
	Bairro      string `json:"bairro"`
	Localidade  string `json:"localidade"`
	Uf          string `json:"uf"`
}
