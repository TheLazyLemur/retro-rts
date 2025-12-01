package game

import (
	p8 "github.com/drpaneas/pigo8"
	"retro/components"
)

// 8x8 sprite patterns - 1 = white detail, 0 = team color
var spritePatterns = map[components.UnitType][8][8]int{
	// Marine - humanoid shape
	components.UnitMarine: {
		{0, 0, 1, 1, 1, 1, 0, 0},
		{0, 0, 1, 1, 1, 1, 0, 0},
		{0, 1, 1, 0, 0, 1, 1, 0},
		{0, 0, 0, 0, 0, 0, 0, 0},
		{0, 0, 0, 0, 0, 0, 0, 0},
		{0, 0, 1, 0, 0, 1, 0, 0},
		{0, 0, 1, 0, 0, 1, 0, 0},
		{0, 1, 1, 0, 0, 1, 1, 0},
	},
	// Tank - wide with treads
	components.UnitTank: {
		{1, 1, 1, 1, 1, 1, 1, 1},
		{0, 0, 0, 1, 1, 0, 0, 0},
		{0, 0, 0, 1, 1, 0, 0, 0},
		{0, 0, 0, 0, 0, 0, 0, 0},
		{0, 0, 0, 0, 0, 0, 0, 0},
		{0, 0, 0, 0, 0, 0, 0, 0},
		{1, 0, 1, 0, 0, 1, 0, 1},
		{1, 1, 1, 1, 1, 1, 1, 1},
	},
	// Sniper - scope on top
	components.UnitSniper: {
		{0, 1, 0, 0, 0, 0, 1, 0},
		{0, 0, 1, 0, 0, 1, 0, 0},
		{0, 0, 0, 1, 1, 0, 0, 0},
		{0, 0, 1, 1, 1, 1, 0, 0},
		{0, 0, 0, 0, 0, 0, 0, 0},
		{0, 0, 1, 0, 0, 1, 0, 0},
		{0, 0, 1, 0, 0, 1, 0, 0},
		{0, 1, 1, 0, 0, 1, 1, 0},
	},
}

func DrawUnit(x, y int, unitType components.UnitType, teamColor int) {
	// Draw base color
	p8.Color(teamColor)
	p8.Rectfill(x, y, x+7, y+7)

	pattern, ok := spritePatterns[unitType]
	if !ok {
		return
	}

	// Draw white detail pixels on top using Rectfill 1x1
	for py := 0; py < 8; py++ {
		for px := 0; px < 8; px++ {
			if pattern[py][px] == 1 {
				p8.Color(7)
				p8.Rectfill(x+px, y+py, x+px, y+py)
			}
		}
	}
}

