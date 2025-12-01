package game

import (
	p8 "github.com/drpaneas/pigo8"
	"retro/input"
)

const (
	CursorSpeed     = 2
	CursorFastSpeed = 4
)

type Cursor struct {
	X, Y              float32
	BoxSelectX        float32
	BoxSelectY        float32
	IsBoxSelecting    bool
	BoxSelectReleased bool // True for one frame when box select ends
}

func NewCursor(x, y float32) *Cursor {
	return &Cursor{X: x, Y: y}
}

func (c *Cursor) Update(inp *input.State, mapW, mapH, camX, camY float32) {
	speed := float32(CursorSpeed)

	// Clear one-frame flags
	c.BoxSelectReleased = false

	// Movement
	if inp.Left {
		c.X -= speed
	}
	if inp.Right {
		c.X += speed
	}
	if inp.Up {
		c.Y -= speed
	}
	if inp.Down {
		c.Y += speed
	}

	// Clamp to map bounds
	if c.X < 0 {
		c.X = 0
	}
	if c.Y < 0 {
		c.Y = 0
	}
	if c.X > mapW-1 {
		c.X = mapW - 1
	}
	if c.Y > mapH-1 {
		c.Y = mapH - 1
	}

	// Box select start
	if inp.APressed() && !c.IsBoxSelecting {
		c.BoxSelectX = c.X
		c.BoxSelectY = c.Y
		c.IsBoxSelecting = true
	}

	// Box select end
	if !inp.AHeld() && c.IsBoxSelecting {
		c.IsBoxSelecting = false
		c.BoxSelectReleased = true
	}
}

func (c *Cursor) Draw(camX, camY float32) {
	screenX := int(c.X - camX)
	screenY := int(c.Y - camY)

	// Draw box select rectangle
	if c.IsBoxSelecting {
		boxX := int(c.BoxSelectX - camX)
		boxY := int(c.BoxSelectY - camY)
		p8.Color(7)
		p8.Rect(boxX, boxY, screenX, screenY)
	}

	// Draw cursor crosshair
	p8.Color(7)
	p8.Line(screenX-4, screenY, screenX-2, screenY)
	p8.Line(screenX+2, screenY, screenX+4, screenY)
	p8.Line(screenX, screenY-4, screenX, screenY-2)
	p8.Line(screenX, screenY+2, screenX, screenY+4)
}

func (c *Cursor) GetBoxSelectBounds() (x1, y1, x2, y2 float32) {
	x1, x2 = c.BoxSelectX, c.X
	y1, y2 = c.BoxSelectY, c.Y
	if x1 > x2 {
		x1, x2 = x2, x1
	}
	if y1 > y2 {
		y1, y2 = y2, y1
	}
	return
}
