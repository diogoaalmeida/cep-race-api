# cep-race-api

CLI that looks up a Brazilian CEP by querying BrasilAPI and ViaCEP at the same
time, and prints whichever one answers first.

## How it works

- Both requests fire in parallel, each under a shared 1s timeout.
- First response wins. The slower one is discarded.
- Neither responds in time, timeout error.
- Request timing goes to stderr. The address goes to stdout.

## Run

```bash
go run . <cep>
# go run . 01310100
```

```
Fastest API: BrasilAPI (94.242958ms)

CEP:          01310100
Street:       Avenida Paulista
Neighborhood: Bela Vista
City:         São Paulo
State:        SP
```

## Build

```bash
go build -o cep-race-api .
./cep-race-api 01310100
```

## Logs

Logs and result are on separate streams:

```bash
go run . 01310100 2>/dev/null   # address only
go run . 01310100 1>/dev/null   # logs only
```

## Test

```bash
go run . 01310100   # São Paulo
go run . 20040020   # Rio de Janeiro
go run . 123         # invalid: must be 8 digits
```

ViaCEP marks a CEP as not found with an `erro` field, but its type varies by
backend instance, so this client just checks whether `cep` came back empty
instead of parsing `erro`.
