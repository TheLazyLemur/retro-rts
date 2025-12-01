package main

import (
	"flag"
	"fmt"
	"time"

	p8 "github.com/drpaneas/pigo8"

	"retro/editor"
	"retro/game"
	"retro/game/netcmd"
)

var (
	editorMode    = flag.Bool("editor", false, "run in editor mode")
	multiplayer   = flag.Bool("mp", false, "enable multiplayer")
	serverAddr    = flag.String("connect", "localhost", "server address to connect to")
	serverPort    = flag.Int("port", 8080, "server port")
)

type Game struct {
	rts          *game.RtsGame
	editorServer *editor.Server
	frameCount   int
}

func (g *Game) Init() {
	g.rts = game.NewRtsGame()
	g.rts.Init()

	// Wire up command executor for local execution (single-player or echoed commands)
	netcmd.CommandExecutor = func(cmd netcmd.Command) {
		g.rts.QueueCommand(cmd)
	}

	// Only start editor server once (not on restart)
	if *editorMode && g.editorServer == nil {
		g.editorServer = editor.NewServer(g.rts.World, g.rts.SelectQuery())
		g.editorServer.Start()
	} else if g.editorServer != nil {
		// Update editor with new world reference after restart
		g.editorServer.UpdateWorld(g.rts.World, g.rts.SelectQuery())
	}
}

func (g *Game) Update() {
	// Check editor pause state
	if g.editorServer != nil && g.editorServer.Paused {
		return
	}
	g.rts.Update()
}

func (g *Game) Draw() {
	g.rts.Draw()

	// Broadcast state to editor (throttled to ~10fps)
	if g.editorServer != nil {
		g.frameCount++
		if g.frameCount%6 == 0 {
			g.editorServer.BroadcastState()
		}
	}
}

var gameInstance *Game

func main() {
	flag.Parse()

	gameInstance = &Game{}

	// Init multiplayer if enabled
	if *multiplayer {
		pid := fmt.Sprintf("player-%d", time.Now().UnixNano()%10000)
		netcmd.SetPlayerID(pid)

		// Set up command handler for lockstep (queue for main thread)
		netcmd.OnInput = func(playerID string, cmd netcmd.Command) {
			if gameInstance.rts != nil {
				gameInstance.rts.QueueCommand(cmd)
			}
		}

		if err := netcmd.Connect(*serverAddr, *serverPort, pid); err != nil {
			panic(err)
		}
		defer netcmd.Shutdown()
	}

	p8.InsertGame(gameInstance)

	settings := p8.NewSettings()
	settings.TargetFPS = 60
	settings.WindowTitle = "RTS Prototype"
	settings.ScaleFactor = 4
	settings.ScreenWidth = 160
	settings.ScreenHeight = 144

	p8.PlayGameWith(settings)
}