// Building sprites - 16x16
var buildingPatterns = map[components.BuildingType][16][16]int{
	components.BuildingBarracks: {
		{1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1},
		{1, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 1},
		{1, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 1},
		{1, 0, 0, 1, 1, 0, 0, 0, 0, 0, 0, 1, 1, 0, 0, 1},
		{1, 0, 0, 1, 1, 0, 0, 0, 0, 0, 0, 1, 1, 0, 0, 1},
		{1, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 1},
		{1, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 1},
		{1, 0, 0, 0, 0, 0, 1, 1, 1, 1, 0, 0, 0, 0, 0, 1},
		{1, 0, 0, 0, 0, 0, 1, 0, 0, 1, 0, 0, 0, 0, 0, 1},
		{1, 0, 0, 0, 0, 0, 1, 0, 0, 1, 0, 0, 0, 0, 0, 1},
		{1, 0, 0, 0, 0, 0, 1, 0, 0, 1, 0, 0, 0, 0, 0, 1},
		{1, 0, 0, 0, 0, 0, 1, 0, 0, 1, 0, 0, 0, 0, 0, 1},
		{1, 0, 0, 0, 0, 0, 1, 0, 0, 1, 0, 0, 0, 0, 0, 1},
		{1, 0, 0, 0, 0, 0, 1, 0, 0, 1, 0, 0, 0, 0, 0, 1},
		{1, 0, 0, 0, 0, 0, 1, 0, 0, 1, 0, 0, 0, 0, 0, 1},
		{1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1},
	},
	components.BuildingFactory: {
		{1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1},
		{1, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 1},
		{1, 0, 1, 1, 0, 0, 1, 1, 1, 1, 0, 0, 1, 1, 0, 1},
		{1, 0, 1, 1, 0, 0, 1, 1, 1, 1, 0, 0, 1, 1, 0, 1},
		{1, 0, 1, 1, 0, 0, 1, 1, 1, 1, 0, 0, 1, 1, 0, 1},
		{1, 0, 1, 1, 0, 0, 0, 0, 0, 0, 0, 0, 1, 1, 0, 1},
		{1, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 1},
		{1, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 1},
		{1, 0, 0, 0, 1, 1, 1, 1, 1, 1, 1, 1, 0, 0, 0, 1},
		{1, 0, 0, 0, 1, 0, 0, 0, 0, 0, 0, 1, 0, 0, 0, 1},
		{1, 0, 0, 0, 1, 0, 0, 0, 0, 0, 0, 1, 0, 0, 0, 1},
		{1, 0, 0, 0, 1, 0, 0, 0, 0, 0, 0, 1, 0, 0, 0, 1},
		{1, 0, 0, 0, 1, 0, 0, 0, 0, 0, 0, 1, 0, 0, 0, 1},
		{1, 0, 0, 0, 1, 0, 0, 0, 0, 0, 0, 1, 0, 0, 0, 1},
		{1, 0, 0, 0, 1, 0, 0, 0, 0, 0, 0, 1, 0, 0, 0, 1},
		{1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1},
	},
	components.BuildingHarvester: {
		{0, 0, 0, 0, 1, 1, 1, 1, 1, 1, 1, 1, 0, 0, 0, 0},
		{0, 0, 0, 1, 0, 0, 0, 0, 0, 0, 0, 0, 1, 0, 0, 0},
		{0, 0, 1, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 1, 0, 0},
		{0, 1, 0, 0, 0, 1, 1, 0, 0, 1, 1, 0, 0, 0, 1, 0},
		{1, 0, 0, 0, 0, 1, 1, 0, 0, 1, 1, 0, 0, 0, 0, 1},
		{1, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 1},
		{1, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 1},
		{1, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 1},
		{1, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 1},
		{1, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 1},
		{1, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 1},
		{0, 1, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 1, 0},
		{0, 0, 1, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 1, 0, 0},
		{0, 0, 0, 1, 0, 0, 0, 0, 0, 0, 0, 0, 1, 0, 0, 0},
		{0, 0, 0, 0, 1, 1, 1, 1, 1, 1, 1, 1, 0, 0, 0, 0},
		{0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0},
	},
	components.BuildingRange: {
		{1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1},
		{1, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 1},
		{1, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 1},
		{1, 0, 0, 1, 0, 0, 0, 0, 0, 0, 0, 0, 1, 0, 0, 1},
		{1, 0, 0, 0, 1, 0, 0, 0, 0, 0, 0, 1, 0, 0, 0, 1},
		{1, 0, 0, 0, 0, 1, 0, 0, 0, 0, 1, 0, 0, 0, 0, 1},
		{1, 0, 0, 0, 0, 0, 1, 1, 1, 1, 0, 0, 0, 0, 0, 1},
		{1, 0, 0, 0, 0, 0, 1, 0, 0, 1, 0, 0, 0, 0, 0, 1},
		{1, 0, 0, 0, 0, 0, 1, 0, 0, 1, 0, 0, 0, 0, 0, 1},
		{1, 0, 0, 0, 0, 0, 1, 1, 1, 1, 0, 0, 0, 0, 0, 1},
		{1, 0, 0, 0, 0, 1, 0, 0, 0, 0, 1, 0, 0, 0, 0, 1},
		{1, 0, 0, 0, 1, 0, 0, 0, 0, 0, 0, 1, 0, 0, 0, 1},
		{1, 0, 0, 1, 0, 0, 0, 0, 0, 0, 0, 0, 1, 0, 0, 1},
		{1, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 1},
		{1, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 1},
		{1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1},
	},
}

