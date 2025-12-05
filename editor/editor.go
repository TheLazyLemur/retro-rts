package editor

import (
	p8 "github.com/drpaneas/pigo8"
	"github.com/yohamta/donburi"

	"retro/components"
	"retro/helpers"
)

const (
	hierarchyWidth = 120
	inspectorWidth = 140
	topBarHeight   = 20

	gameWidth  = 160
	gameHeight = 144
)

type Viewport struct {
	X, Y          int
	Width, Height int
	Scale         float32
}

type Editor struct {
	world          donburi.World
	drawableQuery  *donburi.Query
	viewport       Viewport
	selectedEntity donburi.Entity
	hasSelection   bool
}

func New(world donburi.World, drawableQuery *donburi.Query) *Editor {
	return &Editor{
		world:         world,
		drawableQuery: drawableQuery,
	}
}

func (e *Editor) calculateViewport(screenWidth, screenHeight int) {
	availableWidth := screenWidth - hierarchyWidth - inspectorWidth
	availableHeight := screenHeight - topBarHeight

	scaleX := float32(availableWidth) / float32(gameWidth)
	scaleY := float32(availableHeight) / float32(gameHeight)

	scale := scaleX
	if scaleY < scaleX {
		scale = scaleY
	}

	viewportW := int(float32(gameWidth) * scale)
	viewportH := int(float32(gameHeight) * scale)

	e.viewport = Viewport{
		X:      hierarchyWidth + (availableWidth-viewportW)/2,
		Y:      topBarHeight + (availableHeight-viewportH)/2,
		Width:  viewportW,
		Height: viewportH,
		Scale:  scale,
	}
}

func (e *Editor) Draw(screenWidth, screenHeight int) {
	e.calculateViewport(screenWidth, screenHeight)

	p8.Cls(1) // Dark blue background

	e.drawTopBar(screenWidth)
	e.drawHierarchy(screenHeight)
	e.drawInspector(screenWidth, screenHeight)
	e.drawViewport()
}

func (e *Editor) drawTopBar(screenWidth int) {
	helpers.DrawRect(0, 0, screenWidth, topBarHeight, 5) // Dark gray
	p8.Color(7)
	p8.Print("File  Edit  View", 4, 6)
}

func (e *Editor) drawHierarchy(screenHeight int) {
	helpers.DrawRect(0, topBarHeight, hierarchyWidth, screenHeight-topBarHeight, 6) // Light gray

	p8.Color(0)
	p8.Print("Hierarchy", 4, topBarHeight+4)

	p8.Color(5)
	p8.Line(0, topBarHeight+14, hierarchyWidth, topBarHeight+14)

	y := topBarHeight + 20
	idx := 0
	e.drawableQuery.Each(e.world, func(entry *donburi.Entry) {
		entity := entry.Entity()
		pos := components.Position.Get(entry)

		if e.hasSelection && e.selectedEntity == entity {
			helpers.DrawRect(2, y-1, hierarchyWidth-4, 10, 12) // Blue highlight
			p8.Color(7)
		} else {
			p8.Color(0)
		}

		p8.Print("Entity "+itoa(idx), 8, y)
		p8.Color(5)
		p8.Print("("+ftoa(pos.X.ToFloat())+","+ftoa(pos.Y.ToFloat())+")", 8, y+10)

		y += 24
		idx++
	})
}

func (e *Editor) drawInspector(screenWidth, screenHeight int) {
	x := screenWidth - inspectorWidth
	helpers.DrawRect(x, topBarHeight, inspectorWidth, screenHeight-topBarHeight, 6)

	p8.Color(0)
	p8.Print("Inspector", x+4, topBarHeight+4)

	p8.Color(5)
	p8.Line(x, topBarHeight+14, screenWidth, topBarHeight+14)

	if !e.hasSelection {
		p8.Color(5)
		p8.Print("No selection", x+4, topBarHeight+24)
		return
	}

	entry := e.world.Entry(e.selectedEntity)
	if !entry.Valid() {
		e.hasSelection = false
		return
	}

	y := topBarHeight + 20

	if entry.HasComponent(components.Position) {
		pos := components.Position.Get(entry)
		p8.Color(0)
		p8.Print("Position", x+4, y)
		y += 12
		p8.Color(5)
		p8.Print("X: "+ftoa(pos.X.ToFloat()), x+8, y)
		y += 10
		p8.Print("Y: "+ftoa(pos.Y.ToFloat()), x+8, y)
		y += 16
	}

	if entry.HasComponent(components.Velocity) {
		vel := components.Velocity.Get(entry)
		p8.Color(0)
		p8.Print("Velocity", x+4, y)
		y += 12
		p8.Color(5)
		p8.Print("X: "+ftoa(vel.X.ToFloat()), x+8, y)
		y += 10
		p8.Print("Y: "+ftoa(vel.Y.ToFloat()), x+8, y)
	}
}

func (e *Editor) drawViewport() {
	helpers.DrawRect(e.viewport.X-1, e.viewport.Y-1, e.viewport.Width+2, e.viewport.Height+2, 5)
	helpers.DrawRect(e.viewport.X, e.viewport.Y, e.viewport.Width, e.viewport.Height, 0)

	e.drawableQuery.Each(e.world, func(entry *donburi.Entry) {
		pos := components.Position.Get(entry)

		screenX := e.viewport.X + int(pos.X.ToFloat()*e.viewport.Scale)
		screenY := e.viewport.Y + int(pos.Y.ToFloat()*e.viewport.Scale)
		w := int(30 * e.viewport.Scale)
		h := int(20 * e.viewport.Scale)

		helpers.DrawRect(screenX, screenY, w, h, 8)
	})
}

func (e *Editor) SelectEntity(entity donburi.Entity) {
	e.selectedEntity = entity
	e.hasSelection = true
}

func (e *Editor) ClearSelection() {
	e.hasSelection = false
}

func itoa(i int) string {
	if i == 0 {
		return "0"
	}
	s := ""
	neg := i < 0
	if neg {
		i = -i
	}
	for i > 0 {
		s = string(rune('0'+i%10)) + s
		i /= 10
	}
	if neg {
		s = "-" + s
	}
	return s
}

func ftoa(f float32) string {
	i := int(f)
	frac := int((f - float32(i)) * 10)
	if frac < 0 {
		frac = -frac
	}
	return itoa(i) + "." + itoa(frac)
}
