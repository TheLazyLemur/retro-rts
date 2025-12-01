package main

import (
	"flag"

	p8 "github.com/drpaneas/pigo8"

	"retro/editor"
	"retro/game"
)

var editorMode = flag.Bool("editor", false, "run in editor mode")

type Game struct {
	rts          *game.RtsGame
	editorServer *editor.Server
	frameCount   int
}

func (g *Game) Init() {
	g.rts = game.NewRtsGame()
	g.rts.Init()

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

func main() {
	flag.Parse()

	gm := &Game{}
	p8.InsertGame(gm)

	settings := p8.NewSettings()
	settings.TargetFPS = 60
	settings.WindowTitle = "RTS Prototype"
	settings.ScaleFactor = 4
	settings.ScreenWidth = 160
	settings.ScreenHeight = 144

	p8.PlayGameWith(settings)
}