func DrawBuilding(x, y int, buildingType components.BuildingType, teamColor int) {
	// Draw base color
	p8.Color(teamColor)
	p8.Rectfill(x, y, x+15, y+15)

	pattern, ok := buildingPatterns[buildingType]
	if !ok {
		return
	}

	// Draw white detail pixels
	for py := 0; py < 16; py++ {
		for px := 0; px < 16; px++ {
			if pattern[py][px] == 1 {
				p8.Color(7)
				p8.Rectfill(x+px, y+py, x+px, y+py)
			}
		}
	}
}

func DrawProductionBar(x, y int, progress float32, width int) {
	if progress <= 0 {
		return
	}

	filled := int(float32(width) * progress)

	// Background
	p8.Color(0)
	p8.Rectfill(x, y, x+width-1, y+2)

	// Progress
	p8.Color(11)
	if filled > 0 {
		p8.Rectfill(x, y, x+filled-1, y+2)
	}

	// Border
	p8.Color(7)
	p8.Rect(x-1, y-1, x+width, y+3)
}

func DrawRallyFlag(x, y int) {
	// Pole
	p8.Color(4)
	p8.Rectfill(x, y-6, x, y)

	// Flag
	p8.Color(10)
	p8.Rectfill(x+1, y-6, x+4, y-3)
}

func DrawJumpGrid(selection int, bookmarks [4]bool) {
	// Semi-transparent overlay
	p8.Color(0)
	p8.Rectfill(0, 0, 159, 143)

	halfW := 80
	halfH := 72

	// Draw 4 quadrants
	quadrants := []struct {
		x, y   int
		label  string
	}{
		{0, 0, "1"},
		{halfW, 0, "2"},
		{0, halfH, "3"},
		{halfW, halfH, "4"},
	}

	for i, q := range quadrants {
		// Background
		if i == selection {
			p8.Color(12) // Blue highlight
		} else {
			p8.Color(1) // Dark blue
		}
		p8.Rectfill(q.x+2, q.y+2, q.x+halfW-3, q.y+halfH-3)

		// Border
		if i == selection {
			p8.Color(7) // White
		} else {
			p8.Color(5) // Gray
		}
		p8.Rect(q.x+2, q.y+2, q.x+halfW-3, q.y+halfH-3)

		// Label
		if i == selection {
			p8.Color(7)
		} else {
			p8.Color(6)
		}
		p8.Print(q.label, q.x+halfW/2-2, q.y+halfH/2-3)

		// Custom bookmark indicator (star)
		if bookmarks[i] {
			p8.Color(10) // Yellow
			p8.Print("*", q.x+halfW/2+4, q.y+halfH/2-3)
		}
	}

	// Instructions
	p8.Color(7)
	p8.Print("D-PAD:Jump  A:Save", 30, 130)
}

func DrawResourcePatch(x, y int) {
	// Yellow/gold colored patch (16x16)
	p8.Color(9) // Orange base
	p8.Rectfill(x, y, x+15, y+15)

	// Gold sparkle pattern
	p8.Color(10) // Yellow
	// Scattered gold pixels
	p8.Rectfill(x+2, y+2, x+4, y+4)
	p8.Rectfill(x+10, y+3, x+12, y+5)
	p8.Rectfill(x+5, y+8, x+7, y+10)
	p8.Rectfill(x+11, y+11, x+13, y+13)
	p8.Rectfill(x+2, y+12, x+4, y+14)

	// Border
	p8.Color(4) // Brown
	p8.Rect(x, y, x+15, y+15)
}

func DrawHarvesterActive(x, y int) {
	// Small animated indicator showing income is being generated
	// Just a simple yellow dot that pulses
	p8.Color(10) // Yellow
	p8.Rectfill(x+7, y-2, x+9, y)
}

func DrawHealthBar(x, y int, health, maxHealth float32, width int) {
	if maxHealth <= 0 {
		return
	}

	ratio := health / maxHealth
	filled := int(float32(width) * ratio)

	// Background (dark)
	p8.Color(0)
	p8.Rectfill(x, y, x+width-1, y+1)

	// Health (green to red based on health)
	if ratio > 0.5 {
		p8.Color(11) // Green
	} else if ratio > 0.25 {
		p8.Color(9) // Orange
	} else {
		p8.Color(8) // Red
	}

	if filled > 0 {
		p8.Rectfill(x, y, x+filled-1, y+1)
	}
}

