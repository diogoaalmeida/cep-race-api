package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"regexp"
	"time"
)

const requestTimeout = 1 * time.Second

var digitsOnly = regexp.MustCompile(`\D`)

func main() {
	log.SetFlags(log.Ltime | log.Lmicroseconds)

	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "usage: cep-race-api <cep>")
		os.Exit(1)
	}

	cep, err := normalizeCEP(os.Args[1])
	if err != nil {
		fmt.Fprintln(os.Stderr, "Error:", err)
		os.Exit(1)
	}

	ctx, cancel := context.WithTimeout(context.Background(), requestTimeout)
	defer cancel()

	start := time.Now()
	log.Printf("racing cep=%s timeout=%s", cep, requestTimeout)

	// Buffered so the losing goroutine can still send without blocking.
	results := make(chan Result, 2)
	go FetchBrasilAPI(ctx, cep, results)
	go FetchViaCEP(ctx, cep, results)

	for i := 0; i < 2; i++ {
		select {
		case res := <-results:
			if res.Err != nil {
				// Already logged. Wait for the other API.
				continue
			}
			log.Printf("winner=%s in %s total=%s", res.Source, res.Duration, time.Since(start))
			printAddress(res)
			return
		case <-ctx.Done():
			log.Printf("timeout after %s", time.Since(start))
			fmt.Fprintln(os.Stderr, "Error: timeout - neither API responded within 1 second")
			os.Exit(1)
		}
	}

	log.Printf("both APIs failed after %s", time.Since(start))
	fmt.Fprintln(os.Stderr, "Error: both APIs failed to return a valid address")
	os.Exit(1)
}

func normalizeCEP(raw string) (string, error) {
	digits := digitsOnly.ReplaceAllString(raw, "")
	if len(digits) != 8 {
		return "", fmt.Errorf("invalid CEP %q: must contain 8 digits", raw)
	}
	return digits, nil
}

func printAddress(res Result) {
	fmt.Printf("Fastest API: %s (%s)\n\n", res.Source, res.Duration)
	fmt.Printf("CEP:          %s\n", res.Address.CEP)
	fmt.Printf("Street:       %s\n", res.Address.Street)
	fmt.Printf("Neighborhood: %s\n", res.Address.Neighborhood)
	fmt.Printf("City:         %s\n", res.Address.City)
	fmt.Printf("State:        %s\n", res.Address.State)
}
