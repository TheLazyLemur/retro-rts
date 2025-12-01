package helpers

import (
	p8 "github.com/drpaneas/pigo8"
)

// DrawRect draws a filled rectangle at (x, y) with given width and height
func DrawRect(x, y, width, height int, color int) {
	p8.Color(color)
	p8.Rectfill(x, y, x+width-1, y+height-1)
}


