package netcmd

import (
	"encoding/json"
	"fmt"
	"log"
	"net"
	"sync"
)

var (
	conn       *net.UDPConn
	serverAddr *net.UDPAddr
	isServer   bool
	clients    = make(map[string]*net.UDPAddr)
	clientsMu  sync.RWMutex

	// Server-side: track player -> team mapping
	playerTeams   = make(map[string]int)
	nextTeam      = 1

	OnConnect    func(playerID string, team int)
	OnDisconnect func(playerID string)
	OnInput      func(playerID string, cmd Command)
)

type Packet struct {
	Type     string  `json:"t"`
	PlayerID string  `json:"p"`
	Cmd      Command `json:"c,omitempty"`
}

func StartServer(port int) error {
	addr, err := net.ResolveUDPAddr("udp", fmt.Sprintf(":%d", port))
	if err != nil {
		return err
	}

	conn, err = net.ListenUDP("udp", addr)
	if err != nil {
		return err
	}

	isServer = true
	go receiveLoop()
	log.Printf("[UDP] Server listening on port %d", port)
	return nil
}

func Connect(address string, port int, playerID string) error {
	srvAddr, err := net.ResolveUDPAddr("udp", fmt.Sprintf("%s:%d", address, port))
	if err != nil {
		return err
	}

	localAddr, err := net.ResolveUDPAddr("udp", ":0")
	if err != nil {
		return err
	}

	conn, err = net.DialUDP("udp", localAddr, srvAddr)
	if err != nil {
		return err
	}

	serverAddr = srvAddr
	isServer = false

	// Send connect packet
	pkt := Packet{Type: "connect", PlayerID: playerID}
	sendPacket(pkt)

	go receiveLoop()
	log.Printf("[UDP] Connected to %s:%d as %s", address, port, playerID)
	return nil
}

func receiveLoop() {
	buf := make([]byte, 4096)
	for {
		n, addr, err := conn.ReadFromUDP(buf)
		if err != nil {
			log.Printf("[UDP] Read error: %v", err)
			return
		}

		var pkt Packet
		if err := json.Unmarshal(buf[:n], &pkt); err != nil {
			log.Printf("[UDP] Unmarshal error: %v", err)
			continue
		}

		handlePacket(pkt, addr)
	}
}

func handlePacket(pkt Packet, addr *net.UDPAddr) {
	switch pkt.Type {
	case "connect":
		if isServer {
			clientsMu.Lock()
			clients[pkt.PlayerID] = addr
			// Assign team (1 or 2, max 2 players)
			team := nextTeam
			if nextTeam <= 2 {
				playerTeams[pkt.PlayerID] = team
				nextTeam++
			} else {
				team = 0 // Spectator
			}
			clientsMu.Unlock()

			log.Printf("[UDP] Client connected: %s from %s (team %d)", pkt.PlayerID, addr, team)

			// Send team assignment back to this client
			teamPkt := Packet{
				Type:     "team",
				PlayerID: pkt.PlayerID,
				Cmd:      Command{Type: CmdTeamAssign, Data: map[string]any{"team": team}},
			}
			data, _ := json.Marshal(teamPkt)
			conn.WriteToUDP(data, addr)

			if OnConnect != nil {
				OnConnect(pkt.PlayerID, team)
			}
		}

	case "team":
		if !isServer {
			// Client received team assignment
			if team, ok := pkt.Cmd.Data["team"].(float64); ok {
				SetLocalTeam(int(team))
				log.Printf("[UDP] Assigned to team %d", int(team))
			}
		}

	case "input":
		if isServer {
			// Server: broadcast command to all clients (lockstep)
			log.Printf("[UDP] Relaying input from %s: %s", pkt.PlayerID, pkt.Cmd.Type)
			broadcast(pkt)
		} else {
			// Client: execute command received from server
			log.Printf("[UDP] Received command: %s from %s", pkt.Cmd.Type, pkt.PlayerID)
			if OnInput != nil {
				OnInput(pkt.PlayerID, pkt.Cmd)
			}
		}
	}
}

func broadcast(pkt Packet) {
	data, err := json.Marshal(pkt)
	if err != nil {
		log.Printf("[UDP] Marshal error: %v", err)
		return
	}
	clientsMu.RLock()
	for pid, addr := range clients {
		_, err := conn.WriteToUDP(data, addr)
		if err != nil {
			log.Printf("[UDP] Send to %s failed: %v", pid, err)
		}
	}
	clientsMu.RUnlock()
}

func sendPacket(pkt Packet) {
	data, err := json.Marshal(pkt)
	if err != nil {
		log.Printf("[UDP] Marshal error: %v", err)
		return
	}

	if isServer {
		// Broadcast to all clients
		clientsMu.RLock()
		for _, addr := range clients {
			conn.WriteToUDP(data, addr)
		}
		clientsMu.RUnlock()
	} else {
		conn.Write(data)
	}
}

func Shutdown() {
	if conn != nil {
		conn.Close()
	}
}
