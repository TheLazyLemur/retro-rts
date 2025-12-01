package main

import (
	"flag"

	p8 "github.com/drpaneas/pigo8"
	"github.com/yohamta/donburi"
	"github.com/yohamta/donburi/filter"

	"retro/components"
	"retro/editor"
	"retro/helpers"
)

var editorMode = flag.Bool("editor", false, "run in editor mode")

const (
	editorWidth  = 480
	editorHeight = 270
)

type Game struct {
	World         donburi.World
	movableQuery  *donburi.Query
	drawableQuery *donburi.Query
	editor        *editor.Editor
}

func (g *Game) Init() {
	g.World = donburi.NewWorld()

	g.movableQuery = donburi.NewQuery(filter.Contains(components.Position, components.Velocity))
	g.drawableQuery = donburi.NewQuery(filter.Contains(components.Position))

	entity := g.World.Create(components.Position, components.Velocity)
	entry := g.World.Entry(entity)

	components.Position.SetValue(entry, components.PositionData{X: 10, Y: 20})
	components.Velocity.SetValue(entry, components.VelocityData{X: 1, Y: 2})

	if *editorMode {
		g.editor = editor.New(g.World, g.drawableQuery)
		g.editor.SelectEntity(entity)
	}
}

func (g *Game) Update() {
	g.movableQuery.Each(g.World, func(entry *donburi.Entry) {
		pos := components.Position.Get(entry)
		vel := components.Velocity.Get(entry)

		pos.X += vel.X
		pos.Y += vel.Y

		if pos.X < 0 || pos.X > 160-30 {
			vel.X = -vel.X
		}
		if pos.Y < 0 || pos.Y > 144-20 {
			vel.Y = -vel.Y
		}
	})
}

func (g *Game) Draw() {
	if *editorMode {
		g.editor.Draw(editorWidth, editorHeight)
		return
	}

	p8.Cls(0)

	g.drawableQuery.Each(g.World, func(entry *donburi.Entry) {
		pos := components.Position.Get(entry)
		helpers.DrawRect(int(pos.X), int(pos.Y), 30, 20, 8)
	})
}

func main() {
	flag.Parse()

	game := &Game{}
	p8.InsertGame(game)

	settings := p8.NewSettings()
	settings.TargetFPS = 60

	if *editorMode {
		settings.WindowTitle = "Retro Editor"
		settings.ScaleFactor = 2
		settings.ScreenWidth = 480
		settings.ScreenHeight = 270
	} else {
		settings.WindowTitle = "My PIGO8 Game"
		settings.ScaleFactor = 4
		settings.ScreenWidth = 160
		settings.ScreenHeight = 144
	}

	p8.PlayGameWith(settings)
}
