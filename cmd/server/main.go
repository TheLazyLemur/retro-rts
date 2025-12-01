package main

import (
	"flag"
	"log"
	"os"
	"os/signal"
	"syscall"

	"retro/game/netcmd"
)

func main() {
	port := flag.Int("port", 8080, "Port to listen on")
	flag.Parse()

	log.SetFlags(log.Ltime | log.Lmicroseconds)

	netcmd.OnConnect = func(playerID string, team int) {
		log.Printf("[CONNECT] %s -> Team %d", playerID, team)
	}

	netcmd.OnInput = func(playerID string, cmd netcmd.Command) {
		log.Printf("[INPUT] %s: %s %v", playerID, cmd.Type, cmd.Data)
	}

	if err := netcmd.StartServer(*port); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}

	log.Println("Server running. Press Ctrl+C to stop.")

	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
	<-sigChan

	log.Println("Shutting down...")
	netcmd.Shutdown()
}
