# Cosmos Sim

A simple Cosmos-like blockchain simulation with a Go backend. Demonstrates:

- Go REST API development
- Modular code structure
- Concurrency with goroutines/channels (future extension)
- Blockchain basics: validators, transactions, state transitions
- Unit testing
- Docker support

## Features

- `/health` endpoint to check service status
- `/blockchain` endpoint placeholder
- Simple transaction application logic
- Unit tests for core functions

## Installation

```bash
git clone https://github.com/<your-username>/cosmos-sim.git
cd cosmos-sim
go run ./cmd/server

```Docker
docker build -t cosmos-sim .
docker run -p 8080:8080 cosmos-sim