// Minimap constants
const (
	MinimapScale  = 16 // 1:16 scale
	MinimapWidth  = 40 // 640/16
	MinimapHeight = 18 // 288/16
	MinimapX      = ScreenW - MinimapWidth - 2  // Bottom-right
	MinimapY      = ScreenH - MinimapHeight - 2
)

type MinimapDot struct {
	X, Y  float32
	Color int
	Size  int // 1 for units, 2 for buildings
}

func DrawProjectile(x, y int, z float32, team int, unitType components.UnitType) {
	// Adjust y position for arc height (z)
	drawY := y - int(z)

	switch unitType {
	case components.UnitMarine:
		// Small 2x2 bullet
		if team == 1 {
			p8.Color(8) // Red
		} else {
			p8.Color(12) // Blue
		}
		p8.Rectfill(x, drawY, x+1, drawY+1)

	case components.UnitTank:
		// Larger 3x3 shell with shadow when arcing
		if z > 2 {
			// Draw shadow on ground
			p8.Color(1) // Dark blue (shadow)
			p8.Rectfill(x, y, x+2, y+1)
		}
		// Shell body
		if team == 1 {
			p8.Color(9) // Orange for player tank
		} else {
			p8.Color(4) // Brown for enemy tank
		}
		p8.Rectfill(x, drawY, x+2, drawY+2)
		// Highlight
		p8.Color(10) // Yellow
		p8.Rectfill(x, drawY, x, drawY)

	case components.UnitSniper:
		// Thin 3x1 tracer
		if team == 1 {
			p8.Color(11) // Green tracer for player
		} else {
			p8.Color(14) // Pink tracer for enemy
		}
		p8.Rectfill(x, drawY, x+2, drawY)

	default:
		// Fallback
		p8.Color(7)
		p8.Rectfill(x, drawY, x+1, drawY+1)
	}
}

func DrawExplosion(x, y, radius, timer int) {
	// Outer ring (orange/yellow, fades first)
	if timer > 3 {
		p8.Color(9) // Orange
		p8.Circ(x, y, radius)
	}

	// Inner fill (yellow core, shrinks)
	innerRadius := radius - 2
	if innerRadius > 0 {
		p8.Color(10) // Yellow
		p8.Circfill(x, y, innerRadius)
	}

	// Hot center (white flash, early frames only)
	if timer > 6 {
		p8.Color(7) // White
		p8.Circfill(x, y, 1)
	}
}

func DrawMinimap(camX, camY float32, dots []MinimapDot) {
	// Background
	p8.Color(0)
	p8.Rectfill(MinimapX-1, MinimapY-1, MinimapX+MinimapWidth, MinimapY+MinimapHeight)

	// Border
	p8.Color(5)
	p8.Rect(MinimapX-1, MinimapY-1, MinimapX+MinimapWidth, MinimapY+MinimapHeight)

	// Draw dots (units, buildings, resources)
	for _, dot := range dots {
		mx := MinimapX + int(dot.X/MinimapScale)
		my := MinimapY + int(dot.Y/MinimapScale)

		// Clamp to minimap bounds
		if mx < MinimapX {
			mx = MinimapX
		}
		if mx >= MinimapX+MinimapWidth {
			mx = MinimapX + MinimapWidth - 1
		}
		if my < MinimapY {
			my = MinimapY
		}
		if my >= MinimapY+MinimapHeight {
			my = MinimapY + MinimapHeight - 1
		}

		p8.Color(dot.Color)
		if dot.Size > 1 {
			p8.Rectfill(mx, my, mx+1, my+1)
		} else {
			p8.Rectfill(mx, my, mx, my)
		}
	}

	// Camera viewport (white rectangle)
	viewX := MinimapX + int(camX/MinimapScale)
	viewY := MinimapY + int(camY/MinimapScale)
	viewW := ScreenW / MinimapScale  // 10 pixels
	viewH := ScreenH / MinimapScale  // 9 pixels

	p8.Color(7)
	p8.Rect(viewX, viewY, viewX+viewW-1, viewY+viewH-1)
}
