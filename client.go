package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"time"
)

const (
	brasilAPIURL = "https://brasilapi.com.br/api/cep/v1/%s"
	viaCEPURL    = "http://viacep.com.br/ws/%s/json/"
)

// FetchBrasilAPI queries BrasilAPI and sends the result on results,
// which must be buffered so the send never blocks.
func FetchBrasilAPI(ctx context.Context, cep string, results chan<- Result) {
	res := Result{Source: "BrasilAPI"}
	start := time.Now()
	defer func() {
		res.Duration = time.Since(start)
		if res.Err != nil {
			log.Printf("[BrasilAPI] failed after %s: %v", res.Duration, res.Err)
		} else {
			log.Printf("[BrasilAPI] ok in %s", res.Duration)
		}
		results <- res
	}()

	url := fmt.Sprintf(brasilAPIURL, cep)
	log.Printf("[BrasilAPI] GET %s", url)

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		res.Err = err
		return
	}

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		res.Err = err
		return
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		res.Err = fmt.Errorf("unexpected status code: %d", resp.StatusCode)
		return
	}

	var data brasilAPIResponse
	if err := json.NewDecoder(resp.Body).Decode(&data); err != nil {
		res.Err = err
		return
	}

	res.Address = Address{
		CEP:          data.Cep,
		Street:       data.Street,
		Neighborhood: data.Neighborhood,
		City:         data.City,
		State:        data.State,
	}
}

// FetchViaCEP does the same for ViaCEP.
func FetchViaCEP(ctx context.Context, cep string, results chan<- Result) {
	res := Result{Source: "ViaCEP"}
	start := time.Now()
	defer func() {
		res.Duration = time.Since(start)
		if res.Err != nil {
			log.Printf("[ViaCEP] failed after %s: %v", res.Duration, res.Err)
		} else {
			log.Printf("[ViaCEP] ok in %s", res.Duration)
		}
		results <- res
	}()

	url := fmt.Sprintf(viaCEPURL, cep)
	log.Printf("[ViaCEP] GET %s", url)

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		res.Err = err
		return
	}

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		res.Err = err
		return
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		res.Err = fmt.Errorf("unexpected status code: %d", resp.StatusCode)
		return
	}

	var data viaCEPResponse
	if err := json.NewDecoder(resp.Body).Decode(&data); err != nil {
		res.Err = err
		return
	}

	if data.Cep == "" {
		res.Err = fmt.Errorf("cep not found")
		return
	}

	res.Address = Address{
		CEP:          data.Cep,
		Street:       data.Logradouro,
		Neighborhood: data.Bairro,
		City:         data.Localidade,
		State:        data.Uf,
	}
}
