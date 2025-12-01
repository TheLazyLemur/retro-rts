package game

const (
	ScreenW  = 160
	ScreenH  = 144
	EdgePan  = 16 // When cursor is within this distance from edge, pan camera
	PanSpeed = 2
)

type Camera struct {
	X, Y           float32
	MapW, MapH     float32
	JumpGridActive bool
	JumpSelection  int // -1 = none, 0=top-left, 1=top-right, 2=bottom-left, 3=bottom-right

	// Custom bookmarks (override default quadrant positions)
	Bookmarks    [4][2]float32 // [quadrant][x,y]
	BookmarkSet  [4]bool       // true if custom position saved
}

func NewCamera(mapW, mapH float32) *Camera {
	return &Camera{
		MapW:          mapW,
		MapH:          mapH,
		JumpSelection: -1,
	}
}

// SetStartPosition sets camera to team's starting area
func (c *Camera) SetStartPosition(team int) {
	if team == 2 {
		// Team 2: right side of map
		c.X = c.MapW - ScreenW
		c.Y = 0
	} else {
		// Team 1: left side of map (default)
		c.X = 0
		c.Y = 0
	}
}

func (c *Camera) Update(cursorX, cursorY float32) {
	// Convert cursor to screen space
	screenX := cursorX - c.X
	screenY := cursorY - c.Y

	// Pan when cursor near edges
	if screenX < EdgePan {
		c.X -= PanSpeed
	}
	if screenX > ScreenW-EdgePan {
		c.X += PanSpeed
	}
	if screenY < EdgePan {
		c.Y -= PanSpeed
	}
	if screenY > ScreenH-EdgePan {
		c.Y += PanSpeed
	}

	// Clamp camera to map bounds
	if c.X < 0 {
		c.X = 0
	}
	if c.Y < 0 {
		c.Y = 0
	}
	if c.X > c.MapW-ScreenW {
		c.X = c.MapW - ScreenW
	}
	if c.Y > c.MapH-ScreenH {
		c.Y = c.MapH - ScreenH
	}
}

func (c *Camera) OpenJumpGrid() {
	c.JumpGridActive = true
	c.JumpSelection = -1
}

func (c *Camera) UpdateJumpSelection(up, down, left, right bool) {
	if !c.JumpGridActive {
		return
	}

	// Map d-pad to quadrants
	// Up+Left=0, Up+Right=1, Down+Left=2, Down+Right=3
	if up && left {
		c.JumpSelection = 0
	} else if up && right {
		c.JumpSelection = 1
	} else if down && left {
		c.JumpSelection = 2
	} else if down && right {
		c.JumpSelection = 3
	} else if up {
		c.JumpSelection = 0 // Default to left when just up
	} else if down {
		c.JumpSelection = 2 // Default to left when just down
	} else if left {
		c.JumpSelection = 0 // Default to top when just left
	} else if right {
		c.JumpSelection = 1 // Default to top when just right
	}
}

func (c *Camera) CloseJumpGrid() {
	if c.JumpSelection >= 0 {
		c.JumpToQuadrant(c.JumpSelection)
	}
	c.JumpGridActive = false
	c.JumpSelection = -1
}

func (c *Camera) SaveBookmark(quadrant int) {
	if quadrant < 0 || quadrant > 3 {
		return
	}
	c.Bookmarks[quadrant][0] = c.X
	c.Bookmarks[quadrant][1] = c.Y
	c.BookmarkSet[quadrant] = true
}

func (c *Camera) JumpToQuadrant(quadrant int) {
	if quadrant < 0 || quadrant > 3 {
		return
	}

	// Use custom bookmark if set
	if c.BookmarkSet[quadrant] {
		c.X = c.Bookmarks[quadrant][0]
		c.Y = c.Bookmarks[quadrant][1]
		return
	}

	// Default positions
	halfW := c.MapW / 2
	halfH := c.MapH / 2

	switch quadrant {
	case 0: // Top-left
		c.X, c.Y = 0, 0
	case 1: // Top-right
		c.X, c.Y = halfW, 0
	case 2: // Bottom-left
		c.X, c.Y = 0, halfH
	case 3: // Bottom-right
		c.X, c.Y = halfW, halfH
	}

	// Clamp
	if c.X > c.MapW-ScreenW {
		c.X = c.MapW - ScreenW
	}
	if c.Y > c.MapH-ScreenH {
		c.Y = c.MapH - ScreenH
	}
}
