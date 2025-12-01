package game

import (
	p8 "github.com/drpaneas/pigo8"
	"retro/components"
)

type MenuType int

const (
	MenuNone MenuType = iota
	MenuBuilding
	MenuUnit
)

type MenuItem struct {
	Label string
	Cost  int
	// For buildings
	BuildingType components.BuildingType
	// For units
	UnitType components.UnitType
}

type RadialMenu struct {
	Active       bool
	Type         MenuType
	Items        []MenuItem // Up to 4: up, right, down, left
	SelectedIdx  int        // 0=up, 1=right, 2=down, 3=left, -1=none
	CenterX      int
	CenterY      int
	// For unit production, which building is selected
	TargetBuilding  *components.BuildingData
	TargetBuildingX float32
	TargetBuildingY float32
}

func NewRadialMenu() *RadialMenu {
	return &RadialMenu{
		SelectedIdx: -1,
	}
}

var buildingMenuItems = []MenuItem{
	{Label: "BARRACKS", Cost: 150, BuildingType: components.BuildingBarracks},
	{Label: "FACTORY", Cost: 250, BuildingType: components.BuildingFactory},
	{Label: "HARVESTER", Cost: 100, BuildingType: components.BuildingHarvester},
	{Label: "RANGE", Cost: 200, BuildingType: components.BuildingRange},
}

var barracksMenuItems = []MenuItem{
	{Label: "MARINE", Cost: 25, UnitType: components.UnitMarine},
}

var factoryMenuItems = []MenuItem{
	{Label: "TANK", Cost: 50, UnitType: components.UnitTank},
}

var rangeMenuItems = []MenuItem{
	{Label: "SNIPER", Cost: 35, UnitType: components.UnitSniper},
}

func (m *RadialMenu) OpenBuildingMenu(centerX, centerY int) {
	m.Active = true
	m.Type = MenuBuilding
	m.Items = buildingMenuItems
	m.SelectedIdx = -1
	m.CenterX = centerX
	m.CenterY = centerY
	m.TargetBuilding = nil
}

func (m *RadialMenu) OpenUnitMenu(centerX, centerY int, building *components.BuildingData, bx, by float32) {
	m.Active = true
	m.Type = MenuUnit
	m.TargetBuilding = building
	m.TargetBuildingX = bx
	m.TargetBuildingY = by
	m.SelectedIdx = -1
	m.CenterX = centerX
	m.CenterY = centerY

	switch building.Type {
	case components.BuildingBarracks:
		m.Items = barracksMenuItems
	case components.BuildingFactory:
		m.Items = factoryMenuItems
	case components.BuildingRange:
		m.Items = rangeMenuItems
	default:
		m.Items = nil
	}
}

func (m *RadialMenu) Close() {
	m.Active = false
	m.Type = MenuNone
	m.Items = nil
	m.SelectedIdx = -1
	m.TargetBuilding = nil
}

func (m *RadialMenu) UpdateSelection(up, down, left, right bool) {
	if !m.Active || len(m.Items) == 0 {
		return
	}

	// Map directions to indices: 0=up, 1=right, 2=down, 3=left
	if up && len(m.Items) > 0 {
		m.SelectedIdx = 0
	} else if right && len(m.Items) > 1 {
		m.SelectedIdx = 1
	} else if down && len(m.Items) > 2 {
		m.SelectedIdx = 2
	} else if left && len(m.Items) > 3 {
		m.SelectedIdx = 3
	}
}

func (m *RadialMenu) GetSelectedItem() *MenuItem {
	if !m.Active || m.SelectedIdx < 0 || m.SelectedIdx >= len(m.Items) {
		return nil
	}
	return &m.Items[m.SelectedIdx]
}

func (m *RadialMenu) Draw(gold int) {
	if !m.Active || len(m.Items) == 0 {
		return
	}

	// Semi-transparent background
	p8.Color(1)
	p8.Rectfill(m.CenterX-40, m.CenterY-30, m.CenterX+40, m.CenterY+30)
	p8.Color(5)
	p8.Rect(m.CenterX-40, m.CenterY-30, m.CenterX+40, m.CenterY+30)

	// Draw center crosshair
	p8.Color(7)
	p8.Rectfill(m.CenterX-1, m.CenterY-1, m.CenterX+1, m.CenterY+1)

	// Draw menu items in cardinal directions
	positions := [][2]int{
		{m.CenterX - 16, m.CenterY - 24}, // Up (0)
		{m.CenterX + 12, m.CenterY - 4},  // Right (1)
		{m.CenterX - 16, m.CenterY + 16}, // Down (2)
		{m.CenterX - 38, m.CenterY - 4},  // Left (3)
	}

	for i, item := range m.Items {
		if i >= 4 {
			break
		}

		x, y := positions[i][0], positions[i][1]

		// Highlight selected
		if i == m.SelectedIdx {
			p8.Color(7)
			p8.Rectfill(x-2, y-2, x+30, y+10)
			p8.Color(0)
		} else {
			// Check if can afford
			if item.Cost <= gold {
				p8.Color(7)
			} else {
				p8.Color(5) // Gray out if can't afford
			}
		}

		p8.Print(item.Label, x, y)

		// Cost below
		if i == m.SelectedIdx {
			p8.Color(0)
		} else if item.Cost <= gold {
			p8.Color(10) // Yellow for cost
		} else {
			p8.Color(8) // Red if can't afford
		}
		p8.Print(itoa(item.Cost)+"g", x, y+6)
	}

	// Direction hints
	p8.Color(6)
	if len(m.Items) > 0 {
		p8.Print("^", m.CenterX-2, m.CenterY-12)
	}
	if len(m.Items) > 1 {
		p8.Print(">", m.CenterX+6, m.CenterY-2)
	}
	if len(m.Items) > 2 {
		p8.Print("v", m.CenterX-2, m.CenterY+8)
	}
	if len(m.Items) > 3 {
		p8.Print("<", m.CenterX-8, m.CenterY-2)
	}
}
