.PHONY: server client client2 run test bench

PORT ?= 8080
HOST ?= localhost

# Run the game server
server:
	go run ./cmd/server -port=$(PORT)

# Run first client (team 1)
client:
	go run . -mp -connect=$(HOST) -port=$(PORT)

# Run second client (team 2)
client2:
	go run . -mp -connect=$(HOST) -port=$(PORT)

# Run single-player
run:
	go run .

# Run with editor
editor:
	go run . -editor

# Run tests
test:
	go test ./...

# Run benchmarks
bench:
	go test ./game/... -run='^$$' -bench=. -benchmem
